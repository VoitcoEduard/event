"""The local puzzle-generation pipeline."""

from __future__ import annotations

from .models import (
    MaskedPredictor,
    SentenceEmbedder,
    get_embedder,
    get_masked_predictor,
    load_spacy,
)
from .swap import Puzzle, PuzzleGenerator, agrees, select_targets
from .worker import PuzzleWorker, WorkerStats, corpus_status, fill_cache

__all__ = [
    "MaskedPredictor",
    "Puzzle",
    "PuzzleGenerator",
    "PuzzleWorker",
    "SentenceEmbedder",
    "WorkerStats",
    "agrees",
    "corpus_status",
    "fill_cache",
    "get_embedder",
    "get_masked_predictor",
    "load_spacy",
    "select_targets",
]
