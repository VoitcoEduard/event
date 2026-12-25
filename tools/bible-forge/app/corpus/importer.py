"""Import the public-domain translations into the ``verses`` table.

Each language has its own source file and its own repair rules:

===========  ==============================  ==========================
Language     Source                          Repair
===========  ==============================  ==========================
``en``       MaatheusGois ``kjv.json``       whitespace only
``ru``       MaatheusGois ``synodal.json``   lost word boundaries
``ro``       USFX ``ron-rccv.usfx.xml``      diacritics, enclitics
===========  ==============================  ==========================
"""

from __future__ import annotations

import logging
from collections.abc import Iterator
from dataclasses import dataclass
from pathlib import Path

from ..books import display_name
from ..config import LANGUAGES, RAW_DIR
from ..db import insert_verses, set_db_path
from . import sources
from .repair import (
    RussianWordSplitter,
    normalize_diacritics,
    normalize_whitespace,
    repair_romanian,
    repair_russian,
    word_frequencies,
)

log = logging.getLogger(__name__)


@dataclass(frozen=True)
class ImportReport:
    lang: str
    translation: str
    verses: int
    skipped: int
    repaired: int

    def __str__(self) -> str:  # pragma: no cover - human output
        return (
            f"{self.lang} ({self.translation}): {self.verses} verses, "
            f"{self.repaired} repaired, {self.skipped} skipped"
        )


# ---------------------------------------------------------------------------
# Reference data
# ---------------------------------------------------------------------------

def _russian_splitter(raw_dir: Path) -> RussianWordSplitter | None:
    """Build a word splitter from an independent rendering of the Synodal text."""
    reference = raw_dir / sources.SCROLLMAPPER_FILES["ru"][1]
    if not reference.exists():
        log.warning(
            "Russian reference %s is missing - falling back to a weaker repair",
            reference,
        )
        return None
    vocabulary = word_frequencies(verse[3] for verse in sources.read_scrollmapper(reference))
    log.info("Russian repair vocabulary: %d words", len(vocabulary))
    return RussianWordSplitter(vocabulary)


# ---------------------------------------------------------------------------
# Import
# ---------------------------------------------------------------------------

def _iter_source_verses(lang: str, raw_dir: Path) -> Iterator[tuple[str, int, int, str]]:
    if lang == "ro":
        path = raw_dir / sources.USFX_FILES["ro"][1]
        yield from sources.read_usfx(path)
    else:
        path = raw_dir / sources.MAATHEUSGOIS_FILES[lang][1]
        for item in sources.read_maatheusgois(path):
            yield item.book_id, item.chapter, item.verse, item.text


def import_language(
    lang: str,
    raw_dir: Path | None = None,
    *,
    splitter: RussianWordSplitter | None = None,
    with_splitter: bool = False,
) -> ImportReport:
    """Import one language into the ``verses`` table."""
    raw_dir = raw_dir or RAW_DIR
    language = LANGUAGES[lang]
    if lang == "ru" and splitter is None and with_splitter:
        splitter = _russian_splitter(raw_dir)

    rows: list[dict[str, object]] = []
    repaired = 0
    skipped = 0

    for book_id, chapter, verse, text in _iter_source_verses(lang, raw_dir):
        original = text
        if lang == "ro":
            text = repair_romanian(text)
        elif lang == "ru":
            text = repair_russian(text, splitter)
        else:
            text = normalize_whitespace(text)

        if text != original:
            repaired += 1

        if not text.strip():
            skipped += 1
            continue

        rows.append(
            {
                "lang": lang,
                "translation": language.translation,
                "book": display_name(lang, book_id),
                "chapter": chapter,
                "verse": verse,
                "text": text,
                "book_id": book_id,
                "word_count": len(text.split()),
            }        )

    insert_verses(rows)
    return ImportReport(
        lang=lang,
        translation=language.translation,
        verses=len(rows),
        skipped=skipped,
        repaired=repaired,
    )


def import_corpus(
    langs: tuple[str, ...] | None = None,
    raw_dir: Path | None = None,
    db_path: Path | str | None = None,
) -> list[ImportReport]:
    """Import every requested language and return a per-language report."""
    raw_dir = raw_dir or RAW_DIR
    langs = tuple(langs) if langs else tuple(LANGUAGES)
    if db_path is not None:
        set_db_path(db_path)
    reports: list[ImportReport] = []
    for lang in langs:
        report = import_language(lang, raw_dir, with_splitter=True)
        reports.append(report)
        log.info("%s", report)
    return reports


def ensure_corpus_files(raw_dir: Path | None = None) -> list[Path]:
    """Download every raw corpus file that is not cached yet."""
    raw_dir = raw_dir or RAW_DIR
    paths = [
        sources.ensure_maatheusgois("en", raw_dir),
        sources.ensure_maatheusgois("ru", raw_dir),
        sources.ensure_maatheusgois("ro", raw_dir),
        sources.ensure_scrollmapper("ru", raw_dir),
        sources.ensure_usfx("ro", raw_dir),
    ]
    return paths


__all__ = [
    "ImportReport",
    "ensure_corpus_files",
    "import_corpus",
    "import_language",
    "normalize_diacritics",
]
