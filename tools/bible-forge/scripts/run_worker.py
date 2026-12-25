#!/usr/bin/env python3
"""Pre-generate the puzzle cache.

    uv run python scripts/run_worker.py --count 1000

The worker runs ahead of the player so that the game itself never has to wait
for a model inference.
"""

from __future__ import annotations

import argparse
import inspect
import os
import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent.parent))

from app.config import LANGUAGES, ensure_dirs  # noqa: E402
from app.db import init_db, puzzle_counts  # noqa: E402


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument(
        "-n",
        "--count",
        type=int,
        default=1000,
        help="target number of cached puzzles per language (default: 1000)",
    )
    parser.add_argument(
        "--langs",
        nargs="*",
        choices=sorted(LANGUAGES),
        help="restrict the run to these languages",
    )
    parser.add_argument("--difficulty", choices=("easy", "medium", "hard"), default=None)
    parser.add_argument("--seed", type=int, default=None)
    parser.add_argument(
        "--model-mode",
        choices=("auto", "compact", "full"),
        default=None,
        help="ML model variant to use (default: env SCRIPTURE_SLIP_MODEL_MODE or auto)",
    )
    parser.add_argument(
        "--batch-size",
        type=int,
        default=None,
        help="batch size for two-pass generation",
    )
    args = parser.parse_args()

    if args.model_mode:
        os.environ["SCRIPTURE_SLIP_MODEL_MODE"] = args.model_mode
    if args.batch_size is not None:
        os.environ["SCRIPTURE_SLIP_BATCH_SIZE"] = str(args.batch_size)

    from app.pipeline.worker import fill_cache

    ensure_dirs()
    init_db()

    langs = tuple(args.langs) if args.langs else tuple(LANGUAGES)
    for lang in langs:
        counts = puzzle_counts(lang)
        print(
            f"[{lang}] cache: {counts['total']} puzzles "
            f"({counts['flawed']} flawed / {counts['clean']} clean)"
        )

    kwargs: dict[str, object] = {
        "target_per_language": args.count,
        "seed": args.seed,
        "difficulty": args.difficulty,
    }
    if (
        args.batch_size is not None
        and "batch_size" in inspect.signature(fill_cache).parameters
    ):
        kwargs["batch_size"] = args.batch_size
    stats = fill_cache(langs, **kwargs)

    print()
    for lang in langs:
        counts = puzzle_counts(lang)
        print(
            f"[{lang}] cache now: {counts['total']} puzzles "
            f"({counts['flawed']} flawed / {counts['clean']} clean)"
        )
    print(
        f"generated {stats.generated} puzzles "
        f"({stats.flawed} flawed, {stats.clean} clean) in {stats.elapsed:.1f}s"
    )
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
