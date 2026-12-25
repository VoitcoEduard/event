"""Turning a verse into the clickable word list the front-end renders."""

from __future__ import annotations

import re
from dataclasses import dataclass

#: Letters (in every supported script) plus digits, apostrophes and hyphens.
#: Hyphens matter for Romanian enclitics ("l-a", "sfinţit-o") and for English
#: compounds ("everlasting"-style spellings).
WORD_RE = re.compile(r"[^\W_]+(?:['’\-][^\W_]+)*", re.UNICODE)


@dataclass(frozen=True)
class Word:
    """A single clickable word."""

    index: int
    text: str
    start: int
    end: int

    def as_dict(self) -> dict[str, object]:
        return {"index": self.index, "text": self.text, "start": self.start, "end": self.end}


def split_words(text: str) -> list[Word]:
    """Split ``text`` into words with their character offsets."""
    words: list[Word] = []
    for index, match in enumerate(WORD_RE.finditer(text)):
        words.append(
            Word(
                index=index,
                text=match.group(),
                start=match.start(),
                end=match.end(),
            )
        )
    return words


def render_parts(text: str) -> list[dict[str, object]]:
    """Return the text as an alternating list of words and plain separators.

    The front-end renders the parts in order, wrapping every word in a
    clickable element.  Keeping the separators explicit means the verse is
    displayed exactly as it is stored.
    """
    parts: list[dict[str, object]] = []
    cursor = 0
    for word in split_words(text):
        if word.start > cursor:
            parts.append({"type": "text", "value": text[cursor : word.start]})
        parts.append({"type": "word", "value": word.text, **word.as_dict()})
        cursor = word.end
    if cursor < len(text):
        parts.append({"type": "text", "value": text[cursor:]})
    return parts


def word_at(text: str, offset: int) -> Word | None:
    """Return the word that covers ``offset`` (or ``None``)."""
    for word in split_words(text):
        if word.start <= offset < word.end:
            return word
    return None
