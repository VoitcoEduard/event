"""Tests for the Russian morphology helper."""

from __future__ import annotations

import pytest

from app.pipeline.morphology import get_russian_morphology


@pytest.fixture(scope="module")
def morphology():
    helper = get_russian_morphology()
    if helper is None:  # pragma: no cover - pymorphy is a hard dependency
        pytest.skip("pymorphy3 is not available")
    return helper


class TestFeatures:
    def test_reads_case_gender_number(self, morphology):
        features = morphology.features("свет")
        assert features["Case"] == "Nom"
        assert features["Gender"] == "Masc"
        assert features["Number"] == "Sing"

    def test_reads_an_inflected_form(self, morphology):
        features = morphology.features("светом")
        assert features["Case"] == "Ins"
        assert features["Gender"] == "Masc"
        assert features["Number"] == "Sing"

    def test_unknown_word(self, morphology):
        assert morphology.features("ыыыы") == {}


class TestInflection:
    def test_agrees_with_the_original(self, morphology):
        assert morphology.agrees("свет", "закон") is True

    def test_detects_a_gender_mismatch(self, morphology):
        assert morphology.agrees("свет", "радость") is False

    def test_detects_a_number_mismatch(self, morphology):
        assert morphology.agrees("свет", "света") is False

    def test_detects_a_case_mismatch(self, morphology):
        assert morphology.agrees("свет", "света") is False

    def test_inflects_into_the_right_form(self, morphology):
        # nominative -> accusative
        assert morphology.inflect("закон", "Acc", "Masc", "Sing") == "закон"

    def test_cannot_change_the_gender(self, morphology):
        assert morphology.inflect("радость", "Acc", "Masc", "Sing") is None


class TestInflectToMatch:
    def test_keeps_an_already_matching_word(self, morphology):
        assert morphology.inflect_to_match("закон", "свет") == "закон"

    def test_reinflects_to_the_original_case(self, morphology):
        # "света" (acc) -> "свет" (nom) to match the original
        assert morphology.inflect_to_match("света", "свет") == "свет"

    def test_reinflects_a_genitive_into_a_nominative(self, morphology):
        # the candidate "света" (genitive) is re-inflected to match "закон"
        assert morphology.inflect_to_match("света", "закон") == "свет"

    def test_returns_none_when_the_gender_cannot_match(self, morphology):
        assert morphology.inflect_to_match("радость", "свет") is None


class TestCaching:
    def test_caches_repeated_lookups_and_isolates_returned_dict(self, morphology):
        morphology._tag_of.cache_clear()
        morphology._features_cached.cache_clear()
        morphology.word_class.cache_clear()

        first = morphology.features("свет")
        second = morphology.features("свет")
        assert first == second
        assert morphology._features_cached.cache_info().hits >= 1

        # Mutating the returned dict must not corrupt the cached entry.
        first["Case"] = "Mutated"
        assert morphology.features("свет")["Case"] == "Nom"

        assert morphology.word_class("свет") == morphology.word_class("свет")
        assert morphology.word_class.cache_info().hits >= 1
        assert morphology._tag_of.cache_info().hits >= 1
