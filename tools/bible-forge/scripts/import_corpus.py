#!/usr/bin/env python3
"""Import the scripture corpora into SQLite.

    uv run python scripts/import_corpus.py [--langs en ru ro]
"""

from __future__ import annotations

import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent.parent))

from app.cli import main  # noqa: E402

if __name__ == "__main__":
    raise SystemExit(main(["import", *sys.argv[1:]]))
