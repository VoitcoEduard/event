"""Tests for the corpus repair rules."""

from __future__ import annotations

from app.corpus.repair import (
    RussianWordSplitter,
    fold,
    normalize_diacritics,
    normalize_whitespace,
    repair_romanian,
    repair_russian,
    word_frequencies,
    word_key,
)


class TestNormalisation:
    def test_collapses_whitespace(self):
        assert normalize_whitespace("  a   b \n c  ") == "a b c"

    def test_removes_space_before_punctuation(self):
        assert normalize_whitespace("шерсти , и кровь .") == "шерсти, и кровь."

    def test_normalises_romanian_diacritics(self):
        assert normalize_diacritics("ştiinţă şi Şoim") == "știință și Șoim"

    def test_fold_preserves_length(self):
        text = "știință și întuneric"
        assert len(fold(text)) == len(text)

    def test_word_key_strips_punctuation(self):
        assert word_key("«Mecuri»,") == "mecuri"

    def test_word_frequencies(self):
        counts = word_frequencies(["One two two", "THREE two"])
        assert counts["two"] == 3
        assert counts["three"] == 1


class TestRomanianRepair:
    def test_reattaches_enclitics(self):
        assert repair_romanian("l -a numit") == "l-a numit"
        assert repair_romanian("i -a zis") == "i-a zis"
        assert repair_romanian("o -o numit") == "o-o numit"

    def test_keeps_compounds_intact(self):
        assert repair_romanian("înmulţi-vă") == "înmulți-vă"

    def test_converts_detached_dash(self):
        assert repair_romanian("pămîntul, -că veţi peri") == "pămîntul, — că veți peri"

    def test_normalises_diacritics(self):
        assert "și" in repair_romanian("şi")


class TestRussianRepair:
    def test_splits_on_case_boundary(self):
        text = "И взял Фарра Аврама, сынаМатфании."
        fixed = repair_russian(text, None)
        assert "сына Матфании" in fixed

    def test_splitter_only_splits_unknown_words(self):
        splitter = RussianWordSplitter({"свет": 12, "стал": 8, "бог": 30, "всякого": 4})
        assert splitter.split("сталсвет") == "стал свет"
        assert splitter.split("свет") is None

    def test_splitter_requires_known_parts(self):
        splitter = RussianWordSplitter({"свет": 12})
        assert splitter.split("сталсвет") is None

    def test_splitter_resolves_ambiguity_by_frequency(self):
        splitter = RussianWordSplitter({"потому": 1000, "что": 5000, "по": 3000, "тому": 200})
        assert splitter.split("потомучто") == "потому что"

    def test_repair_text_keeps_punctuation(self):
        splitter = RussianWordSplitter({"свет": 12, "стал": 8})
        fixed = splitter.repair_text("И сталсвет.")
        assert fixed == "И стал свет."
