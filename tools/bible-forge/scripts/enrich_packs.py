"""Offline pack validation and ML-judge cache promotion helpers."""

from __future__ import annotations

import argparse
import json
from pathlib import Path


def promote_judge_cache(cache_json: Path, pack_json: Path, min_hits: int = 3) -> int:
    """Promote high-hit verified paraphrases from an exported ml_judge_cache JSON into a pack."""
    entries = json.loads(cache_json.read_text(encoding="utf-8"))
    pack = json.loads(pack_json.read_text(encoding="utf-8"))
    by_id = {item["id"]: item for item in pack.get("items", [])}

    promoted = 0
    for row in entries:
        if row.get("verdict") != "correct" or int(row.get("hitCount", 0)) < min_hits:
            continue
        item = by_id.get(row.get("itemId"))
        if not item:
            continue
        norm = str(row.get("normInput", "")).strip()
        if not norm:
            continue
        accepted = item.setdefault("acceptedAnswers", [])
        if norm not in {a.lower().strip() for a in accepted}:
            accepted.append(norm)
            promoted += 1

    if promoted:
        pack_json.write_text(json.dumps(pack, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    return promoted


def main() -> int:
    parser = argparse.ArgumentParser(description="Offline pack enrichment & cache promotion.")
    sub = parser.add_subparsers(dest="cmd", required=True)

    prom = sub.add_parser("promote-judge-cache")
    prom.add_argument("--cache-json", type=Path, required=True)
    prom.add_argument("--pack-json", type=Path, required=True)
    prom.add_argument("--min-hits", type=int, default=3)

    args = parser.parse_args()
    if args.cmd == "promote-judge-cache":
        count = promote_judge_cache(args.cache_json, args.pack_json, args.min_hits)
        print(f"promoted {count} entries into {args.pack_json}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
