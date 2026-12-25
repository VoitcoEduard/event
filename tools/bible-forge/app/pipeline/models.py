"""Loading and caching of the local machine-learning models.

Three kinds of models are used:

* a **spaCy** pipeline per language, for tokenisation, part-of-speech tags and
  morphological features;
* **XLM-RoBERTa** (``xlm-roberta-base``), a multilingual masked language model
  that proposes context-aware replacements for a masked word;
* a **multilingual MiniLM** (``paraphrase-multilingual-MiniLM-L12-v2``), used to
  score how close a proposed replacement is to the word it replaces.

Every model is downloaded once into ``data/models`` and then works offline.
"""

from __future__ import annotations

import gc
import inspect
import logging
import os
import threading
from collections import OrderedDict
from functools import lru_cache
from pathlib import Path

import numpy as np

from ..config import (
    LANGUAGES,
    MASK_LM_MODEL,
    MODEL_DIR,
    SIMILARITY_MODEL,
    apply_hf_env,
)

log = logging.getLogger(__name__)

_lock = threading.Lock()


def _setup_cpu_runtime():
    """Tune CPU runtime for lower memory and multi-core efficiency on low-power hosts."""
    import torch

    # Bound threads to avoid CPU thrashing on 4-core Celerons and similar hosts
    threads = int(os.environ.get("TORCH_NUM_THREADS", min(4, max(1, os.cpu_count() or 1))))
    torch.set_num_threads(threads)

    # Configure quantization engine
    if hasattr(torch.backends, "quantized"):
        if "fbgemm" in torch.backends.quantized.supported_engines:
            torch.backends.quantized.engine = "fbgemm"
        elif "qnnpack" in torch.backends.quantized.supported_engines:
            torch.backends.quantized.engine = "qnnpack"


def _torch_device():
    import torch

    forced = os.environ.get("SCRIPTURE_SLIP_DEVICE")
    if forced:
        return torch.device(forced)

    if torch.cuda.is_available():
        return torch.device("cuda")
    if getattr(torch.backends, "mps", None) is not None and torch.backends.mps.is_available():
        return torch.device("mps")
    return torch.device("cpu")


_SPACY_CACHE_SIZE = 1 if os.environ.get("SCRIPTURE_SLIP_LOW_MEM", "1") != "0" else 4


def _compact_dir() -> Path:
    data_override = os.environ.get("SCRIPTURE_SLIP_DATA")
    if data_override:
        return Path(data_override) / "models" / "compact"
    return MODEL_DIR / "compact"


def _try_import_compact():
    try:
        from . import compact

        return compact
    except ImportError:
        return None


def _model_mode() -> str:
    return os.environ.get("SCRIPTURE_SLIP_MODEL_MODE", "auto").strip().lower()


# ---------------------------------------------------------------------------
# spaCy
# ---------------------------------------------------------------------------

@lru_cache(maxsize=_SPACY_CACHE_SIZE)
def load_spacy(lang: str):
    """Load (and cache) the spaCy pipeline for ``lang``.

    Keeps at most 1 model in RAM by default (``SCRIPTURE_SLIP_LOW_MEM != "0"``),
    and disables parser, ner and lemmatizer which are not needed for
    POS/morphology checks.
    """
    import spacy

    model = LANGUAGES[lang].spacy_model
    log.info("loading spaCy model %s (stripped)", model)
    nlp = spacy.load(model, disable=["ner", "parser", "lemmatizer"])
    nlp.max_length = 10_000
    return nlp


def unload_spacy() -> None:
    """Release cached spaCy pipelines and run garbage collection."""
    load_spacy.cache_clear()
    gc.collect()


# ---------------------------------------------------------------------------
# Masked language model
# ---------------------------------------------------------------------------

class MaskedPredictor:
    """Thin wrapper around a multilingual masked language model."""

    def __init__(
        self,
        model_name: str = MASK_LM_MODEL,
        *,
        tokenizer=None,
        model=None,
    ) -> None:
        apply_hf_env()
        import torch

        self.model_name = model_name
        self.device = torch.device("cpu") if model is not None else _torch_device()
        if self.device.type == "cpu":
            _setup_cpu_runtime()
        if tokenizer is not None and model is not None:
            self.tokenizer = tokenizer
            self.model = model
            self.model.eval()
        else:
            from transformers import AutoModelForMaskedLM, AutoTokenizer

            self.tokenizer = AutoTokenizer.from_pretrained(model_name)
            self.model = AutoModelForMaskedLM.from_pretrained(model_name)
            self.model.eval()

            # Dynamic INT8 quantization on CPU for low-memory hosts (e.g. Celeron 4GB RAM)
            quantize = os.environ.get("SCRIPTURE_SLIP_QUANTIZE", "1") == "1"
            if self.device.type == "cpu" and quantize:
                try:
                    import torch.ao.quantization as quantization

                    self.model = quantization.quantize_dynamic(
                        self.model, {torch.nn.Linear}, dtype=torch.qint8
                    )
                    log.info("Quantized %s linear layers to INT8 on CPU", model_name)
                except Exception as exc:
                    log.warning("INT8 quantization skipped for %s: %s", model_name, exc)

            self.model.to(self.device)
        self.mask_token = self.tokenizer.mask_token
        self.mask_token_id = self.tokenizer.mask_token_id
        self.torch = torch
        self._supports_mask_position = self._check_mask_position_support(self.model)
        log.info("masked LM %s ready on %s", model_name, self.device)

    @staticmethod
    def _check_mask_position_support(model) -> bool:
        if getattr(model, "supports_mask_position", False):
            return True
        forward = getattr(model, "forward", None)
        if forward is None:
            return False
        try:
            return "mask_position" in inspect.signature(forward).parameters
        except (TypeError, ValueError):
            return False

    def _extract_mask_logits(self, input_ids, attention_mask, position: int):
        """Return 1D logits for ``position`` without projecting non-mask tokens."""
        if hasattr(self.model, "logits_at_position"):
            logits = self.model.logits_at_position(input_ids, attention_mask, position)
            if logits.ndim == 3:
                return logits[0, 0] if logits.shape[1] == 1 else logits[0, position]
            if logits.ndim == 2:
                return logits[0]
            return logits
        if self._supports_mask_position:
            out = self.model(
                input_ids=input_ids,
                attention_mask=attention_mask,
                mask_position=position,
            )
            logits = out.logits if hasattr(out, "logits") else out
            if logits.ndim == 3:
                return logits[0, 0] if logits.shape[1] == 1 else logits[0, position]
            if logits.ndim == 2:
                return logits[0]
            return logits
        if hasattr(self.model, "roberta") and hasattr(self.model, "lm_head"):
            hidden = self.model.roberta(
                input_ids=input_ids, attention_mask=attention_mask
            ).last_hidden_state
            return self.model.lm_head(hidden[:, position : position + 1, :])[0, 0]
        logits = self.model(input_ids=input_ids, attention_mask=attention_mask).logits
        return logits[0, position]

    def predict(self, text: str, top_k: int = 8) -> list[tuple[str, float]]:
        """Return the ``top_k`` most likely replacements for the single mask.

        ``text`` must contain exactly one mask token.
        """
        torch = self.torch
        encoded = self.tokenizer(text, return_tensors="pt", truncation=True, max_length=512)
        input_ids = encoded["input_ids"].to(self.device)
        attention_mask = encoded["attention_mask"].to(self.device)
        mask_positions = (input_ids == self.mask_token_id).nonzero(as_tuple=False)
        if mask_positions.shape[0] == 0:
            return []
        position = int(mask_positions[0][1])

        with torch.inference_mode():
            logits_1d = self._extract_mask_logits(input_ids, attention_mask, position)
        logits_f = logits_1d.float()
        k = min(top_k, logits_f.shape[-1])
        top = torch.topk(logits_f, k=k)
        lse = torch.logsumexp(logits_f, dim=-1)
        probs = torch.exp(top.values - lse)

        results: list[tuple[str, float]] = []
        for token_id, probability in zip(top.indices.tolist(), probs.tolist(), strict=False):
            piece = self.tokenizer.convert_ids_to_tokens(token_id)
            # SentencePiece marks the start of a word with "▁".  A piece
            # without it is the continuation of the previous word - a fragment
            # like "nsä" - and can never replace a whole word.
            if not piece.startswith("▁"):
                continue
            word = piece.lstrip("▁").strip()
            if not word:
                continue
            results.append((word, float(probability)))
        return results

    def _extract_batch_mask_logits(self, input_ids, attention_mask, positions):
        """Return ``(B, V)`` logits for ``positions`` without projecting non-mask tokens."""
        torch = self.torch
        if hasattr(self.model, "logits_at_positions"):
            return self.model.logits_at_positions(input_ids, attention_mask, positions)
        batch_idx = torch.arange(input_ids.shape[0], device=input_ids.device)
        if hasattr(self.model, "roberta") and hasattr(self.model, "lm_head"):
            hidden = self.model.roberta(
                input_ids=input_ids, attention_mask=attention_mask
            ).last_hidden_state
            masked_hidden = hidden[batch_idx, positions, :]
            return self.model.lm_head(masked_hidden.unsqueeze(1)).squeeze(1)
        logits = self.model(input_ids=input_ids, attention_mask=attention_mask).logits
        return logits[batch_idx, positions, :]

    def predict_batch(
        self,
        texts: list[str],
        top_k: int = 8,
        batch_size: int = 8,
    ) -> list[list[tuple[str, float]]]:
        """Batched masked prediction for a list of single-mask texts."""
        if not texts:
            return []
        torch = self.torch
        all_results: list[list[tuple[str, float]]] = []

        for start in range(0, len(texts), batch_size):
            chunk = texts[start : start + batch_size]
            encoded = self.tokenizer(
                chunk,
                padding=True,
                truncation=True,
                max_length=512,
                return_tensors="pt",
            )
            input_ids = encoded["input_ids"].to(self.device)
            attention_mask = encoded["attention_mask"].to(self.device)

            mask_matches = input_ids == self.mask_token_id
            has_mask = mask_matches.any(dim=1)
            positions = mask_matches.long().argmax(dim=1)

            with torch.inference_mode():
                logits_2d = self._extract_batch_mask_logits(
                    input_ids, attention_mask, positions
                )

            logits_f = logits_2d.float()
            k = min(top_k, logits_f.shape[-1])
            top = torch.topk(logits_f, k=k, dim=-1)
            lse = torch.logsumexp(logits_f, dim=-1, keepdim=True)
            probs = torch.exp(top.values - lse)

            indices_rows = top.indices.tolist()
            probs_rows = probs.tolist()
            has_mask_rows = has_mask.tolist()

            for row_has_mask, id_row, prob_row in zip(
                has_mask_rows, indices_rows, probs_rows, strict=True
            ):
                if not row_has_mask:
                    all_results.append([])
                    continue
                row_results: list[tuple[str, float]] = []
                for token_id, probability in zip(id_row, prob_row, strict=False):
                    piece = self.tokenizer.convert_ids_to_tokens(token_id)
                    if not piece.startswith("▁"):
                        continue
                    word = piece.lstrip("▁").strip()
                    if not word:
                        continue
                    row_results.append((word, float(probability)))
                all_results.append(row_results)

        return all_results


@lru_cache(maxsize=2)
def get_masked_predictor(model_name: str = MASK_LM_MODEL) -> MaskedPredictor:
    with _lock:
        if model_name == MASK_LM_MODEL:
            mode = _model_mode()
            if mode in ("auto", "compact"):
                compact_mod = _try_import_compact()
                cdir = _compact_dir()
                if compact_mod is not None and compact_mod.compact_models_ready(cdir):
                    tokenizer, model = compact_mod.load_compact_masked_lm(cdir)
                    return MaskedPredictor(
                        f"{model_name} (compact)", tokenizer=tokenizer, model=model
                    )
                if mode == "compact":
                    raise RuntimeError(
                        f"Compact masked LM requested (SCRIPTURE_SLIP_MODEL_MODE=compact) "
                        f"but models are not ready in {cdir}"
                    )
        return MaskedPredictor(model_name)


def unload_masked_predictor() -> None:
    """Release cached masked LM predictors and run garbage collection."""
    get_masked_predictor.cache_clear()
    gc.collect()


# ---------------------------------------------------------------------------
# Sentence embeddings
# ---------------------------------------------------------------------------

class SentenceEmbedder:
    """Multilingual sentence embeddings with mean pooling.

    This mirrors the pooling configuration of
    ``paraphrase-multilingual-MiniLM-L12-v2`` (mean pooling over the attention
    mask followed by L2 normalisation) without pulling in the whole
    sentence-transformers stack.
    """

    def __init__(
        self,
        model_name: str = SIMILARITY_MODEL,
        *,
        tokenizer=None,
        model=None,
    ) -> None:
        apply_hf_env()
        import torch

        self.model_name = model_name
        self.device = torch.device("cpu") if model is not None else _torch_device()
        if self.device.type == "cpu":
            _setup_cpu_runtime()
        if tokenizer is not None and model is not None:
            self.tokenizer = tokenizer
            self.model = model
            self.model.eval()
        else:
            from transformers import AutoModel, AutoTokenizer

            self.tokenizer = AutoTokenizer.from_pretrained(model_name)
            self.model = AutoModel.from_pretrained(model_name)
            self.model.eval()

            quantize = os.environ.get("SCRIPTURE_SLIP_QUANTIZE", "1") == "1"
            if self.device.type == "cpu" and quantize:
                try:
                    import torch.ao.quantization as quantization

                    self.model = quantization.quantize_dynamic(
                        self.model, {torch.nn.Linear}, dtype=torch.qint8
                    )
                    log.info("Quantized %s linear layers to INT8 on CPU", model_name)
                except Exception as exc:
                    log.warning("INT8 quantization skipped for %s: %s", model_name, exc)

            self.model.to(self.device)
        self.torch = torch
        self._cache: OrderedDict[str, np.ndarray] = OrderedDict()
        self._cache_max = 8192
        self._cache_lock = threading.Lock()
        self._embedding_dim = 384
        log.info("similarity model %s ready on %s", model_name, self.device)

    def clear_cache(self) -> None:
        with self._cache_lock:
            self._cache.clear()

    def _encode_uncached(self, texts: list[str], batch_size: int = 64) -> np.ndarray:
        torch = self.torch
        vectors: list[np.ndarray] = []
        for start in range(0, len(texts), batch_size):
            chunk = texts[start : start + batch_size]
            encoded = self.tokenizer(
                chunk,
                padding=True,
                truncation=True,
                max_length=128,
                return_tensors="pt",
            )
            input_ids = encoded["input_ids"].to(self.device)
            attention_mask = encoded["attention_mask"].to(self.device)
            with torch.inference_mode():
                output = self.model(input_ids=input_ids, attention_mask=attention_mask)
            hidden = output.last_hidden_state
            mask = attention_mask.unsqueeze(-1).to(hidden.dtype)
            summed = (hidden * mask).sum(dim=1)
            counts = mask.sum(dim=1).clamp(min=1e-9)
            pooled = summed / counts
            pooled = torch.nn.functional.normalize(pooled, p=2, dim=1)
            vectors.append(pooled.cpu().float().numpy())
        if not vectors:
            return np.zeros((0, self._embedding_dim), dtype=np.float32)
        result = np.concatenate(vectors, axis=0)
        if result.shape[1] > 0:
            self._embedding_dim = result.shape[1]
        return result

    def encode(self, texts: list[str], batch_size: int = 64) -> np.ndarray:
        """Return L2-normalised embeddings for ``texts`` with LRU caching."""
        if not texts:
            return np.zeros((0, self._embedding_dim), dtype=np.float32)

        cached: dict[str, np.ndarray] = {}
        missing: list[str] = []
        seen_missing: set[str] = set()

        with self._cache_lock:
            for text in texts:
                vec = self._cache.get(text)
                if vec is not None:
                    self._cache.move_to_end(text)
                    cached[text] = vec
                elif text not in seen_missing:
                    seen_missing.add(text)
                    missing.append(text)

        if missing:
            computed = self._encode_uncached(missing, batch_size=batch_size)
            with self._cache_lock:
                for text, vec in zip(missing, computed, strict=True):
                    self._cache[text] = vec
                    self._cache.move_to_end(text)
                    cached[text] = vec
                while len(self._cache) > self._cache_max:
                    self._cache.popitem(last=False)

        return np.stack([cached[text] for text in texts], axis=0)

    def similarity(self, a: str, b: str) -> float:
        """Cosine similarity between two short texts."""
        embeddings = self.encode([a, b])
        if embeddings.shape[0] < 2:
            return 0.0
        return float(np.dot(embeddings[0], embeddings[1]))


@lru_cache(maxsize=2)
def get_embedder(model_name: str = SIMILARITY_MODEL) -> SentenceEmbedder:
    with _lock:
        if model_name == SIMILARITY_MODEL:
            mode = _model_mode()
            if mode in ("auto", "compact"):
                compact_mod = _try_import_compact()
                cdir = _compact_dir()
                if compact_mod is not None and compact_mod.compact_models_ready(cdir):
                    tokenizer, model = compact_mod.load_compact_embedder(cdir)
                    return SentenceEmbedder(
                        f"{model_name} (compact)", tokenizer=tokenizer, model=model
                    )
                if mode == "compact":
                    raise RuntimeError(
                        f"Compact embedder requested (SCRIPTURE_SLIP_MODEL_MODE=compact) "
                        f"but models are not ready in {cdir}"
                    )
        return SentenceEmbedder(model_name)


def unload_embedder() -> None:
    """Release cached embedder models and run garbage collection."""
    get_embedder.cache_clear()
    gc.collect()


def clear_model_caches() -> None:
    """Release all cached ML models (masked LM, embedder, spaCy) from RAM."""
    get_masked_predictor.cache_clear()
    get_embedder.cache_clear()
    load_spacy.cache_clear()
    gc.collect()


def cosine(a: np.ndarray, b: np.ndarray) -> float:
    """Cosine similarity between two normalised vectors."""
    denominator = float(np.linalg.norm(a) * np.linalg.norm(b))
    if denominator == 0.0:
        return 0.0
    return float(np.dot(a, b) / denominator)
