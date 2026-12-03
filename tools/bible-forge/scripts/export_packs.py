"""Export canonical Bible metadata, Scripture Slip packs, and tokenizer golden fixtures."""

from __future__ import annotations

import argparse
import gzip
import json
import sqlite3
import sys
from pathlib import Path

FORGE_ROOT = Path(__file__).resolve().parent.parent
REPO_ROOT = FORGE_ROOT.parent.parent
sys.path.insert(0, str(FORGE_ROOT))

from app.books import BOOKS, BOOKS_BY_ID, BOOKS_BY_USFM  # noqa: E402
from app.game.tokenize import render_parts, split_words  # noqa: E402

CANONICAL_TRANSLATIONS = {
    "en": "KJV",
    "ru": "Синодальный",
    "ro": "Cornilescu",
}

# Canonical 66-book names matching frontend/src/data/bibleBooks.js
CANONICAL_BOOKS = [
    ("gen", "ot", "Genesis", "Geneza", "Бытие"),
    ("exo", "ot", "Exodus", "Exodul", "Исход"),
    ("lev", "ot", "Leviticus", "Leviticul", "Левит"),
    ("num", "ot", "Numbers", "Numeri", "Числа"),
    ("deu", "ot", "Deuteronomy", "Deuteronomul", "Второзаконие"),
    ("jos", "ot", "Joshua", "Iosua", "Иисус Навин"),
    ("jdg", "ot", "Judges", "Judecători", "Судьи"),
    ("rut", "ot", "Ruth", "Rut", "Руфь"),
    ("1sa", "ot", "1 Samuel", "1 Samuel", "1 Царств"),
    ("2sa", "ot", "2 Samuel", "2 Samuel", "2 Царств"),
    ("1ki", "ot", "1 Kings", "1 Împărați", "3 Царств"),
    ("2ki", "ot", "2 Kings", "2 Împărați", "4 Царств"),
    ("1ch", "ot", "1 Chronicles", "1 Cronici", "1 Паралипоменон"),
    ("2ch", "ot", "2 Chronicles", "2 Cronici", "2 Паралипоменон"),
    ("ezr", "ot", "Ezra", "Ezra", "Ездра"),
    ("neh", "ot", "Nehemiah", "Neemia", "Неемия"),
    ("est", "ot", "Esther", "Estera", "Есфирь"),
    ("job", "ot", "Job", "Iov", "Иов"),
    ("psa", "ot", "Psalms", "Psalmii", "Псалтирь"),
    ("pro", "ot", "Proverbs", "Proverbele", "Притчи"),
    ("ecc", "ot", "Ecclesiastes", "Eclesiastul", "Екклесиаст"),
    ("sng", "ot", "Song of Solomon", "Cântarea Cântărilor", "Песнь Песней"),
    ("isa", "ot", "Isaiah", "Isaia", "Исаия"),
    ("jer", "ot", "Jeremiah", "Ieremia", "Иеремия"),
    ("lam", "ot", "Lamentations", "Plângerile lui Ieremia", "Плач Иеремии"),
    ("ezk", "ot", "Ezekiel", "Ezechiel", "Иезекииль"),
    ("dan", "ot", "Daniel", "Daniel", "Даниил"),
    ("hos", "ot", "Hosea", "Osea", "Осия"),
    ("jol", "ot", "Joel", "Ioel", "Иоиль"),
    ("amo", "ot", "Amos", "Amos", "Амос"),
    ("oba", "ot", "Obadiah", "Obadia", "Авдий"),
    ("jon", "ot", "Jonah", "Iona", "Иона"),
    ("mic", "ot", "Micah", "Mica", "Михей"),
    ("nam", "ot", "Nahum", "Naum", "Наум"),
    ("hab", "ot", "Habakkuk", "Habacuc", "Аввакум"),
    ("zep", "ot", "Zephaniah", "Țefania", "Софония"),
    ("hag", "ot", "Haggai", "Hagai", "Аггей"),
    ("zec", "ot", "Zechariah", "Zaharia", "Захария"),
    ("mal", "ot", "Malachi", "Maleahi", "Малахия"),
    ("mat", "nt", "Matthew", "Matei", "От Матфея"),
    ("mrk", "nt", "Mark", "Marcu", "От Марка"),
    ("luk", "nt", "Luke", "Luca", "От Луки"),
    ("jhn", "nt", "John", "Ioan", "От Иоанна"),
    ("act", "nt", "Acts", "Faptele Apostolilor", "Деяния"),
    ("rom", "nt", "Romans", "Romani", "Римлянам"),
    ("1co", "nt", "1 Corinthians", "1 Corinteni", "1 Коринфянам"),
    ("2co", "nt", "2 Corinthians", "2 Corinteni", "2 Коринфянам"),
    ("gal", "nt", "Galatians", "Galateni", "Галатам"),
    ("eph", "nt", "Ephesians", "Efeseni", "Ефесянам"),
    ("php", "nt", "Philippians", "Filipeni", "Филиппийцам"),
    ("col", "nt", "Colossians", "Coloseni", "Колоссянам"),
    ("1th", "nt", "1 Thessalonians", "1 Tesaloniceni", "1 Фессалоникийцам"),
    ("2th", "nt", "2 Thessalonians", "2 Tesaloniceni", "2 Фессалоникийцам"),
    ("1ti", "nt", "1 Timothy", "1 Timotei", "1 Тимофею"),
    ("2ti", "nt", "2 Timothy", "2 Timotei", "2 Тимофею"),
    ("tit", "nt", "Titus", "Tit", "Титу"),
    ("phm", "nt", "Philemon", "Filimon", "Филимону"),
    ("heb", "nt", "Hebrews", "Evrei", "Евреям"),
    ("jas", "nt", "James", "Iacov", "Иакова"),
    ("1pe", "nt", "1 Peter", "1 Petru", "1 Петра"),
    ("2pe", "nt", "2 Peter", "2 Petru", "2 Петра"),
    ("1jn", "nt", "1 John", "1 Ioan", "1 Иоанна"),
    ("2jn", "nt", "2 John", "2 Ioan", "2 Иоанна"),
    ("3jn", "nt", "3 John", "3 Ioan", "3 Иоанна"),
    ("jud", "nt", "Jude", "Iuda", "Иуды"),
    ("rev", "nt", "Revelation", "Apocalipsa", "Откровение"),
]

NT_SYNODAL_IDS = [
    "mat", "mrk", "luk", "jhn", "act",
    "jas", "1pe", "2pe", "1jn", "2jn", "3jn", "jud",
    "rom", "1co", "2co", "gal", "eph", "php", "col",
    "1th", "2th", "1ti", "2ti", "tit", "phm", "heb", "rev",
]

CANONICAL_BY_ID = {
    cid: {"id": cid, "testament": test, "names": {"en": en, "ro": ro, "ru": ru}}
    for cid, test, en, ro, ru in CANONICAL_BOOKS
}


def export_books(out_path: Path) -> None:
    out_path.parent.mkdir(parents=True, exist_ok=True)
    ot_ids = [cid for cid, test, *_ in CANONICAL_BOOKS if test == "ot"]
    nt_western_ids = [cid for cid, test, *_ in CANONICAL_BOOKS if test == "nt"]
    payload = {
        "otIds": ot_ids,
        "ntWesternIds": nt_western_ids,
        "ntSynodalIds": NT_SYNODAL_IDS,
        "books": [CANONICAL_BY_ID[cid] for cid, *_ in CANONICAL_BOOKS],
    }
    out_path.write_text(json.dumps(payload, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    print(f"wrote {out_path} ({len(CANONICAL_BOOKS)} books)")


def resolve_canonical_book_id(raw_book_id: str | None, raw_book: str, lang: str) -> str:
    if raw_book_id and raw_book_id in BOOKS_BY_ID:
        usfm = BOOKS_BY_ID[raw_book_id].usfm.lower()
        if usfm in CANONICAL_BY_ID:
            return usfm
    if raw_book_id and raw_book_id.lower() in CANONICAL_BY_ID:
        return raw_book_id.lower()
    if raw_book_id and raw_book_id.upper() in BOOKS_BY_USFM:
        usfm = BOOKS_BY_USFM[raw_book_id.upper()].usfm.lower()
        if usfm in CANONICAL_BY_ID:
            return usfm
    norm = raw_book.strip().lower()
    for b in BOOKS:
        if b.name(lang).lower() == norm or b.en.lower() == norm:
            return b.usfm.lower()
    for cid, entry in CANONICAL_BY_ID.items():
        if any(name.lower() == norm for name in entry["names"].values()):
            return cid
    return raw_book_id or ""


def export_scripture_slip(db_path: Path, out_dir: Path) -> None:
    out_dir.mkdir(parents=True, exist_ok=True)
    conn = sqlite3.connect(str(db_path))
    conn.row_factory = sqlite3.Row
    try:
        for lang, translation in CANONICAL_TRANSLATIONS.items():
            rows = conn.execute(
                """
                SELECT id, lang, translation, book, chapter, verse, is_modified,
                       display_text, original_text, original_word, flawed_word,
                       book_id, flawed_start, flawed_end, similarity, difficulty
                FROM game_puzzles
                WHERE lang = ?
                ORDER BY id ASC
                """,
                (lang,),
            ).fetchall()

            puzzles = []
            skipped = 0
            for row in rows:
                is_modified = bool(row["is_modified"])
                display_text = row["display_text"]
                flawed_start = row["flawed_start"]
                flawed_end = row["flawed_end"]
                flawed_word = row["flawed_word"]
                original_word = row["original_word"]

                if is_modified:
                    if flawed_start is None or flawed_end is None or not flawed_word:
                        skipped += 1
                        continue
                    slice_text = display_text[flawed_start:flawed_end]
                    if slice_text != flawed_word:
                        skipped += 1
                        continue
                    words = split_words(display_text)
                    if not any(w.start == flawed_start and w.text == flawed_word for w in words):
                        skipped += 1
                        continue

                cid = resolve_canonical_book_id(row["book_id"], row["book"], lang)
                book_name = CANONICAL_BY_ID[cid]["names"][lang] if cid in CANONICAL_BY_ID else row["book"]

                item: dict[str, object] = {
                    "id": f"{lang}-{row['id']}",
                    "bookId": cid,
                    "book": book_name,
                    "chapter": int(row["chapter"]),
                    "verse": int(row["verse"]),
                    "isModified": is_modified,
                    "displayText": display_text,
                    "originalText": row["original_text"],
                    "difficulty": row["difficulty"] or "",
                }
                if is_modified:
                    item["originalWord"] = original_word
                    item["flawedWord"] = flawed_word
                    item["flawedStart"] = int(flawed_start)
                    item["flawedEnd"] = int(flawed_end)
                    if row["similarity"] is not None:
                        item["similarity"] = round(float(row["similarity"]), 4)
                puzzles.append(item)

            pack = {
                "lang": lang,
                "translation": translation,
                "version": 1,
                "puzzles": puzzles,
            }
            out_file = out_dir / f"{lang}.json.gz"
            raw_bytes = json.dumps(pack, ensure_ascii=False, separators=(",", ":")).encode("utf-8")
            with gzip.open(out_file, "wb", compresslevel=9) as fh:
                fh.write(raw_bytes)
            print(
                f"wrote {out_file}: {len(puzzles)} puzzles "
                f"(skipped={skipped}, gz={out_file.stat().st_size / 1024:.1f} KB)"
            )
    finally:
        conn.close()


def export_tokenizer_golden(db_path: Path, out_path: Path) -> None:
    out_path.parent.mkdir(parents=True, exist_ok=True)
    samples: list[dict[str, object]] = [
        {"lang": "en", "text": "In the beginning God created the heaven and the earth."},
        {"lang": "en", "text": "And Jesus said, 'Wait—isn’t it twenty-four hours?'"},
        {"lang": "ru", "text": "И сказал Бог: да будет свет. И стал свет."},
        {"lang": "ru", "text": "Кто-то, где-нибудь, из-за ёлки — вышел!"},
        {"lang": "ro", "text": "Și Dumnezeu l-a chemat să fie apostol; pămîntul, —căci El e sfânt."},
    ]

    if db_path.exists():
        conn = sqlite3.connect(str(db_path))
        conn.row_factory = sqlite3.Row
        try:
            for lang in ("en", "ru", "ro"):
                rows = conn.execute(
                    "SELECT display_text FROM game_puzzles WHERE lang = ? ORDER BY id ASC LIMIT 15",
                    (lang,),
                ).fetchall()
                for row in rows:
                    samples.append({"lang": lang, "text": row["display_text"]})
        finally:
            conn.close()

    cases = []
    for sample in samples:
        text = str(sample["text"])
        cases.append(
            {
                "lang": sample["lang"],
                "text": text,
                "words": [w.as_dict() for w in split_words(text)],
                "parts": render_parts(text),
            }
        )

    out_path.write_text(json.dumps({"cases": cases}, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    print(f"wrote {out_path} ({len(cases)} cases)")


def main() -> int:
    parser = argparse.ArgumentParser(description="Export precomputed Bible game packs for Go.")
    parser.add_argument(
        "--db",
        type=Path,
        default=FORGE_ROOT / "data" / "scripture_slip.db",
        help="Path to Scripture Slip SQLite DB",
    )
    parser.add_argument(
        "--books-out",
        type=Path,
        default=REPO_ROOT / "backend" / "biblepack" / "data" / "books.json",
    )
    parser.add_argument(
        "--slip-out-dir",
        type=Path,
        default=REPO_ROOT / "backend" / "scriptureslip" / "data",
    )
    parser.add_argument(
        "--golden-out",
        type=Path,
        default=REPO_ROOT / "backend" / "scriptureslip" / "testdata" / "tokenizer_golden.json",
    )
    args = parser.parse_args()

    export_books(args.books_out)
    export_scripture_slip(args.db, args.slip_out_dir)
    export_tokenizer_golden(args.db, args.golden_out)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
