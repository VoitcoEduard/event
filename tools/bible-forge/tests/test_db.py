"""Tests for the SQLite layer and the corpus importer."""

from __future__ import annotations

from app.books import BOOKS, BOOKS_BY_USFM, display_name, reference
from app.corpus.repair import normalize_whitespace
from app.db import (
    get_connection,
    get_puzzle,
    insert_verses,
    puzzle_counts,
    random_puzzle,
    random_verse,
    transaction,
    verse_count,
)


class TestSchema:
    def test_tables_exist(self):
        from app.db import get_connection

        conn = get_connection()
        tables = {
            row["name"]
            for row in conn.execute("SELECT name FROM sqlite_master WHERE type='table'")
        }
        assert {"verses", "game_puzzles"} <= tables

    def test_sampling_indexes_exist(self):
        conn = get_connection()
        indexes = {
            row["name"]
            for row in conn.execute("SELECT name FROM sqlite_master WHERE type='index'")
        }
        assert "idx_verses_sample" in indexes
        assert "idx_puzzles_lang_id" in indexes

    def test_spec_columns_are_present(self):
        from app.db import get_connection

        conn = get_connection()
        verse_columns = {row["name"] for row in conn.execute("PRAGMA table_info(verses)")}
        for column in ("id", "lang", "translation", "book", "chapter", "verse", "text"):
            assert column in verse_columns

        puzzle_columns = {row["name"] for row in conn.execute("PRAGMA table_info(game_puzzles)")}
        for column in (
            "id", "lang", "translation", "book", "chapter", "verse", "is_modified",
            "display_text", "original_text", "original_word", "flawed_word",
        ):
            assert column in puzzle_columns


class TestVerseRepository:
    def test_insert_and_count(self):
        rows = [
            {
                "lang": "xx",
                "translation": "Test",
                "book": "Genesis",
                "chapter": 1,
                "verse": 1,
                "text": "Hello world",
                "book_id": "gn",
                "word_count": 2,
            }
        ]
        assert insert_verses(rows) == 1
        assert verse_count("xx") == 1

    def test_insert_is_idempotent(self):
        rows = [
            {
                "lang": "yy",
                "translation": "Test",
                "book": "Genesis",
                "chapter": 1,
                "verse": 1,
                "text": "Hello world",
                "book_id": "gn",
                "word_count": 2,
            }
        ]
        insert_verses(rows)
        insert_verses([dict(rows[0], text="Hello again")])
        assert verse_count("yy") == 1


class TestPuzzleRepository:
    def test_insert_and_fetch(self, puzzle_factory):
        puzzle_id = puzzle_factory(lang="en")
        row = get_puzzle(puzzle_id)
        assert row is not None
        assert row["lang"] == "en"
        assert row["is_modified"] == 0

    def test_random_puzzle_respects_the_language(self, puzzle_factory):
        puzzle_factory(lang="en")
        puzzle_factory(lang="ru")
        for _ in range(10):
            row = random_puzzle("ru")
            assert row["lang"] == "ru"

    def test_counts_split_clean_and_flawed(self, puzzle_factory):
        puzzle_factory(lang="en")
        puzzle_factory(lang="en", modified=True, original_word="a", flawed_word="b",
                       flawed_start=0, flawed_end=1)
        counts = puzzle_counts("en")
        assert counts["total"] == 2
        assert counts["clean"] == 1
        assert counts["flawed"] == 1

    def test_random_puzzle_empty_returns_none(self):
        assert random_puzzle("zz") is None

    def test_random_puzzle_single_row_and_exclude_fallback(self, puzzle_factory):
        pid = puzzle_factory(lang="en")
        assert random_puzzle("en")["id"] == pid
        # When all rows are excluded, still falls back to returning a row.
        assert random_puzzle("en", exclude_ids=[pid])["id"] == pid

    def test_random_puzzle_avoids_excluded_and_wraps_around(self, puzzle_factory, monkeypatch):
        pid1 = puzzle_factory(lang="en")
        pid2 = puzzle_factory(lang="en")
        # Force offset to 1 (pid2) so the window hits only pid2 (excluded), testing wrap-around.
        monkeypatch.setattr("app.db.random.randint", lambda _a, _b: 1)
        for _ in range(5):
            row = random_puzzle("en", exclude_ids=[pid2])
            assert row is not None
            assert row["id"] == pid1

    def test_random_puzzle_sparse_ids(self, puzzle_factory):
        ids = [puzzle_factory(lang="en") for _ in range(20)]
        with transaction() as conn:
            # Keep only the first and last rows to create a large sparse gap.
            conn.execute(
                "DELETE FROM game_puzzles WHERE id > ? AND id < ?",
                (ids[0], ids[-1]),
            )
        seen = {random_puzzle("en")["id"] for _ in range(25)}
        assert seen <= {ids[0], ids[-1]}
        assert len(seen) >= 1
        assert random_puzzle("en", exclude_ids=[ids[0]])["id"] == ids[-1]
        assert random_puzzle("en", exclude_ids=[ids[-1]])["id"] == ids[0]

    def test_random_verse_sparse_and_wrap_around(self, monkeypatch):
        rows = [
            {
                "lang": "tt",
                "translation": "Test",
                "book": "Genesis",
                "chapter": 1,
                "verse": i,
                "text": "One two three four five six seven",
                "book_id": "gn",
                "word_count": 7 if i in (1, 20) else 2,
            }
            for i in range(1, 21)
        ]
        insert_verses(rows)
        conn = get_connection()
        v1 = conn.execute(
            "SELECT id FROM verses WHERE lang = 'tt' AND verse = 1"
        ).fetchone()["id"]
        v20 = conn.execute(
            "SELECT id FROM verses WHERE lang = 'tt' AND verse = 20"
        ).fetchone()["id"]
        with transaction() as tx:
            tx.execute("DELETE FROM verses WHERE lang = 'tt' AND id > ? AND id < ?", (v1, v20))
            tx.execute("UPDATE verses SET puzzles_generated = 3 WHERE id = ?", (v20,))

        # Force pivot to v20 (which has puzzles_generated=3) -> must wrap around to v1.
        monkeypatch.setattr("app.db.random.randint", lambda _a, _b: v20)
        picked = random_verse("tt", "Test", min_words=5, max_words=20, exclude_used=True)
        assert picked is not None
        assert picked["id"] == v1

        # When all verses are exhausted, falls back to any verse for (lang, translation).
        with transaction() as tx:
            tx.execute("UPDATE verses SET puzzles_generated = 3 WHERE id = ?", (v1,))
        fallback = random_verse("tt", "Test", min_words=5, max_words=20, exclude_used=True)
        assert fallback is not None
        assert fallback["id"] in (v1, v20)


class TestBooks:
    def test_sixty_six_books(self):
        assert len(BOOKS) == 66

    def test_book_ids_are_unique(self):
        assert len({book.id for book in BOOKS}) == 66

    def test_every_book_has_all_three_names(self):
        for book in BOOKS:
            assert book.en and book.ru and book.ro

    def test_usfm_codes_are_unique(self):
        assert len(BOOKS_BY_USFM) == 66

    def test_display_name_uses_the_right_language(self):
        assert display_name("en", "jo") == "John"
        assert display_name("ru", "jo") == "Иоанн"
        assert display_name("ro", "jo") == "Ioan"

    def test_reference_formatting(self):
        assert reference("en", "gn", 1, 1) == "Genesis 1:1"

    def test_unknown_book_falls_back_to_the_id(self):
        assert display_name("en", "zz") == "zz"


class TestCorpusQuality:
    """The imported corpus must be free of the upstream defects."""

    def test_no_cedilla_diacritics_in_romanian(self):
        from app.db import get_connection

        conn = get_connection()
        rows = conn.execute("SELECT text FROM verses WHERE lang = 'ro' LIMIT 2000").fetchall()
        for row in rows:
            assert "ş" not in row["text"]
            assert "ţ" not in row["text"]

    def test_no_glued_russian_words(self):
        import re

        from app.db import get_connection

        conn = get_connection()
        rows = conn.execute("SELECT text FROM verses WHERE lang = 'ru' LIMIT 2000").fetchall()
        for row in rows:
            assert not re.search(r"[а-яё][А-ЯЁ]", row["text"])

    def test_no_stray_whitespace(self):
        from app.db import get_connection

        conn = get_connection()
        rows = conn.execute("SELECT text FROM verses LIMIT 2000").fetchall()
        for row in rows:
            assert row["text"] == normalize_whitespace(row["text"])
