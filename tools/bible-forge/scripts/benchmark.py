#!/usr/bin/env python3
"""Benchmarking and golden-sample capture for Scripture Slip.

Subcommands:
    capture   Capture a frozen golden sample + summary stats from the DB.
    measure   Run disk, API RSS, SQLite latency, generation, and quality judge.
    compare   Print a Markdown comparison table between two measure outputs.
"""

from __future__ import annotations

import argparse
import json
import math
import os
import random
import resource
import shutil
import sqlite3
import statistics
import subprocess
import sys
import sysconfig
import tempfile
import time
from collections import defaultdict
from pathlib import Path
from typing import Any

PROJECT_ROOT = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(PROJECT_ROOT))

LANGS = ("ru", "en", "ro")
DIFFICULTIES = ("easy", "medium", "hard")

SAMPLE_COLUMNS = (
    "id",
    "lang",
    "translation",
    "book",
    "book_id",
    "chapter",
    "verse",
    "is_modified",
    "original_text",
    "display_text",
    "original_word",
    "flawed_word",
    "flawed_start",
    "flawed_end",
    "original_start",
    "original_end",
    "similarity",
    "difficulty",
)


def _default_data_dir() -> Path:
    env = os.environ.get("SCRIPTURE_SLIP_DATA")
    if env:
        return Path(env)
    local = PROJECT_ROOT / "data"
    if local.exists():
        return local
    fallback = Path("/Users/eduard/bible2/data")
    if fallback.exists():
        return fallback
    return local


def _default_db_path() -> Path:
    env = os.environ.get("SCRIPTURE_SLIP_DB")
    if env:
        return Path(env)
    return _default_data_dir() / "scripture_slip.db"


def _ru_maxrss_mb(who: int = resource.RUSAGE_SELF) -> float:
    rss = resource.getrusage(who).ru_maxrss
    if sys.platform == "darwin":
        return rss / (1024.0 * 1024.0)
    return rss / 1024.0


def _current_rss_mb() -> float:
    try:
        out = subprocess.check_output(
            ["/bin/ps", "-o", "rss=", "-p", str(os.getpid())],
            text=True,
        ).strip()
        return int(out) / 1024.0
    except Exception:
        return _ru_maxrss_mb()


def _dir_size_mb(path: Path) -> float:
    if not path.exists():
        return 0.0
    if path.is_file():
        return path.stat().st_size / (1024.0 * 1024.0)
    total = 0
    seen_inodes: set[tuple[int, int]] = set()
    for root, _dirs, files in os.walk(path):
        for name in files:
            fp = Path(root) / name
            try:
                st = fp.stat()
            except OSError:
                continue
            key = (st.st_dev, st.st_ino)
            if key in seen_inodes:
                continue
            seen_inodes.add(key)
            total += st.st_size
    return total / (1024.0 * 1024.0)


def _percentile(sorted_vals: list[float], pct: float) -> float | None:
    if not sorted_vals:
        return None
    if len(sorted_vals) == 1:
        return float(sorted_vals[0])
    k = (len(sorted_vals) - 1) * (pct / 100.0)
    f = math.floor(k)
    c = math.ceil(k)
    if f == c:
        return float(sorted_vals[int(k)])
    return float(sorted_vals[f] * (c - k) + sorted_vals[c] * (k - f))


def _summary_stats(values: list[float]) -> dict[str, Any]:
    if not values:
        return {"count": 0}
    s = sorted(values)
    return {
        "count": len(s),
        "min": round(s[0], 4),
        "p10": round(_percentile(s, 10) or 0.0, 4),
        "p25": round(_percentile(s, 25) or 0.0, 4),
        "median": round(statistics.median(s), 4),
        "mean": round(statistics.mean(s), 4),
        "p75": round(_percentile(s, 75) or 0.0, 4),
        "p90": round(_percentile(s, 90) or 0.0, 4),
        "max": round(s[-1], 4),
    }


def _open_ro_sqlite(db_path: Path) -> sqlite3.Connection:
    conn = sqlite3.connect(f"file:{db_path}?mode=ro", uri=True)
    conn.row_factory = sqlite3.Row
    return conn


# ---------------------------------------------------------------------------
# capture
# ---------------------------------------------------------------------------

def cmd_capture(args: argparse.Namespace) -> int:
    db_path = Path(args.db)
    out_dir = Path(args.out_dir)
    sample_path = out_dir / "baseline_sample.json"
    summary_path = out_dir / "baseline_summary.json"

    if (sample_path.exists() or summary_path.exists()) and not args.force:
        print(
            f"Refusing to overwrite existing frozen baseline in {out_dir}. "
            "Pass --force to re-capture.",
            file=sys.stderr,
        )
        return 1

    if not db_path.exists():
        print(f"Database not found: {db_path}", file=sys.stderr)
        return 1

    out_dir.mkdir(parents=True, exist_ok=True)
    rng = random.Random(args.seed)
    conn = _open_ro_sqlite(db_path)

    cols_sql = ", ".join(SAMPLE_COLUMNS)
    sampled_puzzles: list[dict[str, Any]] = []

    for lang in LANGS:
        # 40 flawed puzzles balanced across easy/medium/hard
        by_diff: dict[str, list[dict[str, Any]]] = {}
        for diff in DIFFICULTIES:
            rows = conn.execute(
                f"SELECT {cols_sql} FROM game_puzzles "
                "WHERE lang = ? AND is_modified = 1 AND difficulty = ? ORDER BY id",
                (lang, diff),
            ).fetchall()
            items = [dict(r) for r in rows]
            rng.shuffle(items)
            by_diff[diff] = items

        # Target 14, 13, 13 (40 total), topping up from remaining if any diff is short
        targets = {"easy": 14, "medium": 13, "hard": 13}
        flawed_selected: list[dict[str, Any]] = []
        leftovers: list[dict[str, Any]] = []
        for diff in DIFFICULTIES:
            take = min(targets[diff], len(by_diff[diff]))
            flawed_selected.extend(by_diff[diff][:take])
            leftovers.extend(by_diff[diff][take:])

        if len(flawed_selected) < 40 and leftovers:
            rng.shuffle(leftovers)
            flawed_selected.extend(leftovers[: 40 - len(flawed_selected)])

        # Interleave difficulties deterministically so prefixes of size N remain balanced
        interleaved: list[dict[str, Any]] = []
        buckets = {
            diff: [p for p in flawed_selected if p["difficulty"] == diff]
            for diff in DIFFICULTIES
        }
        other = [p for p in flawed_selected if p["difficulty"] not in DIFFICULTIES]
        while any(buckets.values()) or other:
            for diff in DIFFICULTIES:
                if buckets[diff]:
                    interleaved.append(buckets[diff].pop(0))
            if other:
                interleaved.append(other.pop(0))

        # 20 clean puzzles
        clean_rows = conn.execute(
            f"SELECT {cols_sql} FROM game_puzzles "
            "WHERE lang = ? AND is_modified = 0 ORDER BY id",
            (lang,),
        ).fetchall()
        clean_items = [dict(r) for r in clean_rows]
        rng.shuffle(clean_items)
        clean_selected = clean_items[:20]

        sampled_puzzles.extend(interleaved)
        sampled_puzzles.extend(clean_selected)

    sample_payload = {
        "metadata": {
            "source_db": str(db_path),
            "seed": args.seed,
            "captured_at": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()),
            "total_puzzles": len(sampled_puzzles),
            "flawed_count": sum(1 for p in sampled_puzzles if p["is_modified"]),
            "clean_count": sum(1 for p in sampled_puzzles if not p["is_modified"]),
        },
        "puzzles": sampled_puzzles,
    }

    # Full table summary
    all_rows = conn.execute(
        "SELECT lang, is_modified, difficulty, similarity, original_word, flawed_word "
        "FROM game_puzzles"
    ).fetchall()

    total_count = len(all_rows)
    per_lang: dict[str, Any] = {}
    all_sims: list[float] = []
    all_self_swaps = 0
    all_flawed = 0

    for lang in LANGS:
        lang_rows = [r for r in all_rows if r["lang"] == lang]
        flawed = [r for r in lang_rows if r["is_modified"]]
        clean = [r for r in lang_rows if not r["is_modified"]]
        sims = [float(r["similarity"]) for r in flawed if r["similarity"] is not None]
        self_swaps = sum(
            1
            for r in flawed
            if (r["original_word"] or "").lower() == (r["flawed_word"] or "").lower()
        )
        all_sims.extend(sims)
        all_self_swaps += self_swaps
        all_flawed += len(flawed)

        diff_breakdown: dict[str, Any] = {}
        for diff in DIFFICULTIES:
            d_rows = [r for r in flawed if r["difficulty"] == diff]
            d_sims = [float(r["similarity"]) for r in d_rows if r["similarity"] is not None]
            diff_breakdown[diff] = {
                "count": len(d_rows),
                "similarity": _summary_stats(d_sims),
            }

        per_lang[lang] = {
            "total": len(lang_rows),
            "clean": len(clean),
            "flawed": len(flawed),
            "self_swaps": self_swaps,
            "self_swap_rate": round(self_swaps / len(flawed), 6) if flawed else 0.0,
            "similarity": _summary_stats(sims),
            "by_difficulty": diff_breakdown,
        }

    summary_payload = {
        "metadata": {
            "source_db": str(db_path),
            "captured_at": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()),
        },
        "overall": {
            "total": total_count,
            "flawed": all_flawed,
            "clean": total_count - all_flawed,
            "self_swaps": all_self_swaps,
            "self_swap_rate": round(all_self_swaps / all_flawed, 6) if all_flawed else 0.0,
            "similarity": _summary_stats(all_sims),
        },
        "by_language": per_lang,
    }

    sample_path.write_text(json.dumps(sample_payload, ensure_ascii=False, indent=2) + "\n")
    summary_path.write_text(json.dumps(summary_payload, ensure_ascii=False, indent=2) + "\n")
    print(f"Captured {len(sampled_puzzles)} puzzles to {sample_path}")
    print(f"Captured full-table summary ({total_count} rows) to {summary_path}")
    return 0


# ---------------------------------------------------------------------------
# Subprocess workers for isolated measurement
# ---------------------------------------------------------------------------

def _worker_api_rss(args: argparse.Namespace) -> int:
    os.environ["SCRIPTURE_SLIP_DATA"] = args.data_dir
    os.environ["SCRIPTURE_SLIP_DB"] = args.tmp_db
    if args.auto_replenish == "default":
        os.environ.pop("SCRIPTURE_SLIP_AUTO_REPLENISH", None)
    else:
        os.environ["SCRIPTURE_SLIP_AUTO_REPLENISH"] = args.auto_replenish

    from fastapi.testclient import TestClient
    from app.api import app

    t0 = time.perf_counter()
    with TestClient(app) as client:
        resp = client.get("/api/config")
        status_code = resp.status_code
        elapsed = time.perf_counter() - t0
        rss_mb = _current_rss_mb()
        peak_rss_mb = _ru_maxrss_mb(resource.RUSAGE_SELF)

    print(
        json.dumps(
            {
                "auto_replenish": args.auto_replenish,
                "status_code": status_code,
                "startup_s": round(elapsed, 4),
                "rss_mb": round(rss_mb, 2),
                "peak_rss_mb": round(peak_rss_mb, 2),
            }
        )
    )
    return 0


def _worker_generate(args: argparse.Namespace) -> int:
    os.environ["SCRIPTURE_SLIP_DATA"] = args.data_dir
    os.environ["SCRIPTURE_SLIP_DB"] = args.tmp_db
    if args.device:
        os.environ["SCRIPTURE_SLIP_DEVICE"] = args.device
    if args.mode == "baseline":
        os.environ.setdefault("SCRIPTURE_SLIP_MODEL_MODE", "full")

    from app.config import LANGUAGES, ensure_dirs
    from app.db import init_db, insert_puzzle
    from app.pipeline.swap import PuzzleGenerator

    ensure_dirs()
    init_db()

    sample_data = json.loads(Path(args.sample_json).read_text())
    puzzles_by_lang: dict[str, list[dict[str, Any]]] = defaultdict(list)
    for item in sample_data["puzzles"]:
        if item["is_modified"]:
            puzzles_by_lang[item["lang"]].append(item)

    selected: list[dict[str, Any]] = []
    for lang in LANGS:
        selected.extend(puzzles_by_lang[lang][: args.count_per_lang])

    generated_records: list[dict[str, Any]] = []
    baseline_records: list[dict[str, Any]] = []

    if args.mode == "optimized":
        from app.pipeline.models import (
            unload_embedder,
            unload_masked_predictor,
            unload_spacy,
        )

        cold_load_s = 0.0
        gen_time_s = 0.0

        for lang_idx, lang in enumerate(LANGS):
            items_for_lang = puzzles_by_lang[lang][: args.count_per_lang]
            if not items_for_lang:
                continue
            verses_for_lang = [
                {
                    "id": item["id"],
                    "book": item["book"],
                    "chapter": item["chapter"],
                    "verse": item["verse"],
                    "text": item["original_text"],
                    "book_id": item["book_id"],
                }
                for item in items_for_lang
            ]
            diffs_for_lang = [item.get("difficulty") or "medium" for item in items_for_lang]

            t_l1 = time.perf_counter()
            generator = PuzzleGenerator(lang, LANGUAGES[lang])
            generator.ensure_predictor()
            if lang_idx == 0:
                cold_load_s += time.perf_counter() - t_l1

            t_p1 = time.perf_counter()
            proposals = generator.propose_batch(verses_for_lang, diffs_for_lang)
            gen_time_s += time.perf_counter() - t_p1

            generator.predictor = None
            unload_masked_predictor()

            t_l2 = time.perf_counter()
            generator.ensure_embedder()
            if lang_idx == 0:
                cold_load_s += time.perf_counter() - t_l2

            t_p2 = time.perf_counter()
            puzzles = generator.score_and_select_batch(proposals)
            puzzle_by_ref = {(p.book, p.chapter, p.verse): p for p in puzzles}

            for item in items_for_lang:
                baseline_records.append(item)
                puzzle = puzzle_by_ref.get((item["book"], item["chapter"], item["verse"]))
                if puzzle is not None:
                    row = puzzle.as_row()
                    insert_puzzle(row)
                    row["source_puzzle_id"] = item["id"]
                    generated_records.append(row)
                else:
                    generated_records.append(
                        {
                            "lang": lang,
                            "difficulty": item.get("difficulty") or "medium",
                            "book": item["book"],
                            "chapter": item["chapter"],
                            "verse": item["verse"],
                            "original_text": item["original_text"],
                            "is_modified": False,
                            "failed": True,
                            "source_puzzle_id": item["id"],
                        }
                    )
            gen_time_s += time.perf_counter() - t_p2

            generator.embedder = None
            unload_embedder()
            unload_spacy()
    else:
        # Baseline: measure cold load of all 4 generators + ML models simultaneously
        t_load_start = time.perf_counter()
        generators: dict[str, PuzzleGenerator] = {}
        for lang in LANGS:
            generators[lang] = PuzzleGenerator(lang, LANGUAGES[lang])
        generators[LANGS[0]].ensure_models()
        cold_load_s = time.perf_counter() - t_load_start

        t_gen_start = time.perf_counter()
        for item in selected:
            lang = item["lang"]
            diff = item.get("difficulty") or "medium"
            verse = {
                "book": item["book"],
                "chapter": item["chapter"],
                "verse": item["verse"],
                "text": item["original_text"],
                "book_id": item["book_id"],
            }
            puzzle = generators[lang].flawed_puzzle(verse, difficulty=diff)
            baseline_records.append(item)
            if puzzle is not None:
                row = puzzle.as_row()
                insert_puzzle(row)
                row["source_puzzle_id"] = item["id"]
                generated_records.append(row)
            else:
                generated_records.append(
                    {
                        "lang": lang,
                        "difficulty": diff,
                        "book": item["book"],
                        "chapter": item["chapter"],
                        "verse": item["verse"],
                        "original_text": item["original_text"],
                        "is_modified": False,
                        "failed": True,
                        "source_puzzle_id": item["id"],
                    }
                )
        gen_time_s = time.perf_counter() - t_gen_start
    valid_count = sum(1 for r in generated_records if not r.get("failed"))

    peak_self = _ru_maxrss_mb(resource.RUSAGE_SELF)
    peak_child = _ru_maxrss_mb(resource.RUSAGE_CHILDREN)
    peak_rss_mb = max(peak_self, peak_child)

    out_payload = {
        "performance": {
            "attempted_verses": len(selected),
            "generated_puzzles": valid_count,
            "yield_rate": round(valid_count / len(selected), 4) if selected else 0.0,
            "model_cold_load_s": round(cold_load_s, 3),
            "generation_time_s": round(gen_time_s, 3),
            "puzzles_per_sec": round(valid_count / gen_time_s, 4) if gen_time_s > 0 else 0.0,
            "verses_per_sec": round(len(selected) / gen_time_s, 4) if gen_time_s > 0 else 0.0,
            "peak_rss_mb": round(peak_rss_mb, 2),
            "peak_rss_self_mb": round(peak_self, 2),
            "peak_rss_children_mb": round(peak_child, 2),
        },
        "baseline_records": baseline_records,
        "generated_records": generated_records,
    }
    Path(args.gen_out).write_text(json.dumps(out_payload, ensure_ascii=False, indent=2))
    return 0


def _judge_records(
    records: list[dict[str, Any]],
    embedder,
    spacy_models: dict[str, Any],
    ru_morph,
) -> dict[str, Any]:
    from app.config import PIPELINE, SIMILARITY_BANDS
    from app.pipeline.swap import Target, agrees, morph_features

    valid_records = [r for r in records if not r.get("failed") and r.get("flawed_word")]
    attempted = len(records)

    sims: list[float] = []
    in_band = 0
    self_swaps = 0
    agreed = 0
    valid_words = 0

    per_lang: dict[str, dict[str, Any]] = {
        lang: {
            "attempted": 0,
            "generated": 0,
            "sims": [],
            "in_band": 0,
            "self_swaps": 0,
            "agreed": 0,
            "valid_words": 0,
        }
        for lang in LANGS
    }
    for r in records:
        per_lang[r["lang"]]["attempted"] += 1

    # Batch-encode all (original_word.lower(), flawed_word.lower()) pairs
    if valid_records:
        words_a = [(r["original_word"] or "").lower() for r in valid_records]
        words_b = [(r["flawed_word"] or "").lower() for r in valid_records]
        emb_a = embedder.encode(words_a)
        emb_b = embedder.encode(words_b)
        import numpy as np

        cos_scores = [float(np.dot(emb_a[i], emb_b[i])) for i in range(len(valid_records))]
    else:
        cos_scores = []

    judged_items: list[dict[str, Any]] = []
    for r, sim in zip(valid_records, cos_scores, strict=False):
        lang = r["lang"]
        diff = r.get("difficulty") or "medium"
        band = SIMILARITY_BANDS.get(diff, SIMILARITY_BANDS["medium"])
        orig_word = r["original_word"] or ""
        flawed_word = r["flawed_word"] or ""

        nlp = spacy_models[lang]
        stop_words = {w.lower() for w in nlp.Defaults.stop_words}

        is_in_band = band.low <= sim <= band.high
        is_self_swap = orig_word.lower() == flawed_word.lower()
        is_valid_word = (
            flawed_word.isalpha()
            and len(flawed_word) >= PIPELINE.min_word_length
            and flawed_word.lower() not in stop_words
        )

        # Agreement check via app.pipeline.swap.agrees
        is_agreed = False
        orig_text = r["original_text"]
        orig_start = r.get("original_start")
        orig_end = r.get("original_end")
        if orig_start is not None and orig_end is not None:
            doc = nlp(orig_text)
            tok = None
            for t in doc:
                if t.idx <= orig_start < t.idx + max(1, len(t.text)):
                    tok = t
                    break
            if tok is not None:
                target = Target(
                    text=orig_word,
                    start=orig_start,
                    end=orig_end,
                    pos=tok.pos_,
                    morph=morph_features(tok),
                )
                morph = ru_morph if lang == "ru" else None
                is_agreed = agrees(lang, orig_text, target, flawed_word, nlp, morph)

        sims.append(sim)
        if is_in_band:
            in_band += 1
        if is_self_swap:
            self_swaps += 1
        if is_agreed:
            agreed += 1
        if is_valid_word:
            valid_words += 1

        pl = per_lang[lang]
        pl["generated"] += 1
        pl["sims"].append(sim)
        if is_in_band:
            pl["in_band"] += 1
        if is_self_swap:
            pl["self_swaps"] += 1
        if is_agreed:
            pl["agreed"] += 1
        if is_valid_word:
            pl["valid_words"] += 1

        judged_items.append(
            {
                "source_puzzle_id": r.get("source_puzzle_id", r.get("id")),
                "lang": lang,
                "difficulty": diff,
                "ref": f"{r['book']} {r['chapter']}:{r['verse']}",
                "original_word": orig_word,
                "flawed_word": flawed_word,
                "judge_similarity": round(sim, 4),
                "in_band": is_in_band,
                "self_swap": is_self_swap,
                "agrees": is_agreed,
                "valid_word": is_valid_word,
            }
        )

    n = len(valid_records)
    lang_summary: dict[str, Any] = {}
    for lang, pl in per_lang.items():
        gn = pl["generated"]
        lang_summary[lang] = {
            "attempted": pl["attempted"],
            "generated": gn,
            "yield_rate": round(gn / pl["attempted"], 4) if pl["attempted"] else 0.0,
            "similarity": _summary_stats(pl["sims"]),
            "in_band_rate": round(pl["in_band"] / gn, 4) if gn else 0.0,
            "self_swap_rate": round(pl["self_swaps"] / gn, 4) if gn else 0.0,
            "agreement_rate": round(pl["agreed"] / gn, 4) if gn else 0.0,
            "valid_word_rate": round(pl["valid_words"] / gn, 4) if gn else 0.0,
        }

    return {
        "overall": {
            "attempted": attempted,
            "generated": n,
            "yield_rate": round(n / attempted, 4) if attempted else 0.0,
            "similarity": _summary_stats(sims),
            "in_band_rate": round(in_band / n, 4) if n else 0.0,
            "self_swap_rate": round(self_swaps / n, 4) if n else 0.0,
            "agreement_rate": round(agreed / n, 4) if n else 0.0,
            "valid_word_rate": round(valid_words / n, 4) if n else 0.0,
        },
        "by_language": lang_summary,
        "items": judged_items,
    }


def _worker_judge(args: argparse.Namespace) -> int:
    os.environ["SCRIPTURE_SLIP_DATA"] = args.data_dir
    # Force unmodified float32 MiniLM for independent judging
    os.environ["SCRIPTURE_SLIP_QUANTIZE"] = "0"
    os.environ["SCRIPTURE_SLIP_MODEL_MODE"] = "full"

    from app.pipeline.models import get_embedder, load_spacy
    from app.pipeline.morphology import get_russian_morphology

    gen_payload = json.loads(Path(args.gen_out).read_text())
    embedder = get_embedder()
    spacy_models = {lang: load_spacy(lang) for lang in LANGS}
    ru_morph = get_russian_morphology()

    baseline_eval = _judge_records(
        gen_payload["baseline_records"], embedder, spacy_models, ru_morph
    )
    generated_eval = _judge_records(
        gen_payload["generated_records"], embedder, spacy_models, ru_morph
    )

    # Build side-by-side spot checks
    gen_by_src = {item["source_puzzle_id"]: item for item in generated_eval["items"]}
    spot_checks: list[dict[str, Any]] = []
    for b_item in baseline_eval["items"]:
        pid = b_item["source_puzzle_id"]
        g_item = gen_by_src.get(pid)
        spot_checks.append(
            {
                "lang": b_item["lang"],
                "difficulty": b_item["difficulty"],
                "ref": b_item["ref"],
                "original_word": b_item["original_word"],
                "baseline_flawed_word": b_item["flawed_word"],
                "baseline_sim": b_item["judge_similarity"],
                "generated_original_word": g_item["original_word"] if g_item else None,
                "generated_flawed_word": g_item["flawed_word"] if g_item else None,
                "generated_sim": g_item["judge_similarity"] if g_item else None,
                "generated_agrees": g_item["agrees"] if g_item else False,
            }
        )

    # Strip per-item lists from summary dicts to keep metrics JSON compact
    baseline_eval.pop("items", None)
    generated_eval.pop("items", None)

    judge_out = {
        "baseline_sample_quality": baseline_eval,
        "generated_quality": generated_eval,
        "spot_checks": spot_checks,
    }
    Path(args.judge_out).write_text(json.dumps(judge_out, ensure_ascii=False, indent=2))
    return 0


# ---------------------------------------------------------------------------
# measure
# ---------------------------------------------------------------------------

def _measure_disk(data_dir: Path, db_path: Path) -> dict[str, Any]:
    models_dir = data_dir / "models"
    compact_dir = models_dir / "compact"
    paths = sysconfig.get_paths()
    sp_dirs = {Path(paths["purelib"]).resolve(), Path(paths["platlib"]).resolve()}
    site_packages_mb = sum(_dir_size_mb(p) for p in sp_dirs)

    db_mb = _dir_size_mb(db_path)
    for suffix in ("-wal", "-shm"):
        p = Path(str(db_path) + suffix)
        if p.exists():
            db_mb += _dir_size_mb(p)

    models_mb = _dir_size_mb(models_dir)
    compact_mb = _dir_size_mb(compact_dir) if compact_dir.exists() else 0.0
    return {
        "models_mb": round(models_mb, 2),
        "compact_models_mb": round(compact_mb, 2),
        "db_mb": round(db_mb, 2),
        "site_packages_mb": round(site_packages_mb, 2),
        "total_mb": round(models_mb + db_mb + site_packages_mb, 2),
    }


def _measure_sqlite_latency(db_path: Path, tmp_dir: Path, iters: int) -> dict[str, Any]:
    tmp_db = tmp_dir / "latency_copy.db"
    shutil.copy2(db_path, tmp_db)
    os.environ["SCRIPTURE_SLIP_DB"] = str(tmp_db)

    from app.config import LANGUAGES
    from app.db import close_connection, random_puzzle, random_verse, set_db_path

    set_db_path(tmp_db)

    # Collect 500 puzzle IDs per lang for exclude_ids benchmark
    ro_conn = _open_ro_sqlite(tmp_db)
    exclude_map: dict[str, list[int]] = {}
    for lang in LANGS:
        rows = ro_conn.execute(
            "SELECT id FROM game_puzzles WHERE lang = ? LIMIT 500", (lang,)
        ).fetchall()
        exclude_map[lang] = [int(r["id"]) for r in rows]
    ro_conn.close()

    def _bench(fn) -> dict[str, Any]:
        times_ms: list[float] = []
        hits = 0
        for i in range(iters):
            lang = LANGS[i % len(LANGS)]
            t0 = time.perf_counter()
            res = fn(lang)
            times_ms.append((time.perf_counter() - t0) * 1000.0)
            if res is not None:
                hits += 1
        s = sorted(times_ms)
        return {
            "iters": iters,
            "hits": hits,
            "mean_ms": round(statistics.mean(s), 3),
            "p50_ms": round(statistics.median(s), 3),
            "p95_ms": round(_percentile(s, 95) or 0.0, 3),
            "max_ms": round(s[-1], 3),
        }

    rp_plain = _bench(lambda lang: random_puzzle(lang))
    rp_excl = _bench(lambda lang: random_puzzle(lang, exclude_ids=exclude_map[lang]))
    rv = _bench(
        lambda lang: random_verse(
            lang,
            LANGUAGES[lang].translation,
            min_words=LANGUAGES[lang].min_words,
            max_words=LANGUAGES[lang].max_words,
        )
    )
    close_connection()
    return {
        "random_puzzle": rp_plain,
        "random_puzzle_exclude_500": rp_excl,
        "random_verse": rv,
    }


def _run_subprocess_worker(worker_args: list[str]) -> subprocess.CompletedProcess[str]:
    cmd = [sys.executable, str(Path(__file__).resolve()), *worker_args]
    return subprocess.run(cmd, check=True, text=True, capture_output=True)


def cmd_measure(args: argparse.Namespace) -> int:
    data_dir = _default_data_dir()
    db_path = Path(args.db)
    sample_path = Path(args.sample)
    out_path = Path(args.out)

    if not sample_path.exists():
        print(f"Sample file not found: {sample_path}. Run `capture` first.", file=sys.stderr)
        return 1
    if not db_path.exists():
        print(f"Database not found: {db_path}", file=sys.stderr)
        return 1

    print(f"[{args.mode}] Measuring disk footprint...")
    disk = _measure_disk(data_dir, db_path)

    with tempfile.TemporaryDirectory(prefix="ss_bench_") as tmp:
        tmp_dir = Path(tmp)

        print(f"[{args.mode}] Measuring API server idle RSS (AUTO_REPLENISH=0, 1, and default)...")
        api_rss: dict[str, Any] = {}
        for key, flag in (
            ("auto_replenish_0", "0"),
            ("auto_replenish_1", "1"),
            ("api_idle_low_cache", "default"),
        ):
            api_db = tmp_dir / f"api_{flag}.db"
            res = _run_subprocess_worker(
                [
                    "_worker_api_rss",
                    "--data-dir",
                    str(data_dir),
                    "--tmp-db",
                    str(api_db),
                    "--auto-replenish",
                    flag,
                ]
            )
            api_rss[key] = json.loads(res.stdout.strip().splitlines()[-1])

        print(f"[{args.mode}] Measuring SQLite query latency...")
        sqlite_latency = _measure_sqlite_latency(db_path, tmp_dir, args.latency_iters)

        print(
            f"[{args.mode}] Running generation on {args.count_per_lang} verses/lang "
            f"({args.count_per_lang * len(LANGS)} total) in isolated subprocess..."
        )
        gen_db = tmp_dir / "gen.db"
        gen_out = tmp_dir / "gen_out.json"
        gen_cmd = [
            "_worker_generate",
            "--mode",
            args.mode,
            "--data-dir",
            str(data_dir),
            "--tmp-db",
            str(gen_db),
            "--sample-json",
            str(sample_path),
            "--count-per-lang",
            str(args.count_per_lang),
            "--gen-out",
            str(gen_out),
        ]
        if args.device:
            gen_cmd.extend(["--device", args.device])
        _run_subprocess_worker(gen_cmd)
        gen_payload = json.loads(gen_out.read_text())

        print(f"[{args.mode}] Running independent MiniLM/spaCy/pymorphy3 judge subprocess...")
        judge_out = tmp_dir / "judge_out.json"
        _run_subprocess_worker(
            [
                "_worker_judge",
                "--data-dir",
                str(data_dir),
                "--gen-out",
                str(gen_out),
                "--judge-out",
                str(judge_out),
            ]
        )
        judge_payload = json.loads(judge_out.read_text())

    result = {
        "metadata": {
            "mode": args.mode,
            "count_per_lang": args.count_per_lang,
            "device": args.device or os.environ.get("SCRIPTURE_SLIP_DEVICE", "auto"),
            "measured_at": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()),
            "python": sys.executable,
            "platform": sys.platform,
        },
        "disk": disk,
        "api_rss": api_rss,
        "sqlite_latency": sqlite_latency,
        "generation": gen_payload["performance"],
        "quality": {
            "baseline_sample": judge_payload["baseline_sample_quality"],
            "generated": judge_payload["generated_quality"],
        },
        "spot_checks": judge_payload["spot_checks"],
    }

    out_path.parent.mkdir(parents=True, exist_ok=True)
    out_path.write_text(json.dumps(result, ensure_ascii=False, indent=2) + "\n")
    print(f"\nSaved metrics to {out_path}")
    _print_spot_checks(judge_payload["spot_checks"])
    return 0


def _print_spot_checks(spot_checks: list[dict[str, Any]], per_lang: int = 3) -> None:
    print("\nSide-by-side swap spot-check (baseline vs generated):")
    print("| Lang | Diff | Ref | Baseline (orig -> swap, sim) | Generated (orig -> swap, sim) | Agrees |")
    print("|---|---|---|---|---|---|")
    counts: dict[str, int] = defaultdict(int)
    for item in spot_checks:
        lang = item["lang"]
        if counts[lang] >= per_lang:
            continue
        counts[lang] += 1
        b_str = f"{item['original_word']} -> {item['baseline_flawed_word']} ({item['baseline_sim']:.2f})"
        if item["generated_flawed_word"]:
            g_orig = item.get("generated_original_word") or item["original_word"]
            g_str = f"{g_orig} -> {item['generated_flawed_word']} ({item['generated_sim']:.2f})"
        else:
            g_str = "NONE"
        print(
            f"| {lang} | {item['difficulty']} | {item['ref']} | "
            f"{b_str} | {g_str} | {item['generated_agrees']} |"
        )


# ---------------------------------------------------------------------------
# compare
# ---------------------------------------------------------------------------

def cmd_compare(args: argparse.Namespace) -> int:
    base = json.loads(Path(args.baseline).read_text())
    opt = json.loads(Path(args.optimized).read_text())

    def _fmt(val: Any, unit: str = "", pct: bool = False) -> str:
        if val is None:
            return "N/A"
        if pct:
            return f"{val * 100:.1f}%"
        if isinstance(val, float):
            return f"{val:.3f}{unit}" if abs(val) < 10 else f"{val:.2f}{unit}"
        return f"{val}{unit}"

    def _delta(b: float | None, o: float | None, pct: bool = False) -> str:
        if b is None or o is None:
            return "N/A"
        d = o - b
        if pct:
            return f"{d * 100:+.1f}pp"
        if b != 0:
            rel = (d / b) * 100.0
            return f"{d:+.2f} ({rel:+.1f}%)"
        return f"{d:+.2f}"

    rows = [
        ("Disk: Models (MB)", base["disk"]["models_mb"], opt["disk"]["models_mb"], False, " MB"),
        ("Disk: Site-packages (MB)", base["disk"]["site_packages_mb"], opt["disk"]["site_packages_mb"], False, " MB"),
        ("Disk: Total (MB)", base["disk"]["total_mb"], opt["disk"]["total_mb"], False, " MB"),
        (
            "API Idle RSS (AUTO_REPLENISH=0)",
            base["api_rss"]["auto_replenish_0"]["rss_mb"],
            opt["api_rss"]["auto_replenish_0"]["rss_mb"],
            False,
            " MB",
        ),
        (
            "API Idle RSS (AUTO_REPLENISH=1)",
            base["api_rss"]["auto_replenish_1"]["rss_mb"],
            opt["api_rss"]["auto_replenish_1"]["rss_mb"],
            False,
            " MB",
        ),
        (
            "SQLite random_puzzle p50",
            base["sqlite_latency"]["random_puzzle"]["p50_ms"],
            opt["sqlite_latency"]["random_puzzle"]["p50_ms"],
            False,
            " ms",
        ),
        (
            "SQLite random_puzzle (excl 500) p50",
            base["sqlite_latency"]["random_puzzle_exclude_500"]["p50_ms"],
            opt["sqlite_latency"]["random_puzzle_exclude_500"]["p50_ms"],
            False,
            " ms",
        ),
        (
            "SQLite random_verse p50",
            base["sqlite_latency"]["random_verse"]["p50_ms"],
            opt["sqlite_latency"]["random_verse"]["p50_ms"],
            False,
            " ms",
        ),
        (
            "Model Cold Load (s)",
            base["generation"]["model_cold_load_s"],
            opt["generation"]["model_cold_load_s"],
            False,
            " s",
        ),
        (
            "Generation Time (s)",
            base["generation"]["generation_time_s"],
            opt["generation"]["generation_time_s"],
            False,
            " s",
        ),
        (
            "Throughput (puzzles/sec)",
            base["generation"]["puzzles_per_sec"],
            opt["generation"]["puzzles_per_sec"],
            False,
            " /s",
        ),
        (
            "Generator Peak RSS (MB)",
            base["generation"]["peak_rss_mb"],
            opt["generation"]["peak_rss_mb"],
            False,
            " MB",
        ),
        (
            "Quality: Generation Yield",
            base["quality"]["generated"]["overall"]["yield_rate"],
            opt["quality"]["generated"]["overall"]["yield_rate"],
            True,
            "",
        ),
        (
            "Quality: MiniLM Sim Mean",
            base["quality"]["generated"]["overall"]["similarity"].get("mean"),
            opt["quality"]["generated"]["overall"]["similarity"].get("mean"),
            False,
            "",
        ),
        (
            "Quality: MiniLM Sim Median",
            base["quality"]["generated"]["overall"]["similarity"].get("median"),
            opt["quality"]["generated"]["overall"]["similarity"].get("median"),
            False,
            "",
        ),
        (
            "Quality: In-Band Rate",
            base["quality"]["generated"]["overall"]["in_band_rate"],
            opt["quality"]["generated"]["overall"]["in_band_rate"],
            True,
            "",
        ),
        (
            "Quality: Self-Swap Rate",
            base["quality"]["generated"]["overall"]["self_swap_rate"],
            opt["quality"]["generated"]["overall"]["self_swap_rate"],
            True,
            "",
        ),
        (
            "Quality: Agreement Rate",
            base["quality"]["generated"]["overall"]["agreement_rate"],
            opt["quality"]["generated"]["overall"]["agreement_rate"],
            True,
            "",
        ),
        (
            "Quality: Valid-Word Rate",
            base["quality"]["generated"]["overall"]["valid_word_rate"],
            opt["quality"]["generated"]["overall"]["valid_word_rate"],
            True,
            "",
        ),
    ]

    print("| Metric | Baseline | Optimized | Delta |")
    print("|---|---|---|---|")
    for label, b_val, o_val, is_pct, unit in rows:
        print(
            f"| {label} | {_fmt(b_val, unit, is_pct)} | "
            f"{_fmt(o_val, unit, is_pct)} | {_delta(b_val, o_val, is_pct)} |"
        )
    return 0


# ---------------------------------------------------------------------------
# CLI
# ---------------------------------------------------------------------------

def build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(description=__doc__)
    sub = parser.add_subparsers(dest="command", required=True)

    cap = sub.add_parser("capture", help="Capture frozen golden sample & summary")
    cap.add_argument("--db", default=str(_default_db_path()))
    cap.add_argument("--out-dir", default=str(PROJECT_ROOT / "benchmarks"))
    cap.add_argument("--seed", type=int, default=20240517)
    cap.add_argument("--force", action="store_true")
    cap.set_defaults(func=cmd_capture)

    meas = sub.add_parser("measure", help="Run full benchmark suite")
    meas.add_argument("--mode", choices=("baseline", "optimized"), required=True)
    meas.add_argument("--count-per-lang", type=int, default=15)
    meas.add_argument("--out", required=True)
    meas.add_argument("--db", default=str(_default_db_path()))
    meas.add_argument(
        "--sample", default=str(PROJECT_ROOT / "benchmarks" / "baseline_sample.json")
    )
    meas.add_argument("--latency-iters", type=int, default=50)
    meas.add_argument("--device", default=None, help="Force SCRIPTURE_SLIP_DEVICE (e.g. cpu)")
    meas.set_defaults(func=cmd_measure)

    comp = sub.add_parser("compare", help="Compare two measure JSON files")
    comp.add_argument("--baseline", required=True)
    comp.add_argument("--optimized", required=True)
    comp.set_defaults(func=cmd_compare)

    # Internal subprocess workers
    w_api = sub.add_parser("_worker_api_rss")
    w_api.add_argument("--data-dir", required=True)
    w_api.add_argument("--tmp-db", required=True)
    w_api.add_argument("--auto-replenish", required=True)
    w_api.set_defaults(func=_worker_api_rss)

    w_gen = sub.add_parser("_worker_generate")
    w_gen.add_argument("--mode", required=True)
    w_gen.add_argument("--data-dir", required=True)
    w_gen.add_argument("--tmp-db", required=True)
    w_gen.add_argument("--sample-json", required=True)
    w_gen.add_argument("--count-per-lang", type=int, required=True)
    w_gen.add_argument("--gen-out", required=True)
    w_gen.add_argument("--device", default=None)
    w_gen.set_defaults(func=_worker_generate)

    w_judge = sub.add_parser("_worker_judge")
    w_judge.add_argument("--data-dir", required=True)
    w_judge.add_argument("--gen-out", required=True)
    w_judge.add_argument("--judge-out", required=True)
    w_judge.set_defaults(func=_worker_judge)

    return parser


def main() -> int:
    parser = build_parser()
    args = parser.parse_args()
    return args.func(args)


if __name__ == "__main__":
    raise SystemExit(main())
