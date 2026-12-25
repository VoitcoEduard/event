"""Shared pytest fixtures."""

from __future__ import annotations

import sys
from pathlib import Path

import pytest

ROOT = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT))

from app.config import LANGUAGES  # noqa: E402
from app.db import (  # noqa: E402
    delete_puzzles,
    init_db,
    insert_puzzle,
    set_db_path,
)


@pytest.fixture(scope="session", autouse=True)
def _database(tmp_path_factory) -> Path:
    """Run the whole suite against a throw-away database."""
    path = tmp_path_factory.mktemp("db") / "test.db"
    set_db_path(path)
    init_db()
    return path


@pytest.fixture
def engine():
    from app.game.engine import GameEngine

    return GameEngine()


@pytest.fixture
def clean_session():
    from app.game.engine import Session

    return Session(lang="en")


def make_puzzle_row(
    puzzle_id: int = 1,
    lang: str = "en",
    text: str = "In the beginning God created the heaven and the earth.",
    modified: bool = False,
    original_word: str | None = None,
    flawed_word: str | None = None,
    flawed_start: int | None = None,
    flawed_end: int | None = None,
) -> dict:
    """Build a puzzle row that can be inserted into the database."""
    display = text
    if modified and flawed_word is not None and flawed_start is not None:
        display = text[: flawed_start] + flawed_word + text[flawed_start + len(original_word or "") :]
    return {
        "lang": lang,
        "translation": LANGUAGES[lang].translation,
        "book": "Genesis",
        "chapter": 1,
        "verse": 1,
        "is_modified": modified,
        "display_text": display,
        "original_text": text,
        "original_word": original_word,
        "flawed_word": flawed_word,
        "book_id": "gn",
        "flawed_start": flawed_start,
        "flawed_end": flawed_end,
        "original_start": flawed_start,
        "original_end": (flawed_start + len(original_word)) if flawed_start is not None else None,
        "similarity": 0.5,
        "difficulty": "medium",
    }


@pytest.fixture
def puzzle_factory():
    """Insert puzzles and clean them up afterwards."""
    created: list[int] = []

    def _make(**kwargs):
        row = make_puzzle_row(**kwargs)
        puzzle_id = insert_puzzle(row)
        created.append(puzzle_id)
        return puzzle_id

    yield _make

    if created:
        from app.db import transaction

        placeholders = ",".join("?" for _ in created)
        with transaction() as conn:
            conn.execute(f"DELETE FROM game_puzzles WHERE id IN ({placeholders})", created)


@pytest.fixture
def clean_cache():
    delete_puzzles()
    yield
    delete_puzzles()
