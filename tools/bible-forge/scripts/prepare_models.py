"""Build pruned, INT8-quantized compact models under ``data/models/compact/``.

Usage:
    SCRIPTURE_SLIP_DATA=/Users/eduard/bible2/data python scripts/prepare_models.py
"""

from __future__ import annotations

import argparse
import sqlite3
import sys
import time
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent.parent))

from app.config import DB_PATH, MASK_LM_MODEL, MODEL_DIR, SIMILARITY_MODEL, apply_hf_env  # noqa: E402
from app.pipeline.compact import (  # noqa: E402
    compact_models_ready,
    load_compact_embedder,
    load_compact_masked_lm,
)
from app.pipeline.prune import (  # noqa: E402
    prune_and_quantize_embedder,
    prune_and_quantize_masked_lm,
)


def _format_mb(num_bytes: int) -> str:
    return f"{num_bytes / (1024 * 1024):.1f} MB"


def _hub_model_bytes(model_name: str) -> int:
    from transformers.utils.hub import cached_file

    cfg_path = Path(cached_file(model_name, "config.json"))
    snap_dir = cfg_path.parent
    total = 0
    for f in snap_dir.iterdir():
        target = f.resolve() if f.is_symlink() else f
        if target.is_file():
            total += target.stat().st_size
    return total


def _run_sanity_check(compact_dir: Path, db_path: Path) -> None:
    import numpy as np
    import torch
    from transformers import AutoModel, AutoModelForMaskedLM, AutoTokenizer

    print("\n[sanity] loading compact models...")
    t0 = time.perf_counter()
    c_mlm_tok, c_mlm = load_compact_masked_lm(compact_dir)
    mlm_load_s = time.perf_counter() - t0

    t0 = time.perf_counter()
    c_emb_tok, c_emb = load_compact_embedder(compact_dir)
    emb_load_s = time.perf_counter() - t0
    print(f"[sanity] compact load times: MLM={mlm_load_s:.2f}s, MiniLM={emb_load_s:.2f}s")

    # 1. Zero unexpected <unk> on sample verses across all 3 languages
    if db_path.exists():
        conn = sqlite3.connect(f"file:{db_path}?mode=ro", uri=True)
        try:
            unk_total = 0
            for lang in ("en", "ru", "ro"):
                rows = conn.execute(
                    "SELECT text FROM verses WHERE lang = ? LIMIT 100", (lang,)
                ).fetchall()
                for (text,) in rows:
                    ids = c_mlm_tok.encode(text, add_special_tokens=False)
                    unk_total += ids.count(c_mlm_tok.unk_token_id)
            print(f"[sanity] UNK count across 300 sample verses (3 langs): {unk_total}")
            assert unk_total == 0, f"Expected 0 UNKs, got {unk_total}"
        finally:
            conn.close()

    # 2. Top-5 MLM predictions comparison
    samples = [
        ("en", "In the beginning God created the <mask> and the earth."),
        ("ru", "В начале сотворил <mask> небо и землю."),
        ("ro", "La început, Dumnezeu a făcut <mask> și pământul."),
    ]
    f_mlm_tok = AutoTokenizer.from_pretrained(MASK_LM_MODEL)
    f_mlm = AutoModelForMaskedLM.from_pretrained(MASK_LM_MODEL).eval()

    print("\n[sanity] Masked LM top-5 comparison (full vs compact):")
    t_inf_total = 0.0
    for lang, text in samples:
        # Full
        f_enc = f_mlm_tok(text, return_tensors="pt")
        f_pos = int((f_enc["input_ids"] == f_mlm_tok.mask_token_id).nonzero(as_tuple=False)[0][1])
        with torch.inference_mode():
            f_logits = f_mlm(**f_enc).logits[0, f_pos]
        f_top = [
            f_mlm_tok.convert_ids_to_tokens(i)
            for i in torch.topk(f_logits, k=5).indices.tolist()
        ]

        # Compact
        t1 = time.perf_counter()
        c_enc = c_mlm_tok(text, return_tensors="pt")
        c_pos = int((c_enc["input_ids"] == c_mlm_tok.mask_token_id).nonzero(as_tuple=False)[0][1])
        with torch.inference_mode():
            c_logits = c_mlm.logits_at_position(
                c_enc["input_ids"], c_enc["attention_mask"], c_pos
            )[0]
        t_inf_total += time.perf_counter() - t1
        c_top = [
            c_mlm_tok.convert_ids_to_tokens(i)
            for i in torch.topk(c_logits, k=5).indices.tolist()
        ]
        overlap = len(set(f_top) & set(c_top))
        print(f"  [{lang}] full={f_top} | compact={c_top} | overlap={overlap}/5")
    print(f"[sanity] compact MLM avg inference: {t_inf_total / len(samples) * 1000:.1f} ms")

    del f_mlm, f_mlm_tok

    # 3. MiniLM cosine similarity comparison
    pairs = [
        ("en", "heaven", "sky"),
        ("en", "heaven", "chariot"),
        ("ru", "небо", "земля"),
        ("ru", "небо", "слово"),
        ("ro", "cerurile", "pământul"),
    ]
    f_emb_tok = AutoTokenizer.from_pretrained(SIMILARITY_MODEL)
    f_emb = AutoModel.from_pretrained(SIMILARITY_MODEL).eval()

    def _encode(tok, mod, texts):
        enc = tok(texts, padding=True, truncation=True, max_length=128, return_tensors="pt")
        with torch.inference_mode():
            out = mod(input_ids=enc["input_ids"], attention_mask=enc["attention_mask"])
        h = out.last_hidden_state
        mask = enc["attention_mask"].unsqueeze(-1).to(h.dtype)
        pooled = (h * mask).sum(dim=1) / mask.sum(dim=1).clamp(min=1e-9)
        return torch.nn.functional.normalize(pooled, p=2, dim=1).numpy()

    print("\n[sanity] MiniLM cosine similarity (full vs compact):")
    diffs = []
    for lang, a, b in pairs:
        fv = _encode(f_emb_tok, f_emb, [a, b])
        cv = _encode(c_emb_tok, c_emb, [a, b])
        f_sim = float(np.dot(fv[0], fv[1]))
        c_sim = float(np.dot(cv[0], cv[1]))
        diffs.append(abs(f_sim - c_sim))
        print(f"  [{lang}] ({a}, {b}): full={f_sim:.4f} | compact={c_sim:.4f} | diff={abs(f_sim - c_sim):.4f}")
    print(f"[sanity] MiniLM mean abs sim diff: {sum(diffs)/len(diffs):.4f}")


def main() -> int:
    parser = argparse.ArgumentParser(description="Build compact pruned/INT8 models")
    parser.add_argument("--compact-dir", type=Path, default=MODEL_DIR / "compact")
    parser.add_argument("--db", type=Path, default=DB_PATH)
    parser.add_argument("--skip-check", action="store_true")
    args = parser.parse_args()

    apply_hf_env()
    t0 = time.perf_counter()

    print(f"[prepare] building compact models in {args.compact_dir} ...")
    mlm_meta = prune_and_quantize_masked_lm(
        MASK_LM_MODEL, dst_dir=args.compact_dir / "xlm-roberta-base", db_path=args.db
    )
    emb_meta = prune_and_quantize_embedder(
        SIMILARITY_MODEL, dst_dir=args.compact_dir / "minilm", db_path=args.db
    )

    orig_mlm_bytes = _hub_model_bytes(MASK_LM_MODEL)
    orig_emb_bytes = _hub_model_bytes(SIMILARITY_MODEL)
    total_orig = orig_mlm_bytes + orig_emb_bytes
    total_compact = mlm_meta["disk_bytes"] + emb_meta["disk_bytes"]

    print("\n=== Compact Model Summary ===")
    print(
        f"xlm-roberta-base: vocab {mlm_meta['orig_vocab_size']} -> {mlm_meta['pruned_vocab_size']} "
        f"| disk {_format_mb(orig_mlm_bytes)} -> {_format_mb(mlm_meta['disk_bytes'])}"
    )
    print(
        f"minilm:           vocab {emb_meta['orig_vocab_size']} -> {emb_meta['pruned_vocab_size']} "
        f"| disk {_format_mb(orig_emb_bytes)} -> {_format_mb(emb_meta['disk_bytes'])}"
    )
    print(
        f"TOTAL disk:       {_format_mb(total_orig)} -> {_format_mb(total_compact)} "
        f"({total_orig / max(1, total_compact):.1f}x smaller) in {time.perf_counter() - t0:.1f}s"
    )
    assert compact_models_ready(args.compact_dir)

    if not args.skip_check:
        _run_sanity_check(args.compact_dir, args.db)

    return 0


if __name__ == "__main__":
    raise SystemExit(main())
