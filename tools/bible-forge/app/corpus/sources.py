"""Corpus sources.

Every translation is read from a local JSON/XML file under ``data/raw``.  The
files are downloaded once by :func:`ensure_raw_files` and then everything works
offline.

Three source formats are supported:

``MaatheusGois``
    ``versions/{lang}/{version}.json`` — a list of 66 books, each with a list
    of chapters, each a list of verse strings.

``Scrollmapper``
    ``formats/json/{version}.json`` — ``{"translation": ..., "books": [...]}``
    where every book has ``chapters`` -> ``verses`` -> ``{"verse", "text"}``.

``USFX``
    a USFX/USFX-like XML file where the verse text lives in the element
    *tail* rather than in the element body.
"""

from __future__ import annotations

import json
import urllib.request
import xml.etree.ElementTree as ET
from collections.abc import Iterator
from dataclasses import dataclass
from pathlib import Path

from ..config import RAW_DIR

MAATHEUSGOIS_BASE = "https://raw.githubusercontent.com/MaatheusGois/bible/main/versions"
SCROLLMAPPER_BASE = "https://raw.githubusercontent.com/scrollmapper/bible_databases/master/formats/json"
OPEN_BIBLES_BASE = "https://raw.githubusercontent.com/seven1m/open-bibles/master"

USER_AGENT = "ScriptureSlip/0.1 (+local-first puzzle game)"


@dataclass(frozen=True)
class RawVerse:
    book_id: str
    chapter: int
    verse: int
    text: str


def download(url: str, destination: Path, *, force: bool = False) -> Path:
    """Fetch ``url`` into ``destination`` unless it is already cached."""
    destination.parent.mkdir(parents=True, exist_ok=True)
    if destination.exists() and not force and destination.stat().st_size > 0:
        return destination
    request = urllib.request.Request(url, headers={"User-Agent": USER_AGENT})
    with urllib.request.urlopen(request, timeout=120) as response:
        data = response.read()
    destination.write_bytes(data)
    return destination


# ---------------------------------------------------------------------------
# MaatheusGois
# ---------------------------------------------------------------------------

MAATHEUSGOIS_FILES = {
    "en": ("kjv", "kjv_en.json"),
    "ru": ("synodal", "synodal_ru.json"),
    "ro": ("cornilescu", "cornilescu_ro.json"),
}


def maatheusgois_path(lang: str, raw_dir: Path | None = None) -> Path:
    raw_dir = raw_dir or RAW_DIR
    _, filename = MAATHEUSGOIS_FILES[lang]
    return raw_dir / filename


def ensure_maatheusgois(lang: str, raw_dir: Path | None = None) -> Path:
    raw_dir = raw_dir or RAW_DIR
    version, filename = MAATHEUSGOIS_FILES[lang]
    return download(f"{MAATHEUSGOIS_BASE}/{lang}/{version}.json", raw_dir / filename)


def read_maatheusgois(path: Path) -> Iterator[RawVerse]:
    data = json.loads(path.read_text(encoding="utf-8-sig"))
    for book in data:
        book_id = book["id"]
        for chapter_index, chapter in enumerate(book["chapters"], start=1):
            for verse_index, text in enumerate(chapter, start=1):
                yield RawVerse(book_id, chapter_index, verse_index, text)


# ---------------------------------------------------------------------------
# Scrollmapper
# ---------------------------------------------------------------------------

SCROLLMAPPER_FILES = {
    "ru": ("RusSynodal", "ref_RusSynodal.json"),
    "en": ("KJV", "ref_KJV.json"),
}


def ensure_scrollmapper(lang: str, raw_dir: Path | None = None) -> Path:
    raw_dir = raw_dir or RAW_DIR
    version, filename = SCROLLMAPPER_FILES[lang]
    return download(f"{SCROLLMAPPER_BASE}/{version}.json", raw_dir / filename)


def read_scrollmapper(path: Path) -> Iterator[tuple[str, int, int, str]]:
    """Yield ``(book_name, chapter, verse, text)`` tuples."""
    data = json.loads(path.read_text(encoding="utf-8-sig"))
    for book in data["books"]:
        for chapter in book["chapters"]:
            for verse in chapter["verses"]:
                yield book["name"], int(chapter["chapter"]), int(verse["verse"]), verse["text"]


def scrollmapper_vocabulary(path: Path) -> dict[str, int]:
    """Word frequency table of a scrollmapper translation."""
    from .repair import word_frequencies

    return word_frequencies(verse[3] for verse in read_scrollmapper(path))


# ---------------------------------------------------------------------------
# USFX
# ---------------------------------------------------------------------------

USFX_FILES = {
    "ro": ("ron-rccv.usfx.xml", "ref_ron_rccv.usfx.xml"),
}


def ensure_usfx(lang: str, raw_dir: Path | None = None) -> Path:
    raw_dir = raw_dir or RAW_DIR
    filename, local = USFX_FILES[lang]
    return download(f"{OPEN_BIBLES_BASE}/{filename}", raw_dir / local)


def read_usfx(path: Path) -> Iterator[tuple[str, int, int, str]]:
    """Yield ``(book_id, chapter, verse, text)`` from a USFX file.

    USFX stores the verse text *after* the ``<v/>`` marker, i.e. in the tail of
    the element.  Inline elements such as ``<wj>`` (the words of Jesus) can
    appear inside a verse, so the text has to be collected as a document-order
    stream rather than from a single element.
    """
    from ..books import BOOKS_BY_USFM

    root = ET.parse(path).getroot()
    book_code = ""
    chapter = 0
    pending_number: int | None = None
    pending_text: list[str] = []

    def flush() -> tuple[str, int, int, str] | None:
        nonlocal pending_text
        text = " ".join(part for part in pending_text if part).strip()
        pending_text = []
        if not text or pending_number is None:
            return None
        book = BOOKS_BY_USFM.get(book_code)
        return (book.id if book else book_code), chapter, pending_number, text

    for kind, value in _usfx_stream(root):
        if kind == "BOOK":
            result = flush()
            if result is not None:
                yield result
            book_code = value
            chapter = 0
            pending_number = None
        elif kind == "CHAPTER":
            result = flush()
            if result is not None:
                yield result
            chapter = int(value)
            pending_number = None
        elif kind == "VERSE":
            result = flush()
            if result is not None:
                yield result
            pending_number = int(value)
        elif kind == "TEXT":
            pending_text.append(value)

    result = flush()
    if result is not None:
        yield result


def _usfx_stream(element: ET.Element):
    """Yield ``(kind, value)`` markers describing the document text order."""
    if element.tag == "book":
        yield "BOOK", element.get("id", "")
    elif element.tag == "c":
        yield "CHAPTER", element.get("id", "0")
    elif element.tag == "v":
        yield "VERSE", element.get("id", "0")
    if element.text:
        yield "TEXT", element.text
    for child in element:
        yield from _usfx_stream(child)
        if child.tail:
            yield "TEXT", child.tail

