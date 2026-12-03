"""Tests for word tokenisation."""

from __future__ import annotations

from app.game.tokenize import render_parts, split_words, word_at


class TestSplitWords:
    def test_splits_on_whitespace(self):
        words = split_words("In the beginning God created")
        assert [w.text for w in words] == ["In", "the", "beginning", "God", "created"]

    def test_keeps_offsets(self):
        text = "In the beginning"
        for word in split_words(text):
            assert text[word.start : word.end] == word.text

    def test_handles_punctuation(self):
        words = split_words("God, and the Spirit:")
        assert [w.text for w in words] == ["God", "and", "the", "Spirit"]

    def test_handles_cyrillic(self):
        words = split_words("И сказал Бог: да будет свет.")
        assert [w.text for w in words] == ["И", "сказал", "Бог", "да", "будет", "свет"]

    def test_handles_romanian_diacritics(self):
        words = split_words("Dumnezeu a făcut cerurile și pământul.")
        assert "făcut" in [w.text for w in words]
        assert "pământul" in [w.text for w in words]

    def test_handles_apostrophes(self):
        words = split_words("s'a numit l-a")
        assert [w.text for w in words] == ["s'a", "numit", "l-a"]

    def test_empty_text(self):
        assert split_words("") == []


class TestRenderParts:
    def test_parts_reconstruct_the_text(self):
        text = "In the beginning God created the heaven and the earth."
        parts = render_parts(text)
        assert "".join(part["value"] for part in parts) == text

    def test_alternates_word_and_text(self):
        parts = render_parts("a b")
        assert [part["type"] for part in parts] == ["word", "text", "word"]

    def test_word_parts_have_indices(self):
        parts = render_parts("alpha beta gamma")
        words = [part for part in parts if part["type"] == "word"]
        assert [word["index"] for word in words] == [0, 1, 2]

    def test_empty_text_gives_no_parts(self):
        assert render_parts("") == []


class TestWordAt:
    def test_finds_the_covering_word(self):
        text = "In the beginning"
        assert word_at(text, 4).text == "the"

    def test_returns_none_outside_a_word(self):
        assert word_at("In the", 2) is None
