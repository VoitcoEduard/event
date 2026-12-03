"""Canonical metadata for the 66 books of the Protestant canon.

The corpus files use short ASCII ids (``gn``, ``1sm``, ``re`` ...).  The game
displays book names in the player's language, so every book carries an English,
Russian and Romanian name plus the number of chapters in each translation.
"""

from __future__ import annotations

from dataclasses import dataclass


@dataclass(frozen=True)
class Book:
    id: str
    number: int
    en: str
    ru: str
    ro: str
    #: Number of chapters in the canonical (King James) division.
    chapters: int
    #: USFM three letter code, used by USFX/USX formatted sources.
    usfm: str = ""

    def name(self, lang: str) -> str:
        return getattr(self, lang if lang in ("en", "ru", "ro") else "en")


#: (id, number, en, ru, ro, chapters, usfm)
_RAW: tuple[tuple[str, int, str, str, str, int, str], ...] = (
    ("gn", 1, "Genesis", "Бытие", "Geneza", 50, "GEN"),
    ("ex", 2, "Exodus", "Исход", "Exodul", 40, "EXO"),
    ("lv", 3, "Leviticus", "Левит", "Levitul", 27, "LEV"),
    ("nm", 4, "Numbers", "Числа", "Numerele", 36, "NUM"),
    ("dt", 5, "Deuteronomy", "Второзаконие", "Deuteronomul", 34, "DEU"),
    ("js", 6, "Joshua", "Иисус Навин", "Iosua", 24, "JOS"),
    ("jud", 7, "Judges", "Судьи", "Judecătorii", 21, "JDG"),
    ("rt", 8, "Ruth", "Руфь", "Rut", 4, "RUT"),
    ("1sm", 9, "1 Samuel", "1 Царств", "1 Samuel", 31, "1SA"),
    ("2sm", 10, "2 Samuel", "2 Царств", "2 Samuel", 24, "2SA"),
    ("1kgs", 11, "1 Kings", "3 Царств", "1 Împărați", 22, "1KI"),
    ("2kgs", 12, "2 Kings", "4 Царств", "2 Împărați", 25, "2KI"),
    ("1ch", 13, "1 Chronicles", "1 Пар", "1 Cronici", 29, "1CH"),
    ("2ch", 14, "2 Chronicles", "2 Пар", "2 Cronici", 36, "2CH"),
    ("ezr", 15, "Ezra", "Ездра", "Ezra", 10, "EZR"),
    ("ne", 16, "Nehemiah", "Неемия", "Nehemiah", 13, "NEH"),
    ("et", 17, "Esther", "Есфирь", "Estera", 10, "EST"),
    ("job", 18, "Job", "Иов", "Iov", 42, "JOB"),
    ("ps", 19, "Psalms", "Псалтирь", "Psalmi", 151, "PSA"),
    ("prv", 20, "Proverbs", "Притчи", "Proverbe", 31, "PRO"),
    ("ec", 21, "Ecclesiastes", "Екклесиаст", "Eclesiast", 12, "ECC"),
    ("so", 22, "Song of Solomon", "Песнь песней", "Cântarea lui Solomon", 8, "SNG"),
    ("is", 23, "Isaiah", "Исаия", "Isaia", 66, "ISA"),
    ("jr", 24, "Jeremiah", "Иеремия", "Ieremia", 52, "JER"),
    ("lm", 25, "Lamentations", "Плач Иеремии", "Plângerile lui Ieremia", 5, "LAM"),
    ("ez", 26, "Ezekiel", "Иезекииль", "Ezechiel", 48, "EZK"),
    ("dn", 27, "Daniel", "Даниил", "Daniel", 12, "DAN"),
    ("ho", 28, "Hosea", "Осия", "Osea", 14, "HOS"),
    ("jl", 29, "Joel", "Иоиль", "Ioil", 3, "JOL"),
    ("am", 30, "Amos", "Амос", "Amos", 9, "AMO"),
    ("ob", 31, "Obadiah", "Авдий", "Avdie", 1, "OBA"),
    ("jn", 32, "Jonah", "Иона", "Iona", 4, "JON"),
    ("mi", 33, "Micah", "Михей", "Mica", 7, "MIC"),
    ("na", 34, "Nahum", "Наум", "Naum", 3, "NAM"),
    ("hk", 35, "Habakkuk", "Аввакум", "Avacum", 3, "HAB"),
    ("zp", 36, "Zephaniah", "Софония", "Sofonia", 3, "ZEP"),
    ("hg", 37, "Haggai", "Аггей", "Hagai", 2, "HAG"),
    ("zc", 38, "Zechariah", "Захария", "Zaharia", 14, "ZEC"),
    ("ml", 39, "Malachi", "Малахия", "Malachie", 4, "MAL"),
    ("mt", 40, "Matthew", "Матфей", "Matei", 28, "MAT"),
    ("mk", 41, "Mark", "Марк", "Marcu", 16, "MRK"),
    ("lk", 42, "Luke", "Лука", "Luca", 24, "LUK"),
    ("jo", 43, "John", "Иоанн", "Ioan", 21, "JHN"),
    ("act", 44, "Acts", "Деяния", "Faptele Apostolilor", 28, "ACT"),
    ("rm", 45, "Romans", "Римлянам", "Romani", 16, "ROM"),
    ("1co", 46, "1 Corinthians", "1 Коринфянам", "1 Corinteni", 16, "1CO"),
    ("2co", 47, "2 Corinthians", "2 Коринфянам", "2 Corinteni", 13, "2CO"),
    ("gl", 48, "Galatians", "Галатам", "Galateni", 6, "GAL"),
    ("eph", 49, "Ephesians", "Ефесеянам", "Efeseni", 6, "EPH"),
    ("ph", 50, "Philippians", "Филиппийцам", "Filipeni", 4, "PHP"),
    ("cl", 51, "Colossians", "Колоссаям", "Coloseni", 4, "COL"),
    ("1ts", 52, "1 Thessalonians", "1 Фессалоникийцам", "1 Tesaloniceni", 5, "1TH"),
    ("2ts", 53, "2 Thessalonians", "2 Фессалоникийцам", "2 Tesaloniceni", 3, "2TH"),
    ("1tm", 54, "1 Timothy", "1 Тимофею", "1 Timotei", 6, "1TI"),
    ("2tm", 55, "2 Timothy", "2 Тимофею", "2 Timotei", 4, "2TI"),
    ("tt", 56, "Titus", "Титу", "Titus", 3, "TIT"),
    ("phm", 57, "Philemon", "Филимону", "Filimon", 1, "PHM"),
    ("hb", 58, "Hebrews", "Евреям", "Evrei", 13, "HEB"),
    ("jm", 59, "James", "Иакова", "Iacov", 5, "JAS"),
    ("1pe", 60, "1 Peter", "1 Петра", "1 Petru", 5, "1PE"),
    ("2pe", 61, "2 Peter", "2 Петра", "2 Petru", 3, "2PE"),
    ("1jo", 62, "1 John", "1 Иоанна", "1 Ioan", 5, "1JN"),
    ("2jo", 63, "2 John", "2 Иоанна", "2 Ioan", 1, "2JN"),
    ("3jo", 64, "3 John", "3 Иоанна", "3 Ioan", 1, "3JN"),
    ("jd", 65, "Jude", "Иуды", "Iuda", 1, "JUD"),
    ("re", 66, "Revelation", "Откровение", "Apocalipsa", 22, "REV"),
)

BOOKS: tuple[Book, ...] = tuple(
    Book(id=i, number=n, en=en, ru=ru, ro=ro, chapters=ch, usfm=usfm)
    for i, n, en, ru, ro, ch, usfm in _RAW
)

BOOKS_BY_ID: dict[str, Book] = {b.id: b for b in BOOKS}
BOOKS_BY_NUMBER: dict[int, Book] = {b.number: b for b in BOOKS}
BOOKS_BY_USFM: dict[str, Book] = {b.usfm: b for b in BOOKS if b.usfm}



def book_for(lang: str, book_id: str) -> Book | None:
    """Look up a book by its corpus id."""
    return BOOKS_BY_ID.get(book_id)


def display_name(lang: str, book_id: str) -> str:
    """Human readable book name in ``lang``, falling back to the raw id."""
    book = BOOKS_BY_ID.get(book_id)
    return book.name(lang) if book else book_id


def reference(lang: str, book_id: str, chapter: int, verse: int) -> str:
    """Format a scripture reference such as ``John 3:16``."""
    return f"{display_name(lang, book_id)} {chapter}:{verse}"
