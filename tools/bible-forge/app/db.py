"""SQLite persistence layer for Scripture Slip.

The database holds two things:

``verses``
    The pristine corpus, one row per scripture verse.

``game_puzzles``
    A cache of ready-to-serve puzzles.  The background worker fills it ahead of
    time so that a player never waits on a model inference.

Both tables keep the columns described in the specification verbatim; a few
extra columns are appended for precise word highlighting, difficulty tuning and
bookkeeping.
"""

from __future__ import annotations

import random
import sqlite3
import threading
from collections.abc import Iterable, Iterator
from contextlib import contextmanager
from pathlib import Path
from typing import Any

from .config import DB_PATH, ensure_dirs

# ---------------------------------------------------------------------------
# Schema
# ---------------------------------------------------------------------------

SCHEMA = """
PRAGMA journal_mode = WAL;
PRAGMA foreign_keys = ON;

CREATE TABLE IF NOT EXISTS verses (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    lang TEXT NOT NULL,         -- 'en', 'ru', 'ro'
    translation TEXT NOT NULL,  -- 'KJV', 'Synodal', 'Cornilescu'
    book TEXT NOT NULL,         -- e.g., 'John', 'Genesis'
    chapter INTEGER NOT NULL,
    verse INTEGER NOT NULL,
    text TEXT NOT NULL,
    -- extensions -------------------------------------------------------
    book_id TEXT,               -- short corpus id, e.g. 'jo'
    word_count INTEGER DEFAULT 0,
    puzzles_generated INTEGER DEFAULT 0
);

CREATE INDEX IF NOT EXISTS idx_verses_lang ON verses(lang, translation);
CREATE INDEX IF NOT EXISTS idx_verses_ref ON verses(lang, book, chapter, verse);
CREATE INDEX IF NOT EXISTS idx_verses_sample
    ON verses(lang, translation, puzzles_generated, word_count, id);
CREATE UNIQUE INDEX IF NOT EXISTS idx_verses_unique
    ON verses(lang, translation, book, chapter, verse);

CREATE TABLE IF NOT EXISTS game_puzzles (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    lang TEXT NOT NULL,
    translation TEXT NOT NULL,
    book TEXT NOT NULL,
    chapter INTEGER NOT NULL,
    verse INTEGER NOT NULL,
    is_modified BOOLEAN NOT NULL,      -- True = flawed, False = clean control
    display_text TEXT NOT NULL,        -- The text shown to the player
    original_text TEXT NOT NULL,       -- Verification text
    original_word TEXT,                -- NULL if clean, target word replaced
    flawed_word TEXT,                  -- NULL if clean, the substitute word
    -- extensions -------------------------------------------------------
    book_id TEXT,
    flawed_start INTEGER,              -- char offset of the flaw in display_text
    flawed_end INTEGER,
    original_start INTEGER,            -- char offset in original_text
    original_end INTEGER,
    similarity REAL,                   -- cosine similarity of the swap
    difficulty TEXT,
    created_at TEXT DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_puzzles_lang ON game_puzzles(lang, is_modified);
CREATE INDEX IF NOT EXISTS idx_puzzles_lang_id ON game_puzzles(lang, id);
CREATE INDEX IF NOT EXISTS idx_puzzles_created ON game_puzzles(created_at);
"""

INDEX_MIGRATIONS = [
    "CREATE INDEX IF NOT EXISTS idx_verses_sample ON verses(lang, translation, puzzles_generated, word_count, id)",
    "CREATE INDEX IF NOT EXISTS idx_puzzles_lang_id ON game_puzzles(lang, id)",
]

MIGRATIONS = [
    # (table, column, DDL type + default)
    ("verses", "book_id", "TEXT"),
    ("verses", "word_count", "INTEGER DEFAULT 0"),
    ("verses", "puzzles_generated", "INTEGER DEFAULT 0"),
    ("game_puzzles", "book_id", "TEXT"),
    ("game_puzzles", "flawed_start", "INTEGER"),
    ("game_puzzles", "flawed_end", "INTEGER"),
    ("game_puzzles", "original_start", "INTEGER"),
    ("game_puzzles", "original_end", "INTEGER"),
    ("game_puzzles", "similarity", "REAL"),
    ("game_puzzles", "difficulty", "TEXT"),
    ("game_puzzles", "created_at", "TEXT DEFAULT CURRENT_TIMESTAMP"),
]


# ---------------------------------------------------------------------------
# Connection management
# ---------------------------------------------------------------------------

_local = threading.local()
_write_lock = threading.Lock()
_db_path: Path = DB_PATH


def set_db_path(path: Path | str) -> None:
    """Point the whole process at a different database file."""
    global _db_path
    _db_path = Path(path)
    _local.conn = None


def db_path() -> Path:
    return _db_path


def get_connection() -> sqlite3.Connection:
    """Return this thread's connection, creating it on first use."""
    conn = getattr(_local, "conn", None)
    if conn is None:
        ensure_dirs()
        conn = sqlite3.connect(_db_path, timeout=30.0, check_same_thread=False)
        conn.row_factory = sqlite3.Row
        conn.execute("PRAGMA foreign_keys = ON")
        conn.execute("PRAGMA busy_timeout = 30000")
        _local.conn = conn
    return conn


@contextmanager
def transaction() -> Iterator[sqlite3.Connection]:
    """Run a write transaction under a process-wide lock."""
    conn = get_connection()
    with _write_lock:
        try:
            conn.execute("BEGIN IMMEDIATE")
            yield conn
        except Exception:
            conn.rollback()
            raise
        else:
            conn.commit()


def init_db() -> None:
    """Create the schema (idempotent) and apply column migrations."""
    conn = get_connection()
    with _write_lock:
        conn.executescript(SCHEMA)
        conn.commit()
    _apply_migrations()


def _apply_migrations() -> None:
    conn = get_connection()
    with _write_lock:
        for table, column, ddl in MIGRATIONS:
            existing = {row["name"] for row in conn.execute(f"PRAGMA table_info({table})")}
            if column not in existing:
                conn.execute(f"ALTER TABLE {table} ADD COLUMN {column} {ddl}")
        for ddl in INDEX_MIGRATIONS:
            conn.execute(ddl)
        conn.commit()


def close_connection() -> None:
    conn = getattr(_local, "conn", None)
    if conn is not None:
        conn.close()
        _local.conn = None


# ---------------------------------------------------------------------------
# Verse repository
# ---------------------------------------------------------------------------

def insert_verses(rows: Iterable[dict[str, Any]]) -> int:
    """Insert (or replace) verse rows.  Returns the number of rows written."""
    payload = list(rows)
    if not payload:
        return 0
    sql = """
        INSERT INTO verses
            (lang, translation, book, chapter, verse, text, book_id, word_count)
        VALUES (:lang, :translation, :book, :chapter, :verse, :text, :book_id, :word_count)
        ON CONFLICT(lang, translation, book, chapter, verse)
        DO UPDATE SET
            text = excluded.text,
            book_id = excluded.book_id,
            word_count = excluded.word_count
    """
    with transaction() as conn:
        conn.executemany(sql, payload)
    return len(payload)


def verse_count(lang: str | None = None) -> int:
    conn = get_connection()
    if lang:
        row = conn.execute("SELECT COUNT(*) AS c FROM verses WHERE lang = ?", (lang,)).fetchone()
    else:
        row = conn.execute("SELECT COUNT(*) AS c FROM verses").fetchone()
    return int(row["c"])


def _sample_verse_row(
    conn: sqlite3.Connection,
    where_sql: str,
    params: list[Any],
    min_id: int,
    max_id: int,
) -> sqlite3.Row | None:
    pivot = random.randint(min_id, max_id)
    row = conn.execute(
        f"SELECT * FROM verses WHERE {where_sql} AND id >= ? ORDER BY id ASC LIMIT 1",
        [*params, pivot],
    ).fetchone()
    if row is not None:
        return row
    return conn.execute(
        f"SELECT * FROM verses WHERE {where_sql} AND id < ? ORDER BY id ASC LIMIT 1",
        [*params, pivot],
    ).fetchone()


def random_verse(
    lang: str,
    translation: str,
    *,
    min_words: int = 0,
    max_words: int = 10_000,
    exclude_used: bool = True,
) -> sqlite3.Row | None:
    """Pick a random verse that is a plausible puzzle candidate."""
    conn = get_connection()
    bounds = conn.execute(
        "SELECT MIN(id) AS min_id, MAX(id) AS max_id FROM verses WHERE lang = ? AND translation = ?",
        (lang, translation),
    ).fetchone()
    if bounds is None or bounds["min_id"] is None:
        return None
    min_id = int(bounds["min_id"])
    max_id = int(bounds["max_id"])

    clauses = ["lang = ?", "translation = ?", "word_count BETWEEN ? AND ?"]
    params: list[Any] = [lang, translation, min_words, max_words]
    if exclude_used:
        clauses.append("puzzles_generated < 3")
    row = _sample_verse_row(conn, " AND ".join(clauses), params, min_id, max_id)
    if row is not None:
        return row
    # Fall back to any verse at all (the corpus may be exhausted).
    return _sample_verse_row(
        conn, "lang = ? AND translation = ?", [lang, translation], min_id, max_id
    )


def mark_verses_generated(ids: Iterable[int]) -> None:
    ids = list(ids)
    if not ids:
        return
    placeholders = ",".join("?" for _ in ids)
    with transaction() as conn:
        conn.execute(
            f"UPDATE verses SET puzzles_generated = puzzles_generated + 1 WHERE id IN ({placeholders})",
            ids,
        )


def iter_verses(lang: str, translation: str) -> Iterator[sqlite3.Row]:
    conn = get_connection()
    yield from conn.execute(
        "SELECT * FROM verses WHERE lang = ? AND translation = ? ORDER BY book, chapter, verse",
        (lang, translation),
    )


# ---------------------------------------------------------------------------
# Puzzle repository
# ---------------------------------------------------------------------------

def insert_puzzle(puzzle: dict[str, Any]) -> int:
    sql = """
        INSERT INTO game_puzzles (
            lang, translation, book, chapter, verse, is_modified,
            display_text, original_text, original_word, flawed_word,
            book_id, flawed_start, flawed_end, original_start, original_end,
            similarity, difficulty
        ) VALUES (
            :lang, :translation, :book, :chapter, :verse, :is_modified,
            :display_text, :original_text, :original_word, :flawed_word,
            :book_id, :flawed_start, :flawed_end, :original_start, :original_end,
            :similarity, :difficulty
        )
    """
    with transaction() as conn:
        cursor = conn.execute(sql, puzzle)
        return int(cursor.lastrowid or 0)


def insert_puzzles(puzzles: Iterable[dict[str, Any]]) -> int:
    payload = list(puzzles)
    if not payload:
        return 0
    sql = """
        INSERT INTO game_puzzles (
            lang, translation, book, chapter, verse, is_modified,
            display_text, original_text, original_word, flawed_word,
            book_id, flawed_start, flawed_end, original_start, original_end,
            similarity, difficulty
        ) VALUES (
            :lang, :translation, :book, :chapter, :verse, :is_modified,
            :display_text, :original_text, :original_word, :flawed_word,
            :book_id, :flawed_start, :flawed_end, :original_start, :original_end,
            :similarity, :difficulty
        )
    """
    with transaction() as conn:
        conn.executemany(sql, payload)
    return len(payload)


_PUZZLE_SAMPLE_PROBES = 6
_PUZZLE_SAMPLE_WINDOW = 16


def random_puzzle(lang: str, *, exclude_ids: Iterable[int] = ()) -> sqlite3.Row | None:
    """Serve a cached puzzle uniformly at random, avoiding ``exclude_ids``."""
    conn = get_connection()
    total = int(
        conn.execute(
            "SELECT COUNT(*) FROM game_puzzles WHERE lang = ?",
            (lang,),
        ).fetchone()[0]
    )
    if total == 0:
        return None
    excluded = {int(i) for i in exclude_ids if i is not None}

    if not excluded:
        offset = random.randint(0, total - 1)
        return conn.execute(
            "SELECT * FROM game_puzzles WHERE lang = ? ORDER BY id ASC LIMIT 1 OFFSET ?",
            (lang, offset),
        ).fetchone()

    for _ in range(_PUZZLE_SAMPLE_PROBES):
        offset = random.randint(0, total - 1)
        rows = conn.execute(
            "SELECT * FROM game_puzzles WHERE lang = ? ORDER BY id ASC LIMIT ? OFFSET ?",
            (lang, _PUZZLE_SAMPLE_WINDOW, offset),
        ).fetchall()
        for row in rows:
            if int(row["id"]) not in excluded:
                return row
        if len(rows) < _PUZZLE_SAMPLE_WINDOW:
            wrap_rows = conn.execute(
                "SELECT * FROM game_puzzles WHERE lang = ? ORDER BY id ASC LIMIT ?",
                (lang, _PUZZLE_SAMPLE_WINDOW - len(rows)),
            ).fetchall()
            for row in wrap_rows:
                if int(row["id"]) not in excluded:
                    return row

    placeholders = ",".join("?" for _ in excluded)
    row = conn.execute(
        f"SELECT * FROM game_puzzles WHERE lang = ? AND id NOT IN ({placeholders}) "
        "ORDER BY RANDOM() LIMIT 1",
        [lang, *excluded],
    ).fetchone()
    if row is not None:
        return row

    offset = random.randint(0, total - 1)
    return conn.execute(
        "SELECT * FROM game_puzzles WHERE lang = ? ORDER BY id ASC LIMIT 1 OFFSET ?",
        (lang, offset),
    ).fetchone()


def puzzle_counts(lang: str | None = None) -> dict[str, int]:
    conn = get_connection()
    if lang:
        rows = conn.execute(
            "SELECT is_modified, COUNT(*) AS c FROM game_puzzles WHERE lang = ? GROUP BY is_modified",
            (lang,),
        ).fetchall()
    else:
        rows = conn.execute(
            "SELECT is_modified, COUNT(*) AS c FROM game_puzzles GROUP BY is_modified"
        ).fetchall()
    counts = {"clean": 0, "flawed": 0, "total": 0}
    for row in rows:
        key = "flawed" if row["is_modified"] else "clean"
        counts[key] = int(row["c"])
        counts["total"] += int(row["c"])
    return counts


def puzzle_counts_by_lang() -> dict[str, dict[str, int]]:
    conn = get_connection()
    rows = conn.execute(
        "SELECT lang, is_modified, COUNT(*) AS c FROM game_puzzles GROUP BY lang, is_modified"
    ).fetchall()
    out: dict[str, dict[str, int]] = {}
    for row in rows:
        entry = out.setdefault(row["lang"], {"clean": 0, "flawed": 0, "total": 0})
        key = "flawed" if row["is_modified"] else "clean"
        entry[key] = int(row["c"])
        entry["total"] += int(row["c"])
    return out


def get_puzzle(puzzle_id: int) -> sqlite3.Row | None:
    """Look up a single cached puzzle."""
    conn = get_connection()
    return conn.execute(
        "SELECT * FROM game_puzzles WHERE id = ?", (puzzle_id,)
    ).fetchone()


def delete_puzzles(lang: str | None = None) -> int:
    with transaction() as conn:
        if lang:
            cursor = conn.execute("DELETE FROM game_puzzles WHERE lang = ?", (lang,))
        else:
            cursor = conn.execute("DELETE FROM game_puzzles")
        return cursor.rowcount


def reset_puzzle_counters() -> None:
    with transaction() as conn:
        conn.execute("UPDATE verses SET puzzles_generated = 0")
