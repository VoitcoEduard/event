"""Tests for the puzzle generation pipeline.

The heavy models (XLM-RoBERTa, MiniLM) are not loaded here — the tests cover
the deterministic parts: target selection, agreement checking and the puzzle
payload.
"""

from __future__ import annotations

import pytest

from app.config import LANGUAGES
from app.pipeline.models import load_spacy
from app.pipeline.swap import Puzzle, PuzzleGenerator, agrees, morph_features, select_targets


@pytest.fixture(scope="module")
def english():
    return load_spacy("en")


class TestSelectTargets:
    def test_finds_content_words(self, english):
        text = "In the beginning God created the heaven and the earth."
        doc = english(text)
        targets = select_targets(doc, text, LANGUAGES["en"])
        words = [target.text for target in targets]
        assert "beginning" in words
        assert "created" in words
        assert "earth" in words

    def test_skips_stop_words(self, english):
        text = "In the beginning God created the heaven and the earth."
        doc = english(text)
        words = [target.text for target in select_targets(doc, text, LANGUAGES["en"])]
        assert "the" not in words
        assert "and" not in words

    def test_offsets_point_at_the_word(self, english):
        text = "In the beginning God created the heaven and the earth."
        doc = english(text)
        for target in select_targets(doc, text, LANGUAGES["en"]):
            assert text[target.start : target.end] == target.text

    def test_skips_editorial_brackets(self, english):
        text = "And the earth was without form, and void; {was} darkness."
        doc = english(text)
        words = [target.text for target in select_targets(doc, text, LANGUAGES["en"])]
        assert "was" not in words
        assert "darkness" in words

    def test_handles_russian(self):
        nlp = load_spacy("ru")
        text = "В начале сотворил Бог небо и землю."
        doc = nlp(text)
        targets = select_targets(doc, text, LANGUAGES["ru"])
        words = [target.text for target in targets]
        assert "сотворил" in words
        assert "небо" in words

    def test_handles_romanian(self):
        nlp = load_spacy("ro")
        text = "La început, Dumnezeu a făcut cerurile și pământul."
        doc = nlp(text)
        targets = select_targets(doc, text, LANGUAGES["ro"])
        words = [target.text for target in targets]
        assert "făcut" in words
        assert "pământul" in words


class TestMorphFeatures:
    def test_reads_features(self):
        nlp = load_spacy("ru")
        doc = nlp("И сказал Бог: да будет свет.")
        verb = doc[1]
        features = morph_features(verb)
        assert features["Gender"] == ["Masc"]
        assert features["Number"] == ["Sing"]
        assert features["Tense"] == ["Past"]


class TestAgreement:
    def test_accepts_a_matching_substitute(self, english):
        nlp = load_spacy("en")
        text = "In the beginning God created the heaven and the earth."
        doc = nlp(text)
        target = [t for t in select_targets(doc, text, LANGUAGES["en"]) if t.text == "earth"][0]
        assert agrees("en", text, target, "darkness", nlp) is True

    def test_rejects_a_different_number(self, english):
        nlp = load_spacy("en")
        text = "In the beginning God created the heaven and the earth."
        doc = nlp(text)
        target = [t for t in select_targets(doc, text, LANGUAGES["en"]) if t.text == "earth"][0]
        # "earths" is plural, "earth" is singular
        assert agrees("en", text, target, "earths", nlp) is False

    def test_rejects_a_different_part_of_speech(self, english):
        nlp = load_spacy("en")
        text = "In the beginning God created the heaven and the earth."
        doc = nlp(text)
        target = [t for t in select_targets(doc, text, LANGUAGES["en"]) if t.text == "earth"][0]
        assert agrees("en", text, target, "quickly", nlp) is False

    def test_russian_case_must_agree(self):
        nlp = load_spacy("ru")
        text = "И создал Бог твердь, и отделил воду от воды."
        doc = nlp(text)
        targets = select_targets(doc, text, LANGUAGES["ru"])
        target = next(t for t in targets if t.text == "твердь")
        # the substitute has to agree in gender and number as well
        assert agrees("ru", text, target, "вода", nlp) is False
        assert agrees("ru", text, target, "свет", nlp) is True


class TestPuzzlePayload:
    def test_row_has_every_column(self):
        puzzle = Puzzle(
            lang="en",
            translation="KJV",
            book="Genesis",
            chapter=1,
            verse=1,
            is_modified=True,
            display_text="a b",
            original_text="a c",
            original_word="c",
            flawed_word="b",
        )
        row = puzzle.as_row()
        for key in (
            "lang", "translation", "book", "chapter", "verse", "is_modified",
            "display_text", "original_text", "original_word", "flawed_word",
        ):
            assert key in row


class TestGenerator:
    def test_clean_puzzle_keeps_the_verse(self):
        generator = PuzzleGenerator("en", LANGUAGES["en"])
        verse = {
            "book": "Genesis",
            "chapter": 1,
            "verse": 1,
            "text": "In the beginning God created the heaven and the earth.",
            "book_id": "gn",
        }
        puzzle = generator.clean_puzzle(verse)
        assert puzzle.is_modified is False
        assert puzzle.display_text == verse["text"]
        assert puzzle.original_word is None
        assert puzzle.flawed_word is None

    def test_generate_one_clean(self, monkeypatch):
        from app.pipeline.worker import PuzzleWorker

        worker = PuzzleWorker("en")
        monkeypatch.setattr(
            worker,
            "_pick_verse",
            lambda: {
                "id": 9999,
                "book": "Genesis",
                "chapter": 1,
                "verse": 1,
                "text": "In the beginning God created the heaven and the earth.",
                "book_id": "gn",
            },
        )
        puzzle = worker.generate_one(is_flawed=False)
        assert puzzle is not None
        assert puzzle.is_modified is False
        assert puzzle.display_text == "In the beginning God created the heaven and the earth."

    def test_replenisher_triggers_safely(self):
        from app.pipeline.worker import BackgroundReplenisher

        rep = BackgroundReplenisher(target_buffer=5)
        rep.trigger("en")
        rep.trigger("ru")
        rep.stop()


class _FakePredictor:
    mask_token = "<mask>"

    def __init__(self, predictions):
        self._predictions = predictions
        self.calls = 0

    def predict(self, text: str, top_k: int = 8):
        self.calls += 1
        return list(self._predictions)


class _FakeEmbedder:
    def __init__(self, similarities: dict[str, float]):
        self._similarities = similarities
        self.encode_calls: list[list[str]] = []

    def encode(self, texts: list[str], batch_size: int = 64):
        import numpy as np

        self.encode_calls.append(list(texts))
        # First vector is [1, 0]; each candidate gets [sim, sqrt(1 - sim^2)]
        rows = [[1.0, 0.0]]
        for word in texts[1:]:
            sim = self._similarities.get(word.lower(), 0.5)
            rows.append([sim, float(np.sqrt(max(0.0, 1.0 - sim * sim)))])
        return np.array(rows, dtype=np.float32)


class TestPipelineOptimizations:
    def test_self_swap_after_inflection_is_rejected(self):
        # Target is "горы" (genitive sing or nom plur); rank 2 proposes "гора",
        # which inflects back to "горы" — must be rejected!
        gen = PuzzleGenerator("ru", LANGUAGES["ru"])
        gen.predictor = _FakePredictor([
            ("горы", 0.5),   # rank 1 (skipped)
            ("гора", 0.2),   # rank 2 -> inflects to "горы" -> self-swap!
            ("реки", 0.1),   # rank 3 -> valid swap
        ])
        gen.embedder = _FakeEmbedder({"реки": 0.55})
        verse = {
            "id": 1,
            "book": "Бытие",
            "chapter": 1,
            "verse": 1,
            "text": "И покрылись высокие горы водою.",
            "book_id": "gn",
        }
        puzzle = gen.flawed_puzzle(verse, difficulty="medium")
        assert puzzle is not None
        assert puzzle.original_word.lower() != puzzle.flawed_word.lower()

    def test_prefilter_before_encode_and_single_batch_preferred_fallback(self):
        gen = PuzzleGenerator("en", LANGUAGES["en"])
        # Rank 1: original ("earth")
        # Rank 2 (preferred): "the" (stopword, filtered BEFORE encode)
        # Rank 3 (preferred): "world" (valid)
        # Rank 4 (fallback): "a" (too short, filtered BEFORE encode)
        # Rank 5 (fallback): "land" (valid)
        gen.predictor = _FakePredictor([
            ("earth", 0.6),
            ("the", 0.15),
            ("world", 0.10),
            ("a", 0.05),
            ("land", 0.04),
        ])
        embedder = _FakeEmbedder({"world": 0.55, "land": 0.50})
        gen.embedder = embedder

        doc = gen.nlp("In the beginning God created the heaven and the earth.")
        target = next(t for t in select_targets(doc, doc.text, LANGUAGES["en"]) if t.text == "earth")
        from app.config import SIMILARITY_BANDS

        verse = {
            "id": 1,
            "book": "Genesis",
            "chapter": 1,
            "verse": 1,
            "text": doc.text,
            "book_id": "gn",
        }
        puzzle = gen._attempt(verse, doc.text, target, SIMILARITY_BANDS["medium"], "medium")
        assert puzzle is not None
        # Preferred "world" wins over fallback "land"
        assert puzzle.flawed_word == "world"
        # encode() called ONCE with only [target, "world", "land"] (no "the", no "a")
        assert len(embedder.encode_calls) == 1
        assert embedder.encode_calls[0] == ["earth", "world", "land"]

    def test_agrees_skips_spacy_when_morphology_rejects(self):
        from app.pipeline.morphology import get_russian_morphology

        morph = get_russian_morphology()
        if morph is None:
            pytest.skip("pymorphy3 not available")
        nlp = load_spacy("ru")
        text = "И создал Бог твердь, и отделил воду от воды."
        doc = nlp(text)
        target = next(t for t in select_targets(doc, text, LANGUAGES["ru"]) if t.text == "твердь")

        called = False

        def fail_if_called(_text):
            nonlocal called
            called = True
            return doc

        # "светом" disagrees with "твердь" in case and gender -> morphology rejects before nlp()
        assert agrees("ru", text, target, "светом", fail_if_called, morph) is False
        assert called is False

    def test_two_pass_batch_generation(self, monkeypatch):
        gen = PuzzleGenerator("en", LANGUAGES["en"])
        gen.predictor = _FakePredictor([
            ("earth", 0.6),
            ("world", 0.2),
            ("land", 0.1),
        ])
        # Ensure Pass 1 never touches get_embedder
        import app.pipeline.models as models_mod

        monkeypatch.setattr(
            models_mod,
            "get_embedder",
            lambda *a, **kw: (_ for _ in ()).throw(AssertionError("Pass 1 must not load embedder")),
        )
        verses = [
            {
                "id": 1,
                "book": "Genesis",
                "chapter": 1,
                "verse": 1,
                "text": "In the beginning God created the heaven and the earth.",
                "book_id": "gn",
            }
        ]
        proposals = gen.propose_batch(verses, ["medium"])
        assert len(proposals) == 1
        assert proposals[0].targets

        gen.predictor = None
        gen.embedder = _FakeEmbedder({"world": 0.55, "land": 0.50})
        puzzles = gen.score_and_select_batch(proposals)
        assert len(puzzles) == 1
        assert puzzles[0].is_modified is True

    def test_embedder_lru_cache_and_unload_helpers(self):
        import threading
        from collections import OrderedDict
        import numpy as np
        from app.pipeline.models import (
            SentenceEmbedder,
            clear_model_caches,
            unload_embedder,
            unload_masked_predictor,
            unload_spacy,
        )

        # Build a lightweight SentenceEmbedder without loading HuggingFace weights
        emb = SentenceEmbedder.__new__(SentenceEmbedder)
        emb._cache = OrderedDict()
        emb._cache_max = 8192
        emb._cache_lock = threading.Lock()
        emb._embedding_dim = 4
        uncached_calls: list[list[str]] = []

        def fake_uncached(texts, batch_size=64):
            uncached_calls.append(list(texts))
            return np.ones((len(texts), 4), dtype=np.float32)

        emb._encode_uncached = fake_uncached

        out1 = emb.encode(["earth", "heaven", "earth"])
        assert out1.shape == (3, 4)
        assert uncached_calls == [["earth", "heaven"]]

        out2 = emb.encode(["earth", "heaven"])
        assert out2.shape == (2, 4)
        # Second call hits cache completely
        assert len(uncached_calls) == 1

        unload_masked_predictor()
        unload_embedder()
        unload_spacy()
        clear_model_caches()

    def test_compact_loader_tuple_wrapping_and_logits_at_position(self, monkeypatch):
        import types
        import torch
        import app.pipeline.models as models_mod

        class _FakeTok:
            mask_token = "<mask>"
            mask_token_id = 3

            def __call__(self, text, return_tensors="pt", truncation=True, max_length=512):
                return {
                    "input_ids": torch.tensor([[0, 3, 2]]),
                    "attention_mask": torch.tensor([[1, 1, 1]]),
                }

            def convert_ids_to_tokens(self, idx: int) -> str:
                return {0: "<s>", 1: "▁world", 2: "▁land", 3: "<mask>"}[idx]

        class _FakeCompactLM:
            def __init__(self):
                self.called_pos = None

            def eval(self):
                return self

            def logits_at_position(self, input_ids, attention_mask, position: int):
                self.called_pos = position
                return torch.tensor([[0.1, 5.0, 3.0, 0.2]])

        class _FakeCompactEmb:
            def eval(self):
                return self

        fake_lm = _FakeCompactLM()
        fake_compact = types.SimpleNamespace(
            compact_models_ready=lambda _d: True,
            load_compact_masked_lm=lambda _d: (_FakeTok(), fake_lm),
            load_compact_embedder=lambda _d: (_FakeTok(), _FakeCompactEmb()),
        )
        monkeypatch.setattr(models_mod, "_try_import_compact", lambda: fake_compact)
        monkeypatch.setenv("SCRIPTURE_SLIP_MODEL_MODE", "compact")
        models_mod.unload_masked_predictor()
        models_mod.unload_embedder()

        pred = models_mod.get_masked_predictor()
        assert isinstance(pred, models_mod.MaskedPredictor)
        results = pred.predict("hello <mask>", top_k=2)
        assert fake_lm.called_pos == 1
        assert [w for w, _ in results] == ["world", "land"]

        emb = models_mod.get_embedder()
        assert isinstance(emb, models_mod.SentenceEmbedder)

        models_mod.unload_masked_predictor()
        models_mod.unload_embedder()

    def test_predict_batch_and_round_based_propose_batch(self):
        import torch
        from app.pipeline.models import MaskedPredictor

        class _FakeBatchTok:
            mask_token = "<mask>"
            mask_token_id = 3

            def __call__(self, texts, padding=True, truncation=True, max_length=512, return_tensors="pt"):
                # First row has mask at pos 1, second row has no mask, third row has mask at pos 2
                rows = []
                for t in texts:
                    if "<mask>" not in t:
                        rows.append([0, 1, 2])
                    elif t.startswith("a "):
                        rows.append([0, 3, 2])
                    else:
                        rows.append([0, 1, 3])
                return {
                    "input_ids": torch.tensor(rows),
                    "attention_mask": torch.ones((len(rows), 3), dtype=torch.long),
                }

            def convert_ids_to_tokens(self, idx: int) -> str:
                return {0: "<s>", 1: "▁world", 2: "▁land", 3: "<mask>"}[idx]

        class _FakeBatchLM:
            def __init__(self):
                self.positions_seen = []

            def eval(self):
                return self

            def logits_at_positions(self, input_ids, attention_mask, positions):
                self.positions_seen.append(positions.tolist())
                return torch.tensor([[0.1, 5.0, 3.0, 0.2]] * input_ids.shape[0])

        pred = MaskedPredictor.__new__(MaskedPredictor)
        pred.model_name = "fake"
        pred.device = torch.device("cpu")
        pred.tokenizer = _FakeBatchTok()
        pred.model = _FakeBatchLM()
        pred.mask_token = "<mask>"
        pred.mask_token_id = 3
        pred.torch = torch
        pred._supports_mask_position = True

        batch_out = pred.predict_batch(["a <mask>", "no mask", "b c <mask>"], top_k=2, batch_size=2)
        assert len(batch_out) == 3
        assert [w for w, _ in batch_out[0]] == ["world", "land"]
        assert batch_out[1] == []
        assert [w for w, _ in batch_out[2]] == ["world", "land"]
        assert pred.model.positions_seen == [[1, 0], [2]]

        # Round-based propose_batch stops at 2 surviving TargetProposals per verse
        gen = PuzzleGenerator("en", LANGUAGES["en"])

        class _CountingBatchPredictor:
            mask_token = "<mask>"

            def __init__(self):
                self.batch_sizes: list[int] = []

            def predict_batch(self, texts, top_k=8, batch_size=8):
                self.batch_sizes.append(len(texts))
                return [[("original", 0.6), ("world", 0.2), ("land", 0.1)] for _ in texts]

        counting_pred = _CountingBatchPredictor()
        gen.predictor = counting_pred
        verses = [
            {
                "id": 1,
                "book": "Genesis",
                "chapter": 1,
                "verse": 1,
                "text": "In the beginning God created the heaven and the earth.",
                "book_id": "gn",
            },
            {
                "id": 2,
                "book": "Genesis",
                "chapter": 1,
                "verse": 2,
                "text": "And the Spirit of God moved upon the face of the waters.",
                "book_id": "gn",
            },
        ]
        proposals = gen.propose_batch(verses, ["medium", "medium"])
        assert len(proposals) == 2
        assert all(1 <= len(p.targets) <= 3 for p in proposals)
        assert all(tp.pre_validated is True for p in proposals for tp in p.targets)
        assert len(counting_pred.batch_sizes) <= 4

        # score_and_select_batch skips nlp/agrees when pre_validated=True
        gen.nlp = lambda _t: (_ for _ in ()).throw(AssertionError("Pass 2 must not call nlp when pre_validated=True"))
        gen.embedder = _FakeEmbedder({"world": 0.55, "land": 0.50})
        puzzles = gen.score_and_select_batch(proposals)
        assert len(puzzles) == 2
