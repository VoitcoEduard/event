"""Central configuration for Scripture Slip.

Everything is local-first: the SQLite cache, the Hugging Face model cache and the
optional corpus downloads all live under ``DATA_DIR`` inside the project.
"""

from __future__ import annotations

import os
from dataclasses import dataclass, field
from pathlib import Path

# ---------------------------------------------------------------------------
# Paths
# ---------------------------------------------------------------------------

PROJECT_ROOT = Path(__file__).resolve().parent.parent
DATA_DIR = Path(os.environ.get("SCRIPTURE_SLIP_DATA", PROJECT_ROOT / "data"))
RAW_DIR = DATA_DIR / "raw"
MODEL_DIR = DATA_DIR / "models"
COMPACT_MODEL_DIR = MODEL_DIR / "compact"
DB_PATH = Path(os.environ.get("SCRIPTURE_SLIP_DB", DATA_DIR / "scripture_slip.db"))
WEB_DIR = Path(__file__).resolve().parent / "web"


# ---------------------------------------------------------------------------
# Languages / translations
# ---------------------------------------------------------------------------

@dataclass(frozen=True)
class Language:
    """A supported language plus the single public-domain translation we ship."""

    code: str
    translation: str
    display_name: str
    spacy_model: str
    #: Rough number of words per typical verse; used to skip verses that are
    #: too short/long to be good puzzles.
    min_words: int = 6
    max_words: int = 45

LANGUAGES: dict[str, Language] = {
    "en": Language(
        code="en",
        translation="KJV",
        display_name="English",
        spacy_model="en_core_web_sm",
    ),
    "ru": Language(
        code="ru",
        translation="Synodal",
        display_name="Русский",
        spacy_model="ru_core_news_sm",
    ),
    "ro": Language(
        code="ro",
        translation="Cornilescu",
        display_name="Română",
        spacy_model="ro_core_news_sm",
    ),
}

DEFAULT_LANGUAGE = "ru"


# ---------------------------------------------------------------------------
# Machine-learning models
# ---------------------------------------------------------------------------

MASK_LM_MODEL = "xlm-roberta-base"
SIMILARITY_MODEL = "sentence-transformers/paraphrase-multilingual-MiniLM-L12-v2"

#: How many top predictions the masked LM should return per masked token.
TOP_K_PREDICTIONS = 8

#: We only ever consider replacement ranks in this (inclusive) range. Rank 1 is
#: usually "too obvious" (it is often the original word itself), while very low
#: ranks are usually nonsense in context. 2-3 is the classic "sweet spot".
REPLACEMENT_RANK_MIN = 2
REPLACEMENT_RANK_MAX = 3

#: If no candidate inside the preferred rank window survives the filters, the
#: generator keeps looking a little further down the list.  The masked model
#: often ranks the *original* word first, which would otherwise empty the
#: preferred window completely.
REPLACEMENT_FALLBACK_MAX = 6


@dataclass(frozen=True)
class SimilarityBand:
    """Cosine-similarity window a substitute must fall into.

    Too close to the original word and the swap is invisible / unfair; too far
    and the result is gibberish that no player would consider a "subtle" flaw.
    """

    low: float
    high: float


#: Bands per difficulty tier. ``Easy`` keeps swaps close to the original word,
#: ``Hard`` allows a wider semantic jump.
SIMILARITY_BANDS: dict[str, SimilarityBand] = {
    "easy": SimilarityBand(low=0.45, high=0.85),
    "medium": SimilarityBand(low=0.30, high=0.72),
    "hard": SimilarityBand(low=0.15, high=0.60),
}
DEFAULT_DIFFICULTY = "medium"
DIFFICULTIES = tuple(SIMILARITY_BANDS)


# ---------------------------------------------------------------------------
# Gameplay tuning
# ---------------------------------------------------------------------------

@dataclass(frozen=True)
class GameRules:
    lives: int = 3
    base_points_authentic: int = 100
    base_points_flaw: int = 150
    #: Multiplier applied per streak step (1.0, 1.2, 1.4, ... capped).
    streak_step: float = 0.2
    max_streak_multiplier: float = 3.0
    #: A clean verse is worth less than spotting a flaw, but the multiplier is
    #: what really drives the score.
    rounds_per_language_hint: int = 5


GAME_RULES = GameRules()


# ---------------------------------------------------------------------------
# Pipeline tuning
# ---------------------------------------------------------------------------

@dataclass(frozen=True)
class PipelineConfig:
    #: Target number of cached puzzles per language.
    target_cache_per_lang: int = 1000
    #: Fraction of cached puzzles that must be flawed (the rest are controls).
    flawed_ratio: float = 0.5
    #: Words shorter than this are never swapped (function words, clitics).
    min_word_length: int = 3
    #: Maximum share of the verse a single word may occupy.
    max_word_ratio: float = 0.35
    #: Upper bound on how many words may be tried per verse before giving up.
    max_attempts_per_verse: int = 12
    #: How many different verses are tried when a flawed puzzle is requested but
    #: the current verse does not yield a usable swap.
    verse_retries: int = 6
    batch_size: int = 8
    seed: int = 20240517


PIPELINE = PipelineConfig()


@dataclass(frozen=True)
class Settings:
    db_path: Path = DB_PATH
    data_dir: Path = DATA_DIR
    model_dir: Path = MODEL_DIR
    languages: dict[str, Language] = field(default_factory=lambda: dict(LANGUAGES))


def get_settings() -> Settings:
    return Settings()


def ensure_dirs() -> None:
    """Create the on-disk directories the app expects to exist."""
    for path in (DATA_DIR, RAW_DIR, MODEL_DIR):
        path.mkdir(parents=True, exist_ok=True)


def hf_env() -> dict[str, str]:
    """Environment overrides that pin the Hugging Face cache inside the project."""
    ensure_dirs()
    return {
        "HF_HOME": str(MODEL_DIR),
        "HUGGINGFACE_HUB_CACHE": str(MODEL_DIR / "hub"),
        "TRANSFORMERS_CACHE": str(MODEL_DIR / "transformers"),
        "TORCH_HOME": str(MODEL_DIR / "torch"),
    }


def apply_hf_env() -> None:
    for key, value in hf_env().items():
        os.environ.setdefault(key, value)


def model_mode() -> str:
    """Return the configured ML model mode ('auto', 'compact', or 'full')."""
    return os.environ.get("SCRIPTURE_SLIP_MODEL_MODE", "auto").strip().lower() or "auto"
