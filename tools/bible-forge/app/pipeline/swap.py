"""Generating the word swaps that turn a verse into a puzzle.

The pipeline for one verse:

1. spaCy parses the verse and picks a *content word* (noun, verb or adjective).
2. The word is replaced by the model's mask token.
3. ``xlm-roberta-base`` proposes context-aware replacements; the second and
   third best predictions are the interesting ones (the first is usually the
   original word again).
4. ``paraphrase-multilingual-MiniLM-L12-v2`` scores every candidate against the
   original word.  Only candidates inside the difficulty band survive, which
   keeps the swap "subtle" rather than absurd.
5. The candidate is put back into the verse and the verse is re-parsed.  The
   substitute has to agree with the original in part of speech and — for
   Russian and Romanian — in case, gender and number.  This is what keeps the
   swapped verse grammatically natural.
"""

from __future__ import annotations

import logging
import random
import re
from collections.abc import Sequence
from dataclasses import dataclass, field
from typing import Any

from ..config import (
    PIPELINE,
    REPLACEMENT_FALLBACK_MAX,
    REPLACEMENT_RANK_MAX,
    REPLACEMENT_RANK_MIN,
    SIMILARITY_BANDS,
    TOP_K_PREDICTIONS,
    Language,
)
from .models import MaskedPredictor, SentenceEmbedder, load_spacy

log = logging.getLogger(__name__)

#: Parts of speech that make a good swap target.
TARGET_POS = {"NOUN", "VERB", "ADJ"}

#: Morphological features that have to agree between the original word and its
#: replacement, per language.
AGREEMENT_FEATURES: dict[str, tuple[str, ...]] = {
    "en": ("Number", "Tense"),
    "ru": ("Case", "Gender", "Number", "Person", "Tense", "Aspect", "Voice"),
    "ro": ("Case", "Gender", "Number", "Definite"),
}

_BRACKETS_RE = re.compile(r"[{}]")


@dataclass
class Puzzle:
    """A ready-to-serve puzzle."""

    lang: str
    translation: str
    book: str
    chapter: int
    verse: int
    is_modified: bool
    display_text: str
    original_text: str
    original_word: str | None = None
    flawed_word: str | None = None
    book_id: str | None = None
    flawed_start: int | None = None
    flawed_end: int | None = None
    original_start: int | None = None
    original_end: int | None = None
    similarity: float | None = None
    difficulty: str | None = None

    def as_row(self) -> dict[str, Any]:
        return {
            "lang": self.lang,
            "translation": self.translation,
            "book": self.book,
            "chapter": self.chapter,
            "verse": self.verse,
            "is_modified": self.is_modified,
            "display_text": self.display_text,
            "original_text": self.original_text,
            "original_word": self.original_word,
            "flawed_word": self.flawed_word,
            "book_id": self.book_id,
            "flawed_start": self.flawed_start,
            "flawed_end": self.flawed_end,
            "original_start": self.original_start,
            "original_end": self.original_end,
            "similarity": self.similarity,
            "difficulty": self.difficulty,
        }


@dataclass
class Target:
    """A candidate word inside a verse."""

    text: str
    start: int
    end: int
    pos: str
    morph: dict[str, list[str]] = field(default_factory=dict)


@dataclass
class TargetProposal:
    """Filtered & inflected replacement candidates for a single target."""

    target: Target
    preferred: list[str]
    fallback: list[str]
    pre_validated: bool = False


@dataclass
class VerseProposal:
    """Pass-1 output for a verse before MiniLM similarity scoring."""

    verse: Any
    text: str
    difficulty: str
    targets: list[TargetProposal]


# ---------------------------------------------------------------------------
# Candidate selection
# ---------------------------------------------------------------------------

def _inside_brackets(text: str, start: int) -> bool:
    """``True`` when the offset sits inside an editorial ``{...}`` marker."""
    depth = 0
    for char in text[:start]:
        if char == "{":
            depth += 1
        elif char == "}":
            depth = max(0, depth - 1)
    return depth > 0


def morph_features(token) -> dict[str, list[str]]:
    """The morphological features of a token as ``{feature: [values]}``."""
    features: dict[str, list[str]] = {}
    for key, value in token.morph.to_dict().items():
        values = [part for part in str(value).split(",") if part]
        features[key] = values
    return features


def _is_standalone(text: str, start: int, end: int) -> bool:
    """``True`` when the span is a whole word and not part of a compound."""
    before = text[start - 1] if start > 0 else " "
    after = text[end] if end < len(text) else " "
    return not (before.isalpha() or after.isalpha())


def select_targets(doc, text: str, language: Language) -> list[Target]:
    """Pick the words of a verse that are worth swapping."""
    targets: list[Target] = []
    min_length = PIPELINE.min_word_length
    max_length = max(min_length, int(len(text) * PIPELINE.max_word_ratio))

    for token in doc:
        if token.pos_ not in TARGET_POS:
            continue
        if token.is_stop or token.like_num or not token.is_alpha:
            continue
        if len(token.text) < min_length or len(token.text) > max_length:
            continue
        if _inside_brackets(text, token.idx):
            continue
        if not _is_standalone(text, token.idx, token.idx + len(token.text)):
            continue
        targets.append(
            Target(
                text=token.text,
                start=token.idx,
                end=token.idx + len(token.text),
                pos=token.pos_,
                morph=morph_features(token),
            )
        )
    return targets


# ---------------------------------------------------------------------------
# Agreement
# ---------------------------------------------------------------------------

def _match_case(original: str, replacement: str) -> str:
    """Copy the capitalisation of ``original`` onto ``replacement``."""
    if not original or not replacement:
        return replacement
    if original[0].isupper() and not replacement[0].isupper():
        return replacement[0].upper() + replacement[1:]
    if original[0].islower() and replacement[0].isupper():
        return replacement[0].lower() + replacement[1:]
    return replacement


def agrees(
    lang: str,
    text: str,
    target: Target,
    replacement: str,
    nlp,
    morphology=None,
) -> bool:
    """Check that ``replacement`` fits grammatically where the target was."""
    if morphology is not None:
        # Check morphological agreement first so rejected candidates skip spaCy.
        if not morphology.agrees(target.text, replacement):
            return False

    swapped = text[: target.start] + replacement + text[target.end :]
    doc = nlp(swapped)

    new_token = None
    for token in doc:
        if token.idx <= target.start < token.idx + max(1, len(token.text)):
            new_token = token
            break
    if new_token is None or new_token.pos_ != target.pos:
        return False

    if morphology is not None:
        return True

    for feature in AGREEMENT_FEATURES.get(lang, ()):
        original_values = set(target.morph.get(feature, ()))
        new_values = set(new_token.morph.get(feature, ()))
        if not original_values:
            continue
        if not new_values:
            # The substitute lost a feature the original carried.
            return False
        if not original_values & new_values:
            return False
    return True


# ---------------------------------------------------------------------------
# Puzzle generation
# ---------------------------------------------------------------------------

class PuzzleGenerator:
    """Creates flawed puzzles for a single language."""

    def __init__(self, lang: str, language: Language) -> None:
        self.lang = lang
        self.language = language
        self.nlp = load_spacy(lang)
        self.predictor: MaskedPredictor | None = None
        self.embedder: SentenceEmbedder | None = None
        self._random = random.Random(PIPELINE.seed + sum(map(ord, lang)))
        self._stop_words = {word.lower() for word in self.nlp.Defaults.stop_words}
        self.morphology = None
        if lang == "ru":
            from .morphology import get_russian_morphology

            self.morphology = get_russian_morphology()

    # -- lazily loaded models ---------------------------------------------
    def ensure_predictor(self) -> None:
        if self.predictor is None:
            from .models import get_masked_predictor

            self.predictor = get_masked_predictor()

    def ensure_embedder(self) -> None:
        if self.embedder is None:
            from .models import get_embedder

            self.embedder = get_embedder()

    def ensure_models(self) -> None:
        self.ensure_predictor()
        self.ensure_embedder()

    # -- public API --------------------------------------------------------
    def clean_puzzle(self, verse) -> Puzzle:
        """A control puzzle: the untouched verse."""
        return Puzzle(
            lang=self.lang,
            translation=self.language.translation,
            book=verse["book"],
            chapter=verse["chapter"],
            verse=verse["verse"],
            is_modified=False,
            display_text=verse["text"],
            original_text=verse["text"],
            book_id=verse["book_id"],
            difficulty=None,
        )

    def flawed_puzzle(self, verse, difficulty: str = "medium") -> Puzzle | None:
        """Try to build a flawed puzzle out of ``verse``."""
        self.ensure_models()
        assert self.predictor is not None and self.embedder is not None

        text = verse["text"]
        doc = self.nlp(text)
        targets = select_targets(doc, text, self.language)
        if not targets:
            return None

        self._random.shuffle(targets)
        band = SIMILARITY_BANDS.get(difficulty, SIMILARITY_BANDS["medium"])

        for target in targets[: PIPELINE.max_attempts_per_verse]:
            puzzle = self._attempt(verse, text, target, band, difficulty)
            if puzzle is not None:
                return puzzle
        return None

    # -- two-pass batch API ------------------------------------------------
    def propose_batch(
        self,
        verses: Sequence[Any],
        difficulties: Sequence[str] | None = None,
    ) -> list[VerseProposal]:
        """Pass 1: pick targets and propose filtered/inflected candidates.

        Uses only spaCy and ``MaskedPredictor`` (never loads ``SentenceEmbedder``).
        Processes targets in rounds across the batch so verses with valid early
        proposals stop early while remaining verses are batched together.
        """
        if not verses:
            return []
        self.ensure_predictor()
        assert self.predictor is not None

        if difficulties is None:
            diff_list = ["medium"] * len(verses)
        else:
            diff_list = list(difficulties)

        mask = self.predictor.mask_token
        docs = self.nlp.pipe(verse["text"] for verse in verses)

        verse_targets: list[list[Target]] = []
        target_proposals: list[list[TargetProposal]] = []
        for verse, doc in zip(verses, docs, strict=True):
            targets = select_targets(doc, verse["text"], self.language)
            self._random.shuffle(targets)
            verse_targets.append(targets[: PIPELINE.max_attempts_per_verse])
            target_proposals.append([])

        for round_idx in range(PIPELINE.max_attempts_per_verse):
            round_items: list[tuple[int, Target]] = []
            masked_texts: list[str] = []
            for verse_idx, targets in enumerate(verse_targets):
                if round_idx >= len(targets):
                    continue
                existing = len(target_proposals[verse_idx])
                if round_idx < 4:
                    if existing >= 3:
                        continue
                elif existing > 0:
                    continue
                target = targets[round_idx]
                text = verses[verse_idx]["text"]
                round_items.append((verse_idx, target))
                masked_texts.append(f"{text[: target.start]}{mask}{text[target.end :]}")

            if not round_items:
                break

            try:
                if hasattr(self.predictor, "predict_batch"):
                    predictions_batch = self.predictor.predict_batch(
                        masked_texts,
                        top_k=TOP_K_PREDICTIONS,
                        batch_size=PIPELINE.batch_size,
                    )
                else:
                    predictions_batch = [
                        self.predictor.predict(m, top_k=TOP_K_PREDICTIONS)
                        for m in masked_texts
                    ]
            except Exception:  # pragma: no cover - defensive
                log.exception("batched masked prediction failed")
                continue

            for (verse_idx, target), predictions in zip(
                round_items, predictions_batch, strict=True
            ):
                if not predictions:
                    continue
                preferred, fallback = self._prepare_candidates(target, predictions)
                text = verses[verse_idx]["text"]
                preferred = [
                    cand
                    for cand in preferred
                    if agrees(self.lang, text, target, cand, self.nlp, self.morphology)
                ]
                fallback = [
                    cand
                    for cand in fallback
                    if agrees(self.lang, text, target, cand, self.nlp, self.morphology)
                ]
                if preferred or fallback:
                    target_proposals[verse_idx].append(
                        TargetProposal(
                            target=target,
                            preferred=preferred,
                            fallback=fallback,
                            pre_validated=True,
                        )
                    )

        proposals: list[VerseProposal] = []
        for verse, difficulty, t_props in zip(
            verses, diff_list, target_proposals, strict=True
        ):
            if t_props:
                proposals.append(
                    VerseProposal(
                        verse=verse,
                        text=verse["text"],
                        difficulty=difficulty,
                        targets=t_props,
                    )
                )
        return proposals

    def score_and_select_batch(self, proposals: Sequence[VerseProposal]) -> list[Puzzle]:
        """Pass 2: score Pass-1 candidate proposals and construct puzzles."""
        if not proposals:
            return []
        self.ensure_embedder()
        assert self.embedder is not None

        puzzles: list[Puzzle] = []
        for proposal in proposals:
            band = SIMILARITY_BANDS.get(proposal.difficulty, SIMILARITY_BANDS["medium"])
            for tp in proposal.targets:
                puzzle = self._select_from_candidates(
                    proposal.verse,
                    proposal.text,
                    tp.target,
                    band,
                    proposal.difficulty,
                    tp.preferred,
                    tp.fallback,
                    pre_validated=tp.pre_validated,
                )
                if puzzle is not None:
                    puzzles.append(puzzle)
                    break
        return puzzles

    # -- internals ---------------------------------------------------------
    def _filter_window(
        self, target: Target, window: list[tuple[str, float]]
    ) -> list[str]:
        surviving: list[str] = []
        for word, _probability in window:
            replacement = _match_case(target.text, word)
            if not self._is_valid_replacement(target, replacement):
                continue
            if self.morphology is not None:
                # Re-inflect the candidate so that it agrees with the original.
                inflected = self.morphology.inflect_to_match(replacement, target.text)
                if inflected is None:
                    continue
                replacement = _match_case(target.text, inflected)
                # Re-check after inflection to prevent self-swaps (e.g. горы -> горы).
                if not self._is_valid_replacement(target, replacement):
                    continue
            surviving.append(replacement)
        return surviving

    def _prepare_candidates(
        self, target: Target, predictions: list[tuple[str, float]]
    ) -> tuple[list[str], list[str]]:
        preferred_raw = predictions[REPLACEMENT_RANK_MIN - 1 : REPLACEMENT_RANK_MAX]
        fallback_raw = predictions[REPLACEMENT_RANK_MAX : REPLACEMENT_FALLBACK_MAX]
        return (
            self._filter_window(target, preferred_raw),
            self._filter_window(target, fallback_raw),
        )

    def _select_from_candidates(
        self,
        verse,
        text: str,
        target: Target,
        band,
        difficulty: str,
        preferred: list[str],
        fallback: list[str],
        *,
        pre_validated: bool = False,
    ) -> Puzzle | None:
        assert self.embedder is not None
        candidates = [*preferred, *fallback]
        if not candidates:
            return None

        import numpy as np

        embeddings = self.embedder.encode(
            [target.text.lower(), *[word.lower() for word in candidates]]
        )
        original_vector = embeddings[0]

        for offset, replacement in enumerate(candidates):
            similarity = float(np.dot(original_vector, embeddings[offset + 1]))
            if not (band.low <= similarity <= band.high):
                continue
            if not pre_validated and not agrees(
                self.lang, text, target, replacement, self.nlp, self.morphology
            ):
                continue
            return self._build(verse, text, target, replacement, similarity, difficulty)
        return None

    def _attempt(
        self,
        verse,
        text: str,
        target: Target,
        band,
        difficulty: str,
    ) -> Puzzle | None:
        assert self.predictor is not None and self.embedder is not None
        mask = self.predictor.mask_token
        masked = f"{text[: target.start]}{mask}{text[target.end :]}"

        try:
            predictions = self.predictor.predict(masked, top_k=TOP_K_PREDICTIONS)
        except Exception:  # pragma: no cover - defensive
            log.exception("masked prediction failed")
            return None
        if not predictions:
            return None

        preferred, fallback = self._prepare_candidates(target, predictions)
        return self._select_from_candidates(
            verse, text, target, band, difficulty, preferred, fallback
        )

    def _is_valid_replacement(self, target: Target, replacement: str) -> bool:
        if not replacement or len(replacement) < PIPELINE.min_word_length:
            return False
        if not replacement.isalpha():
            return False
        if replacement.lower() == target.text.lower():
            return False
        if len(replacement) > max(3, int(len(target.text) * 2.5)):
            return False
        # Stop words make for unsatisfying (and usually ungrammatical) swaps.
        return replacement.lower() not in self._stop_words

    def _build(
        self,
        verse,
        text: str,
        target: Target,
        replacement: str,
        similarity: float,
        difficulty: str,
    ) -> Puzzle:
        display = f"{text[: target.start]}{replacement}{text[target.end :]}"
        return Puzzle(
            lang=self.lang,
            translation=self.language.translation,
            book=verse["book"],
            chapter=verse["chapter"],
            verse=verse["verse"],
            is_modified=True,
            display_text=display,
            original_text=text,
            original_word=target.text,
            flawed_word=replacement,
            book_id=verse["book_id"],
            flawed_start=target.start,
            flawed_end=target.start + len(replacement),
            original_start=target.start,
            original_end=target.end,
            similarity=similarity,
            difficulty=difficulty,
        )
