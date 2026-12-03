"""Command line interface for Scripture Slip."""

from __future__ import annotations

import argparse
import inspect
import logging
import os
import subprocess
import sys

from .config import COMPACT_MODEL_DIR, DB_PATH, LANGUAGES, PROJECT_ROOT, ensure_dirs
from .corpus import ensure_corpus_files, import_corpus
from .db import init_db, puzzle_counts, verse_count


def _setup_logging(verbose: bool) -> None:
    logging.basicConfig(
        level=logging.DEBUG if verbose else logging.INFO,
        format="%(levelname).1s %(message)s",
    )


def cmd_init_db(_args: argparse.Namespace) -> int:
    ensure_dirs()
    init_db()
    print(f"database ready at {DB_PATH}")
    return 0


def cmd_import(args: argparse.Namespace) -> int:
    ensure_dirs()
    init_db()
    if not args.no_download:
        print("making sure the corpus files are cached …")
        for path in ensure_corpus_files():
            print(f"  {path}")
    langs = tuple(args.langs) if args.langs else tuple(LANGUAGES)
    print(f"importing {', '.join(langs)} …")
    for report in import_corpus(langs):
        print(f"  {report}")
    return 0


def cmd_generate(args: argparse.Namespace) -> int:
    ensure_dirs()
    init_db()
    if args.model_mode:
        os.environ["SCRIPTURE_SLIP_MODEL_MODE"] = args.model_mode
    if args.batch_size is not None:
        os.environ["SCRIPTURE_SLIP_BATCH_SIZE"] = str(args.batch_size)

    if args.subprocess:
        cmd = [sys.executable, str(PROJECT_ROOT / "scripts" / "run_worker.py")]
        if args.count is not None:
            cmd.extend(["--count", str(args.count)])
        if args.langs:
            cmd.extend(["--langs", *args.langs])
        if args.difficulty:
            cmd.extend(["--difficulty", args.difficulty])
        if args.seed is not None:
            cmd.extend(["--seed", str(args.seed)])
        if args.model_mode:
            cmd.extend(["--model-mode", args.model_mode])
        if args.batch_size is not None:
            cmd.extend(["--batch-size", str(args.batch_size)])
        return int(subprocess.run(cmd, check=False).returncode)

    from .pipeline.worker import fill_cache

    langs = tuple(args.langs) if args.langs else tuple(LANGUAGES)
    print(f"generating puzzles for {', '.join(langs)} …")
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
    for code, made in stats.per_language.items():
        print(f"  {code}: +{made}")
    print(
        f"done — {stats.generated} puzzles "
        f"({stats.flawed} flawed, {stats.clean} clean) in {stats.elapsed:.1f}s"
    )
    return 0


def cmd_prepare_models(args: argparse.Namespace) -> int:
    ensure_dirs()
    from .pipeline.prune import prepare_compact_models

    langs = tuple(args.langs) if args.langs else tuple(LANGUAGES)
    sig = inspect.signature(prepare_compact_models)
    kwargs: dict[str, object] = {}
    if "langs" in sig.parameters:
        kwargs["langs"] = langs
    elif "languages" in sig.parameters:
        kwargs["languages"] = langs
    if "force" in sig.parameters and args.force:
        kwargs["force"] = True
    if "quantize" in sig.parameters:
        kwargs["quantize"] = not args.no_quantize
    result = prepare_compact_models(**kwargs)
    print(f"compact models ready at {COMPACT_MODEL_DIR}: {result}")
    return 0


def cmd_stats(_args: argparse.Namespace) -> int:
    ensure_dirs()
    init_db()
    print(f"database: {DB_PATH}")
    print(f"{'lang':<6}{'verses':>10}{'puzzles':>10}{'flawed':>10}{'clean':>10}")
    for code, language in LANGUAGES.items():
        counts = puzzle_counts(code)
        print(
            f"{code:<6}{verse_count(code):>10}{counts['total']:>10}"
            f"{counts['flawed']:>10}{counts['clean']:>10}"
        )
        print(f"       translation: {language.translation}")
    print(f"total verses: {verse_count()}")
    return 0


def cmd_serve(args: argparse.Namespace) -> int:
    import uvicorn

    ensure_dirs()
    init_db()
    print(f"Scripture Slip → http://{args.host}:{args.port}")
    uvicorn.run("app.api:app", host=args.host, port=args.port, reload=args.reload)
    return 0


def build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(
        prog="scripture-slip",
        description="Local-first Bible word-swap puzzle game.",
    )
    parser.add_argument("-v", "--verbose", action="store_true", help="debug logging")
    sub = parser.add_subparsers(dest="command", required=True)

    sub.add_parser("init-db", help="create the SQLite schema").set_defaults(func=cmd_init_db)

    importer = sub.add_parser("import", help="import the scripture corpora")
    importer.add_argument("--langs", nargs="*", choices=sorted(LANGUAGES))
    importer.add_argument(
        "--no-download", action="store_true", help="assume the raw files are already cached"
    )
    importer.set_defaults(func=cmd_import)

    generator = sub.add_parser("generate", help="generate and cache puzzles")
    generator.add_argument("-n", "--count", type=int, default=None, help="puzzles per language")
    generator.add_argument("--langs", nargs="*", choices=sorted(LANGUAGES))
    generator.add_argument("--difficulty", choices=("easy", "medium", "hard"), default=None)
    generator.add_argument("--seed", type=int, default=None)
    generator.add_argument(
        "--model-mode",
        choices=("auto", "compact", "full"),
        default=None,
        help="ML model variant to use (default: env SCRIPTURE_SLIP_MODEL_MODE or auto)",
    )
    generator.add_argument(
        "--batch-size",
        type=int,
        default=None,
        help="batch size for two-pass generation",
    )
    generator.add_argument(
        "--subprocess",
        action="store_true",
        help="run generation in an isolated child process so ML RAM is freed on exit",
    )
    generator.set_defaults(func=cmd_generate)

    preparer = sub.add_parser(
        "prepare-models",
        help="build pruned/quantized compact ML models for low-memory hosts",
    )
    preparer.add_argument("--langs", nargs="*", choices=sorted(LANGUAGES))
    preparer.add_argument("--force", action="store_true", help="rebuild existing compact models")
    preparer.add_argument(
        "--no-quantize",
        action="store_true",
        help="skip dynamic int8 quantization after pruning",
    )
    preparer.set_defaults(func=cmd_prepare_models)

    sub.add_parser("stats", help="show corpus and cache statistics").set_defaults(func=cmd_stats)

    server = sub.add_parser("serve", help="run the web server")
    server.add_argument("--host", default="127.0.0.1")
    server.add_argument("--port", type=int, default=8000)
    server.add_argument("--reload", action="store_true")
    server.set_defaults(func=cmd_serve)

    return parser


def main(argv: list[str] | None = None) -> int:
    parser = build_parser()
    args = parser.parse_args(argv)
    _setup_logging(args.verbose)
    return int(args.func(args))


if __name__ == "__main__":  # pragma: no cover
    sys.exit(main())
