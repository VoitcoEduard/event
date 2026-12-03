"""The background worker that fills the puzzle cache.

The worker runs ahead of the player: it picks random verses, flips a coin to
decide whether the puzzle should be flawed or authentic, and stores the result
in ``game_puzzles``.  Because everything is pre-generated the web UI never has
to wait for a model inference.
"""

from __future__ import annotations

import logging
import os
import queue
import random
import subprocess
import sys
import threading
import time
from dataclasses import dataclass, field

from ..config import LANGUAGES, PIPELINE, PROJECT_ROOT
from ..db import (
    insert_puzzle,
    mark_verses_generated,
    puzzle_counts,
    random_verse,
    verse_count,
)
from .models import (
    clear_model_caches,
    unload_embedder,
    unload_masked_predictor,
    unload_spacy,
)
from .swap import Puzzle, PuzzleGenerator

log = logging.getLogger(__name__)


@dataclass
class WorkerStats:
    generated: int = 0
    flawed: int = 0
    clean: int = 0
    skipped: int = 0
    elapsed: float = 0.0
    per_language: dict[str, int] = field(default_factory=dict)

    def as_dict(self) -> dict[str, object]:
        return {
            "generated": self.generated,
            "flawed": self.flawed,
            "clean": self.clean,
            "skipped": self.skipped,
            "elapsed_seconds": round(self.elapsed, 2),
            "per_language": dict(self.per_language),
        }


class PuzzleWorker:
    """Generates puzzles for one language."""

    def __init__(self, lang: str, seed: int | None = None) -> None:
        self.lang = lang
        self.language = LANGUAGES[lang]
        self.generator = PuzzleGenerator(lang, self.language)
        self.random = random.Random(seed if seed is not None else PIPELINE.seed)

    # -- helpers -----------------------------------------------------------
    def _pick_verse(self):
        return random_verse(
            self.lang,
            self.language.translation,
            min_words=self.language.min_words,
            max_words=self.language.max_words,
        )

    def _difficulty(self) -> str:
        return self.random.choice(list(SIMILARITY_ORDER))

    # -- public API --------------------------------------------------------
    def generate(self, count: int, difficulty: str | None = None) -> list[Puzzle]:
        """Generate up to ``count`` puzzles and store them in the database.

        The cache keeps the configured flawed/clean mix: when a verse does not
        yield a usable swap the worker simply moves on to another verse instead
        of falling back to an authentic control.
        """
        if count <= 0:
            return []

        wanted_flawed = int(round(count * PIPELINE.flawed_ratio))
        wanted_clean = count - wanted_flawed

        flawed = self._generate_flawed(wanted_flawed, difficulty)
        clean = self._generate_clean(wanted_clean)

        puzzles = flawed + clean
        self.random.shuffle(puzzles)
        for puzzle in puzzles:
            insert_puzzle(puzzle.as_row())
        return puzzles

    _CHUNK_SIZE = 64

    def _generate_flawed(self, count: int, difficulty: str | None) -> list[Puzzle]:
        if count <= 0:
            return []
        produced: list[Puzzle] = []
        attempts = 0
        budget = max(count * PIPELINE.verse_retries, 1)

        while len(produced) < count and attempts < budget:
            remaining_needed = count - len(produced)
            remaining_budget = budget - attempts
            chunk_limit = min(self._CHUNK_SIZE, remaining_budget, max(remaining_needed * 2, remaining_needed))

            verses = []
            seen_ids: set[int] = set()
            for _ in range(chunk_limit):
                attempts += 1
                verse = self._pick_verse()
                if verse is None:
                    break
                vid = verse["id"]
                if vid in seen_ids:
                    continue
                seen_ids.add(vid)
                verses.append(verse)
            if not verses:
                break

            difficulties = [difficulty or self._difficulty() for _ in verses]
            verse_id_map = {
                (v["book_id"], v["chapter"], v["verse"]): v["id"] for v in verses
            }

            # Pass 1: spaCy + MaskedPredictor only; unload MaskedPredictor before Pass 2
            # so XLM-R and MiniLM are never simultaneously resident in RAM.
            self.generator.embedder = None
            proposals = self.generator.propose_batch(verses, difficulties)
            self.generator.predictor = None
            unload_masked_predictor()

            if not proposals:
                continue

            # Pass 2: SentenceEmbedder + agreement scoring
            chunk_puzzles = self.generator.score_and_select_batch(proposals)
            self.generator.embedder = None
            unload_embedder()

            kept = chunk_puzzles[:remaining_needed]
            if kept:
                produced.extend(kept)
                kept_ids = [
                    verse_id_map[(p.book_id, p.chapter, p.verse)]
                    for p in kept
                    if (p.book_id, p.chapter, p.verse) in verse_id_map
                ]
                if kept_ids:
                    mark_verses_generated(kept_ids)

        return produced

    def _generate_clean(self, count: int) -> list[Puzzle]:
        produced: list[Puzzle] = []
        for _ in range(count):
            verse = self._pick_verse()
            if verse is None:
                break
            produced.append(self.generator.clean_puzzle(verse))
            mark_verses_generated([verse["id"]])
        return produced

    def generate_one(
        self, is_flawed: bool = True, difficulty: str | None = None
    ) -> Puzzle | None:
        """Generate a single puzzle and persist it to the database immediately.

        Used for on-demand generation and background replenishment.
        """
        puzzle: Puzzle | None = None
        if is_flawed:
            attempts = 0
            while attempts < PIPELINE.verse_retries:
                attempts += 1
                verse = self._pick_verse()
                if verse is None:
                    break
                puzzle = self.generator.flawed_puzzle(
                    verse, difficulty or self._difficulty()
                )
                if puzzle is not None:
                    mark_verses_generated([verse["id"]])
                    break

        if puzzle is None:
            verse = self._pick_verse()
            if verse is not None:
                puzzle = self.generator.clean_puzzle(verse)
                mark_verses_generated([verse["id"]])

        if puzzle is not None:
            insert_puzzle(puzzle.as_row())
        return puzzle


class BackgroundReplenisher:
    """Maintains a lightweight buffer of pre-generated puzzles in the background.

    Runs in a low-priority background daemon thread so that hardware like a
    4-core Celeron with 4GB RAM is never overwhelmed and never pauses during gameplay.
    """

    def __init__(self, target_buffer: int = 25, min_threshold: int = 10) -> None:
        import queue

        self.target_buffer = target_buffer
        self.min_threshold = min_threshold
        self._queue: queue.Queue[str] = queue.Queue()
        self._thread: threading.Thread | None = None
        self._lock = threading.Lock()
        self._running = False
        self._workers: dict[str, PuzzleWorker] = {}

    def _get_worker(self, lang: str) -> PuzzleWorker:
        if lang not in self._workers:
            if os.environ.get("SCRIPTURE_SLIP_LOW_MEM", "1") != "0":
                self._workers.clear()
            self._workers[lang] = PuzzleWorker(lang)
        return self._workers[lang]

    def start(self) -> None:
        with self._lock:
            if self._running:
                return
            self._running = True
            import threading

            self._thread = threading.Thread(
                target=self._run_loop, daemon=True, name="ss-replenisher"
            )
            self._thread.start()
            log.info("Background puzzle replenishment service started")

    def stop(self) -> None:
        self._running = False

    def trigger(self, lang: str) -> None:
        """Request the replenisher to check and top-up the buffer for ``lang``."""
        if self._running and lang in LANGUAGES:
            self._queue.put(lang)

    def _run_loop(self) -> None:
        # Give the web server time to boot and serve first requests
        time.sleep(1.0)
        idle_cycles = 0
        while self._running:
            try:
                lang = self._queue.get(timeout=2.0)
                idle_cycles = 0
            except queue.Empty:
                idle_cycles += 1
                # After ~30s idle with an empty queue, release cached ML models.
                if idle_cycles == 15:
                    self._workers.clear()
                    clear_model_caches()
                continue

            self._replenish_lang(lang, max_generate=2)

    def _replenish_lang(self, lang: str, max_generate: int = 1) -> None:
        if lang not in LANGUAGES:
            return
        if verse_count(lang) == 0:
            return

        counts = puzzle_counts(lang)
        if counts["total"] >= self.min_threshold:
            return
        needed = self.target_buffer - counts["total"]
        if needed <= 0:
            return

        worker = self._get_worker(lang)
        to_gen = min(needed, max_generate)
        for _ in range(to_gen):
            if not self._running:
                break
            is_flawed = (counts["flawed"] < counts["clean"]) or (
                random.random() < PIPELINE.flawed_ratio
            )
            try:
                worker.generate_one(is_flawed=is_flawed)
            except Exception:
                log.exception("Background puzzle generation error for %s", lang)
                break
            time.sleep(0.3)


replenisher = BackgroundReplenisher()


#: Difficulty tiers, ordered from easiest to hardest.
SIMILARITY_ORDER = ("easy", "medium", "hard")


def fill_cache(
    langs: tuple[str, ...] | None = None,
    target_per_language: int | None = None,
    *,
    seed: int | None = None,
    difficulty: str | None = None,
    progress: bool = True,
) -> WorkerStats:
    """Top the puzzle cache up for every requested language."""
    target = target_per_language or PIPELINE.target_cache_per_lang
    langs = tuple(langs) if langs else tuple(LANGUAGES)
    stats = WorkerStats()
    started = time.time()

    for lang in langs:
        worker = PuzzleWorker(lang, seed=seed)
        have = puzzle_counts(lang)["total"]
        missing = max(0, target - have)
        if progress:
            log.info("%s: cache has %d, generating %d more", lang, have, missing)
        if missing == 0:
            stats.per_language[lang] = 0
            continue
        produced = worker.generate(missing, difficulty=difficulty)
        stats.generated += len(produced)
        stats.per_language[lang] = len(produced)
        for puzzle in produced:
            if puzzle.is_modified:
                stats.flawed += 1
            else:
                stats.clean += 1
        unload_spacy()

    stats.elapsed = time.time() - started
    return stats


def run_worker_subprocess(
    langs: tuple[str, ...] | list[str] | None = None,
    count: int | None = None,
    *,
    difficulty: str | None = None,
    seed: int | None = None,
    timeout: float | None = None,
) -> subprocess.CompletedProcess[str]:
    """Run ``scripts/run_worker.py`` in an isolated child process.

    Running pre-generation in a subprocess guarantees 100% of PyTorch and spaCy
    RSS is returned to the OS when the batch finishes.
    """
    cmd = [sys.executable, str(PROJECT_ROOT / "scripts" / "run_worker.py")]
    if count is not None:
        cmd.extend(["--count", str(count)])
    if langs:
        cmd.extend(["--langs", *langs])
    if difficulty is not None:
        cmd.extend(["--difficulty", difficulty])
    if seed is not None:
        cmd.extend(["--seed", str(seed)])
    return subprocess.run(
        cmd,
        check=True,
        capture_output=True,
        text=True,
        timeout=timeout,
    )


def corpus_status() -> dict[str, dict[str, int]]:
    """Verse and puzzle counts per language."""
    status: dict[str, dict[str, int]] = {}
    for lang in LANGUAGES:
        counts = puzzle_counts(lang)
        counts["verses"] = verse_count(lang)
        status[lang] = counts
    return status
