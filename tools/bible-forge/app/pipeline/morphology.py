"""Morphology helpers that go beyond what spaCy's tagger can do.

spaCy's small models only *guess* a token's morphological features from
context, so they frequently report a noun without a gender or with the wrong
number.  For Russian that is not good enough: a swapped word has to agree with
the word it replaces in case, gender and number, otherwise the verse stops
being natural Russian.

``pymorphy3`` (which ships with ``ru_core_news_sm``) analyses the actual word
form, so it can both

* verify that a candidate really agrees with the original, and
* **re-inflect** a candidate that the masked language model proposed in the
  wrong form.

The public API uses spaCy's feature names (``Case``, ``Gender``, ``Number``)
and values (``Nom``, ``Acc``, ``Masc``, ``Sing`` ...) so that it slots into the
rest of the pipeline; the OpenCorpora tagset is translated on the way in and
out.
"""

from __future__ import annotations

import logging
from functools import lru_cache

log = logging.getLogger(__name__)

#: OpenCorpora case grammemes -> spaCy case names.
OPEN_TO_SPACY_CASE = {
    "nomn": "Nom",
    "gen2": "Gen",
    "gent": "Gen",
    "datv": "Dat",
    "accs": "Acc",
    "ablt": "Ins",
    "loct": "Loc",
    "loc2": "Loc",
    "prep": "Prep",
}

#: spaCy case names -> OpenCorpora case grammemes.
SPACY_TO_OPEN_CASE = {
    "Nom": "nomn",
    "Gen": "gen2",
    "Dat": "datv",
    "Acc": "accs",
    "Ins": "ablt",
    "Loc": "loc2",
    "Prep": "loc2",
}

SPACY_TO_OPEN_GENDER = {"Masc": "masc", "Fem": "fem", "Neut": "neut"}
SPACY_TO_OPEN_NUMBER = {"Sing": "sing", "Plur": "plur"}

#: OpenCorpora grammemes that identify a case.
CASE_GRAMMEMES = frozenset({"nomn", "gen2", "gent", "datv", "accs", "ablt", "loct", "loc2"})

#: OpenCorpora tense grammemes -> spaCy tense names.
TENSE_GRAMMEMES = {"past": "Past", "pres": "Pres", "futr": "Fut"}

#: OpenCorpora parts of speech that are participial.
PARTICIPLE_POS = frozenset({"PRTS", "PRTF", "PRTD", "GRND"})


class RussianMorphology:
    """Case/gender/number analysis and re-inflection for Russian."""

    def __init__(self) -> None:
        import pymorphy3

        self.analyzer = pymorphy3.MorphAnalyzer()
        self._tag_of = lru_cache(maxsize=8192)(self._tag_of_uncached)
        self._features_cached = lru_cache(maxsize=8192)(self._features_uncached)
        self.word_class = lru_cache(maxsize=8192)(self._word_class_uncached)

    # -- analysis ----------------------------------------------------------
    def _tag_of_uncached(self, word: str):
        parsed = self.analyzer.parse(word)
        if not parsed:
            return None
        best = parsed[0]
        if not best.is_known:
            return None
        return best.tag

    def verb_form(self, word: str) -> str:
        """Classify a verb: ``Inf``/``Imperative``/``Finite``."""
        tag = self._tag_of(word)
        if tag is None:
            return ""
        grammemes = {str(grammeme) for grammeme in tag.grammemes}
        if "inf" in grammemes:
            return "Inf"
        if "impr" in grammemes:
            return "Imperative"
        if grammemes & set(TENSE_GRAMMEMES):
            return "Finite"
        return ""

    def verb_tense(self, word: str) -> str:
        """The tense of a finite verb (``Past``/``Pres``/``Fut``)."""
        tag = self._tag_of(word)
        if tag is None:
            return ""
        grammemes = {str(grammeme) for grammeme in tag.grammemes}
        for grammeme, name in TENSE_GRAMMEMES.items():
            if grammeme in grammemes:
                return name
        return ""

    def _word_class_uncached(self, word: str) -> tuple[str, str]:
        """A signature that has to match when a word is swapped.

        The signature distinguishes nouns, adjectives, participles and the
        different verb forms.  That matters because replacing a participle with
        a finite verb turns "не будет стеснён" into the ungrammatical
        "не будет знал".
        """
        tag = self._tag_of(word)
        if tag is None:
            return ("", "")
        grammemes = {str(grammeme) for grammeme in tag.grammemes}
        pos = str(tag.POS) if tag.POS else ""

        if pos == "VERB":
            form = self.verb_form(word)
            if form == "Finite":
                return ("Verb", "Finite:" + self.verb_tense(word))
            return ("Verb", form)
        if pos in PARTICIPLE_POS:
            return ("Participle", pos)
        if pos == "ADJS":
            # A short adjective form is really a passive participle.
            if not grammemes & CASE_GRAMMEMES:
                return ("Participle", "ADJS")
            return ("Adjective", pos)
        if pos in ("ADJ", "ADP", "ADV", "NUM", "NOUN", "NPRO", "PRON", "CONJ", "PART", "INTJ"):
            return (pos, pos)
        return (pos, pos)

    def _features_uncached(self, word: str) -> dict[str, str]:
        tag = self._tag_of(word)
        if tag is None:
            return {}
        # The tag attributes are grammeme objects, so they have to be
        # stringified before they can be compared with plain strings.
        case = str(tag.case) if tag.case else ""
        gender = str(tag.gender) if tag.gender else ""
        number = str(tag.number) if tag.number else ""
        features: dict[str, str] = {}
        if case:
            features["Case"] = OPEN_TO_SPACY_CASE.get(case, case)
        if gender:
            features["Gender"] = {
                "masc": "Masc", "fem": "Fem", "neut": "Neut"
            }.get(gender, gender)
        if number:
            features["Number"] = {
                "sing": "Sing", "plur": "Plur"
            }.get(number, number)
        return features

    def features(self, word: str) -> dict[str, str]:
        """Return ``{'Case', 'Gender', 'Number'}`` for a word form.

        An unknown word yields an empty dictionary.
        """
        return dict(self._features_cached(word))

    # -- inflection --------------------------------------------------------
    def inflect(self, word: str, case: str, gender: str, number: str) -> str | None:
        """Inflect ``word`` to the requested case/gender/number."""
        required: set[str] = set()
        if case in SPACY_TO_OPEN_CASE:
            required.add(SPACY_TO_OPEN_CASE[case])
        if gender in SPACY_TO_OPEN_GENDER:
            required.add(SPACY_TO_OPEN_GENDER[gender])
        if number in SPACY_TO_OPEN_NUMBER:
            required.add(SPACY_TO_OPEN_NUMBER[number])
        if not required:
            return None
        parsed = self.analyzer.parse(word)
        if not parsed:
            return None
        result = parsed[0].inflect(required)
        return result.word if result is not None else None

    # -- agreement ---------------------------------------------------------
    def agrees(self, original: str, candidate: str) -> bool:
        """Do ``candidate`` and ``original`` agree grammatically?"""
        original_features = self.features(original)
        candidate_features = self.features(candidate)
        if not original_features or not candidate_features:
            return False

        # The word class has to match: a participle cannot become a finite
        # verb, an infinitive cannot become a past tense verb and so on.
        if self.word_class(original) != self.word_class(candidate):
            return False

        for feature in ("Gender", "Number", "Case"):
            left = original_features.get(feature, "")
            right = candidate_features.get(feature, "")
            if not left or not right:
                continue
            if left != right:
                return False
        return True

    def inflect_to_match(self, candidate: str, original: str) -> str | None:
        """Re-inflect ``candidate`` so that it agrees with ``original``."""
        original_features = self.features(original)
        if not original_features:
            return None
        if self.agrees(original, candidate):
            return candidate
        inflected = self.inflect(
            candidate,
            original_features.get("Case", ""),
            original_features.get("Gender", ""),
            original_features.get("Number", ""),
        )
        if inflected is None:
            return None
        if self.agrees(original, inflected):
            return inflected
        return None


@lru_cache(maxsize=1)
def get_russian_morphology() -> RussianMorphology | None:
    """Return the shared analyzer, or ``None`` when pymorphy is unavailable."""
    try:
        return RussianMorphology()
    except Exception:  # pragma: no cover - defensive
        log.warning("pymorphy3 is not available, falling back to spaCy agreement")
        return None
