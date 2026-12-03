"""Text repair for the imported corpora.

The upstream corpus files are not perfectly clean, so the importer runs every
verse through a repair pass before it reaches the database.

What is fixed
-------------

``whitespace``
    Runs of spaces, tabs and newlines collapse into a single space and the
    verse is stripped.

``Romanian``
    * cedilla diacritics (``ş``/``ţ``) are normalised to the modern
      comma-below forms (``ș``/``ț``);
    * Romanian enclitics that were detached from their host word
      (``l -a`` → ``l-a``) are re-attached;
    * a detached dash (``pămîntul, -că``) becomes a proper em dash.

``Russian``
    The upstream Russian text lost a number of word boundaries, so that
    ``И стал свет.`` became ``И сталсвет.``.  A whitespace separated token is
    only split when it is *not* a known word of the translation but can be
    split into words that are.  The vocabulary comes from an independent
    rendering of the very same translation (the Synodal text published by
    scrollmapper), which makes the repair unambiguous.

``English``
    The King James text needs no repair beyond whitespace clean-up.
"""

from __future__ import annotations

import collections
import re
from collections.abc import Iterable, Iterator

# ---------------------------------------------------------------------------
# Generic helpers
# ---------------------------------------------------------------------------

WHITESPACE_RE = re.compile(r"\s+")

#: Diacritics that are folded away when two texts are compared.  Every entry
#: maps a single character onto a single character so that offsets stay valid.
FOLD_MAP = str.maketrans(
    {
        "ș": "s", "ț": "t", "ş": "s", "ţ": "t", "Ş": "S", "Ţ": "T",
        "î": "i", "â": "a", "ă": "a", "Î": "I", "Â": "A", "Ă": "A",
        "ё": "е", "Ё": "Ё",
    }
)

#: Characters that are considered part of a word for the repair heuristics.
WORD_CHAR_RE = re.compile(r"[^\w]", re.UNICODE)

#: A stray space in front of punctuation ("шерсти ,") left over from the source.
SPACE_BEFORE_PUNCT_RE = re.compile(r"(?<=\w)[ \t]+([,.;:!?])")


def normalize_whitespace(text: str) -> str:
    """Collapse whitespace runs, drop stray spaces before punctuation and strip."""
    text = WHITESPACE_RE.sub(" ", text)
    text = SPACE_BEFORE_PUNCT_RE.sub(r"\1", text)
    return text.strip()


def fold(text: str) -> str:
    """Fold diacritics one-to-one so character offsets are preserved."""
    return text.translate(FOLD_MAP)


def normalize_diacritics(text: str) -> str:
    """Normalise Romanian cedillas to the modern comma-below forms."""
    return (
        text.replace("ş", "ș")
        .replace("ţ", "ț")
        .replace("Ş", "Ș")
        .replace("Ţ", "Ț")
    )


def word_key(word: str) -> str:
    """A comparison key for a single word: no punctuation, folded, lower case."""
    return WORD_CHAR_RE.sub("", fold(word)).lower()


def word_frequencies(texts: Iterable[str]) -> dict[str, int]:
    """Count the words of a corpus, ignoring punctuation and case."""
    counter: collections.Counter[str] = collections.Counter()
    for text in texts:
        for token in text.split():
            key = word_key(token)
            if key:
                counter[key] += 1
    return dict(counter)


def iter_words(text: str) -> Iterator[tuple[str, int, int]]:
    """Yield ``(word, start, end)`` for every whitespace separated token."""
    for match in re.finditer(r"\S+", text):
        yield match.group(), match.start(), match.end()


# ---------------------------------------------------------------------------
# Romanian
# ---------------------------------------------------------------------------

#: Romanian enclitics that attach to the preceding word with a hyphen.
ENCLITIC_RE = re.compile(
    r"(\w)[ \t]+-(?=(?:a|al|ale|o|i|î|îi|îl|le|li|lui|lor|te|se|şi|si|"
    r"va|vă|mi|ţi|ţie|ne|me|ta|voastră|noastră|să)\b)"
)

#: A dash that got detached from the word it follows.
DETACHED_DASH_RE = re.compile(r"([,;:.—»”\"])[ \t]+-[ \t]*(?=[^\s-])")


def repair_romanian(text: str) -> str:
    """Repair diacritics, enclitic hyphens and detached dashes."""
    text = normalize_diacritics(text)
    text = ENCLITIC_RE.sub(r"\1-", text)
    text = DETACHED_DASH_RE.sub(r"\1 — ", text)
    return normalize_whitespace(text)


# ---------------------------------------------------------------------------
# Russian word-boundary repair
# ---------------------------------------------------------------------------

#: A lowercase Cyrillic letter directly followed by an uppercase one is always
#: a lost word boundary in the upstream Russian text ("сынаМатфании").
RU_BOUNDARY_RE = re.compile(r"([а-яё])([А-ЯЁ])")


class RussianWordSplitter:
    """Splits glued Russian words using a reference vocabulary.

    A token is only split when it is *not* itself a word of the translation
    but can be split into words that are.  Ambiguous cases are resolved by
    frequency and skipped when no candidate wins clearly.
    """

    def __init__(self, vocabulary: dict[str, int], *, ratio: float = 2.0) -> None:
        self.vocabulary = vocabulary
        self.ratio = ratio
        self._cache: dict[str, str | None] = {}

    # -- helpers ----------------------------------------------------------
    def _score(self, parts: list[str]) -> int:
        """Prefer candidates built from common words."""
        return sum(self.vocabulary.get(part, 0) for part in parts)

    def _candidates(self, word: str) -> list[list[str]]:
        """All valid re-segmentations, preferring the smallest number of parts."""
        two_part: list[list[str]] = []
        for i in range(1, len(word)):
            parts = [word[:i], word[i:]]
            if all(p in self.vocabulary for p in parts):
                two_part.append(parts)
        if two_part:
            return two_part
        three_part: list[list[str]] = []
        for i in range(1, len(word) - 1):
            for j in range(i + 1, len(word)):
                parts = [word[:i], word[i:j], word[j:]]
                if all(p in self.vocabulary for p in parts):
                    three_part.append(parts)
        return three_part

    def split(self, word: str) -> str | None:
        """Return the correctly segmented form of ``word`` (or ``None``)."""
        if word in self._cache:
            return self._cache[word]
        result: str | None = None
        if word not in self.vocabulary and word.isalpha() and len(word) >= 5:
            candidates = self._candidates(word)
            if candidates:
                scored = sorted(
                    ((self._score(parts), parts) for parts in candidates),
                    key=lambda item: -item[0],
                )
                best_score, best = scored[0]
                if len(scored) == 1:
                    result = " ".join(best)
                else:
                    runner_up = scored[1][0]
                    if runner_up == 0 or best_score >= self.ratio * runner_up:
                        result = " ".join(best)
        self._cache[word] = result
        return result

    # -- text level -------------------------------------------------------
    def repair_text(self, text: str) -> str:
        text = RU_BOUNDARY_RE.sub(r"\1 \2", text)
        words: list[str] = []
        for token in text.split():
            # Keep punctuation attached to the word it belongs to.
            match = re.match(r"^(?P<head>\W*)(?P<body>\w*)(?P<tail>\W*)$", token, re.UNICODE)
            if not match:
                words.append(token)
                continue
            head, body, tail = match.group("head", "body", "tail")
            if not body:
                words.append(token)
                continue
            fixed = self.split(body.lower())
            if fixed is None:
                words.append(token)
            else:
                words.append(f"{head}{fixed}{tail}")
        return normalize_whitespace(" ".join(words))


def repair_russian(text: str, splitter: RussianWordSplitter | None) -> str:
    """Repair lost word boundaries in the Russian Synodal text."""
    if splitter is None:
        return normalize_whitespace(RU_BOUNDARY_RE.sub(r"\1 \2", text))
    return splitter.repair_text(text)
