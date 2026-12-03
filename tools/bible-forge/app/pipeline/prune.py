"""Offline vocabulary pruning and INT8 quantization for Scripture Slip models.

Compresses the shipped Hugging Face models (``xlm-roberta-base`` and
``paraphrase-multilingual-MiniLM-L12-v2``) into ``data/models/compact/``:

1. **3-language vocabulary pruning** (``en``, ``ru``, ``ro``):
   * Keeps 100% of token IDs observed in the SQLite Bible corpus.
   * Keeps all special tokens, punctuation, digits, and valid Latin
     (including Romanian ``ăîâșț``) and Cyrillic
     (``а-яё``) word/subword pieces so the masked LM retains a rich
     candidate vocabulary.
2. **Shared per-row INT8 embedding + LM decoder quantization**:
   * Quantizes the pruned ``(V, H)`` embedding matrix once into ``int8``
     weights + ``float32`` per-row scales (stored in ``safetensors``).
3. **Dynamic INT8 quantization of transformer linear layers**:
   * Quantizes all non-embedding ``nn.Linear`` layers to ``torch.qint8``.
"""

from __future__ import annotations

import json
import re
import sqlite3
from pathlib import Path
from typing import Any

import torch
import torch.nn as nn

from ..config import DB_PATH, MASK_LM_MODEL, MODEL_DIR, SIMILARITY_MODEL, apply_hf_env

# Valid characters for 3-language (en, ru, ro) candidate tokens:
# SentencePiece word-start marker ▁, whitespace, ASCII digits/letters,
# Romanian (ăîâșț + cedilla variants), Russian Cyrillic,
# and common punctuation.
_ALLOWED_PIECE_RE = re.compile(
    r"^[▁#\s0-9a-zA-Z"
    r"ăîâșțĂÎÂȘȚşţŞŢ"
    r"а-яА-ЯёЁ"
    r"\-'.,;:!?()\"«»—–/]+$"
)

_SPECIAL_TOKEN_STRINGS = frozenset(
    {
        "<s>",
        "<pad>",
        "</s>",
        "<unk>",
        "<mask>",
        "[PAD]",
        "[UNK]",
        "[CLS]",
        "[SEP]",
        "[MASK]",
    }
)


def configure_quantized_engine() -> str:
    """Select an available PyTorch CPU quantization backend."""
    if hasattr(torch.backends, "quantized"):
        supported = torch.backends.quantized.supported_engines
        if "fbgemm" in supported:
            torch.backends.quantized.engine = "fbgemm"
            return "fbgemm"
        if "qnnpack" in supported:
            torch.backends.quantized.engine = "qnnpack"
            return "qnnpack"
    return "none"


def collect_corpus_token_ids(
    tokenizer_path: Path,
    db_path: Path = DB_PATH,
    languages: tuple[str, ...] = ("en", "ru", "ro"),
    batch_size: int = 2000,
) -> set[int]:
    """Scan verses in ``db_path`` (read-only) and return all observed token IDs."""
    from tokenizers import Tokenizer

    if not db_path.exists():
        return set()

    fast_tok = Tokenizer.from_file(str(tokenizer_path))
    used_ids: set[int] = set()

    placeholders = ",".join("?" for _ in languages)
    conn = sqlite3.connect(f"file:{db_path}?mode=ro", uri=True)
    try:
        cur = conn.execute(
            f"SELECT text FROM verses WHERE lang IN ({placeholders})",
            languages,
        )
        batch: list[str] = []
        for (text,) in cur:
            if not text:
                continue
            batch.append(text)
            if len(batch) >= batch_size:
                for enc in fast_tok.encode_batch(batch):
                    used_ids.update(enc.ids)
                batch.clear()
        if batch:
            for enc in fast_tok.encode_batch(batch):
                used_ids.update(enc.ids)
    finally:
        conn.close()

    return used_ids


def _is_valid_4lang_piece(piece: str) -> bool:
    """Return True if ``piece`` is a valid 3-language token or special token."""
    if piece in _SPECIAL_TOKEN_STRINGS:
        return True
    return bool(_ALLOWED_PIECE_RE.match(piece))


def select_kept_token_ids(
    tokenizer_data: dict[str, Any],
    corpus_token_ids: set[int] | None = None,
) -> list[int]:
    """Select sorted original token IDs to keep for ``en``, ``ru``, ``ro``.

    Supports both Unigram (``model.vocab`` as ``[[piece, score], ...]``) and
    WordPiece (``model.vocab`` as ``{piece: id, ...}``).
    """
    model_cfg = tokenizer_data["model"]
    vocab = model_cfg["vocab"]
    corpus_ids = corpus_token_ids or set()

    special_ids: set[int] = set()
    if "unk_id" in model_cfg and model_cfg["unk_id"] is not None:
        special_ids.add(int(model_cfg["unk_id"]))
    for entry in tokenizer_data.get("added_tokens", []):
        if "id" in entry:
            special_ids.add(int(entry["id"]))

    kept: set[int] = set(special_ids) | set(corpus_ids)

    if isinstance(vocab, list):
        for idx, item in enumerate(vocab):
            piece = item[0]
            if idx in kept or _is_valid_4lang_piece(piece):
                kept.add(idx)
    elif isinstance(vocab, dict):
        # WordPiece: keep specials, corpus tokens, valid 4-lang tokens,
        # and all single-character / ##single-char tokens so WordPiece never
        # collapses valid words to [UNK].
        for piece, idx in vocab.items():
            if idx in kept or _is_valid_4lang_piece(piece):
                kept.add(int(idx))
            elif len(piece) == 1 or (piece.startswith("##") and len(piece) == 3):
                kept.add(int(idx))
    else:
        raise TypeError(f"Unsupported tokenizer vocab format: {type(vocab)}")

    return sorted(kept)


def prune_tokenizer_json(
    src_tokenizer_json: Path,
    dst_dir: Path,
    kept_ids: list[int],
    *,
    model_max_length: int = 512,
) -> dict[int, int]:
    """Write a pruned ``tokenizer.json`` + config files into ``dst_dir``.

    Returns ``old_to_new`` ID mapping.
    """
    dst_dir.mkdir(parents=True, exist_ok=True)
    tj = json.loads(src_tokenizer_json.read_text(encoding="utf-8"))
    model_cfg = dict(tj["model"])
    vocab = model_cfg["vocab"]

    old_to_new = {old_id: new_id for new_id, old_id in enumerate(kept_ids)}

    if isinstance(vocab, list):
        model_cfg["vocab"] = [vocab[old_id] for old_id in kept_ids]
        if "unk_id" in model_cfg and model_cfg["unk_id"] is not None:
            model_cfg["unk_id"] = old_to_new[int(model_cfg["unk_id"])]
    elif isinstance(vocab, dict):
        inv_vocab = {int(idx): piece for piece, idx in vocab.items()}
        model_cfg["vocab"] = {
            inv_vocab[old_id]: new_id for new_id, old_id in enumerate(kept_ids)
        }
    else:
        raise TypeError(f"Unsupported tokenizer vocab format: {type(vocab)}")

    new_tj = dict(tj)
    new_tj["model"] = model_cfg
    new_tj["added_tokens"] = [
        {**entry, "id": old_to_new[int(entry["id"])]}
        for entry in tj.get("added_tokens", [])
        if int(entry["id"]) in old_to_new
    ]

    (dst_dir / "tokenizer.json").write_text(
        json.dumps(new_tj, ensure_ascii=False), encoding="utf-8"
    )

    # Ensure special tokens are explicitly declared so AutoTokenizer loads
    # cleanly without needing sentencepiece.bpe.model.
    tok_config = {
        "model_max_length": model_max_length,
        "bos_token": "<s>",
        "eos_token": "</s>",
        "unk_token": "<unk>",
        "sep_token": "</s>",
        "pad_token": "<pad>",
        "cls_token": "<s>",
        "mask_token": "<mask>",
        "tokenizer_class": "PreTrainedTokenizerFast",
    }
    special_map = {
        "bos_token": "<s>",
        "eos_token": "</s>",
        "unk_token": "<unk>",
        "sep_token": "</s>",
        "pad_token": "<pad>",
        "cls_token": "<s>",
        "mask_token": "<mask>",
    }
    if isinstance(vocab, dict) and "[UNK]" in vocab:
        tok_config.update(
            {
                "bos_token": "[CLS]",
                "eos_token": "[SEP]",
                "unk_token": "[UNK]",
                "sep_token": "[SEP]",
                "pad_token": "[PAD]",
                "cls_token": "[CLS]",
                "mask_token": "[MASK]",
            }
        )
        special_map = {k: tok_config[k] for k in special_map}

    (dst_dir / "tokenizer_config.json").write_text(
        json.dumps(tok_config, indent=2), encoding="utf-8"
    )
    (dst_dir / "special_tokens_map.json").write_text(
        json.dumps(special_map, indent=2), encoding="utf-8"
    )
    return old_to_new


def quantize_embedding_int8(weight: torch.Tensor) -> tuple[torch.Tensor, torch.Tensor]:
    """Per-row symmetric INT8 quantization of a 2D embedding matrix.

    Returns ``(weight_q, scale)`` where ``weight_q`` has dtype ``torch.int8``
    and shape ``(V, H)``, and ``scale`` has dtype ``torch.float32`` and shape ``(V,)``.
    """
    w = weight.detach().to(torch.float32)
    abs_max = w.abs().amax(dim=1, keepdim=True).clamp(min=1e-8)
    scale = (abs_max / 127.0).squeeze(1).contiguous()
    weight_q = torch.round(w / abs_max * 127.0).clamp(-127, 127).to(torch.int8).contiguous()
    return weight_q, scale


def _resolve_hf_snapshot_dir(model_name: str) -> Path:
    """Return the local Hugging Face snapshot directory for ``model_name``."""
    apply_hf_env()
    from transformers.utils.hub import cached_file

    cfg_file = Path(cached_file(model_name, "config.json"))
    return cfg_file.parent


def _dir_size_bytes(path: Path) -> int:
    return sum(p.stat().st_size for p in path.rglob("*") if p.is_file())


def _quantize_non_embedding_state_dict(
    model: nn.Module,
    skip_prefixes: tuple[str, ...],
) -> dict[str, torch.Tensor]:
    """Quantize all non-skipped ``nn.Linear`` weights to per-row INT8 + scale."""
    sd: dict[str, torch.Tensor] = {}
    linear_prefixes: set[str] = set()
    for mod_name, mod in model.named_modules():
        if any(mod_name == p or mod_name.startswith(f"{p}.") for p in skip_prefixes):
            continue
        if isinstance(mod, nn.Linear):
            linear_prefixes.add(mod_name)
            wq, sc = quantize_embedding_int8(mod.weight)
            sd[f"{mod_name}.weight_q"] = wq
            sd[f"{mod_name}.scale"] = sc.unsqueeze(1)
            if mod.bias is not None:
                sd[f"{mod_name}.bias"] = mod.bias.detach().to(torch.float32).contiguous()

    for key, val in model.state_dict().items():
        if any(key == p or key.startswith(f"{p}.") for p in skip_prefixes):
            continue
        mod_prefix = key.rsplit(".", 1)[0] if "." in key else ""
        if mod_prefix in linear_prefixes:
            continue
        sd[key] = val.detach().to(torch.float32).contiguous()
    return sd


def prune_and_quantize_masked_lm(
    model_name: str = MASK_LM_MODEL,
    dst_dir: Path | None = None,
    db_path: Path = DB_PATH,
) -> dict[str, Any]:
    """Prune and INT8-quantize ``xlm-roberta-base`` into ``dst_dir``."""
    apply_hf_env()
    from safetensors.torch import save_file
    from transformers import AutoModelForMaskedLM

    if dst_dir is None:
        dst_dir = MODEL_DIR / "compact" / "xlm-roberta-base"
    dst_dir.mkdir(parents=True, exist_ok=True)

    snapshot_dir = _resolve_hf_snapshot_dir(model_name)
    src_tok_json = snapshot_dir / "tokenizer.json"
    tj = json.loads(src_tok_json.read_text(encoding="utf-8"))

    corpus_ids = collect_corpus_token_ids(src_tok_json, db_path=db_path)
    kept_ids = select_kept_token_ids(tj, corpus_token_ids=corpus_ids)
    prune_tokenizer_json(src_tok_json, dst_dir, kept_ids)

    model = AutoModelForMaskedLM.from_pretrained(model_name)
    model.eval()
    orig_vocab = model.config.vocab_size
    pruned_vocab = len(kept_ids)

    kept_tensor = torch.tensor(kept_ids, dtype=torch.long)
    with torch.no_grad():
        emb_weight = model.roberta.embeddings.word_embeddings.weight[kept_tensor].clone()
        lm_bias = model.lm_head.bias[kept_tensor].clone().to(torch.float32)

    weight_q, scale = quantize_embedding_int8(emb_weight)
    save_file(
        {"weight_q": weight_q, "scale": scale, "lm_head_bias": lm_bias},
        str(dst_dir / "embeddings_int8.safetensors"),
    )

    non_emb_sd = _quantize_non_embedding_state_dict(
        model,
        skip_prefixes=(
            "roberta.embeddings.word_embeddings",
            "lm_head.decoder",
            "lm_head.bias",
        ),
    )
    save_file(non_emb_sd, str(dst_dir / "model_int8.safetensors"))

    config = model.config
    config.vocab_size = pruned_vocab
    config.save_pretrained(dst_dir)

    meta = {
        "format_version": 2,
        "kind": "masked_lm",
        "source_model": model_name,
        "orig_vocab_size": orig_vocab,
        "pruned_vocab_size": pruned_vocab,
        "corpus_token_count": len(corpus_ids),
        "quantized_scheme": "per_row_int8_weight_only",
        "padding_idx": int(config.pad_token_id),
    }
    (dst_dir / "compact_meta.json").write_text(
        json.dumps(meta, indent=2), encoding="utf-8"
    )
    meta["disk_bytes"] = _dir_size_bytes(dst_dir)
    return meta


def prune_and_quantize_embedder(
    model_name: str = SIMILARITY_MODEL,
    dst_dir: Path | None = None,
    db_path: Path = DB_PATH,
) -> dict[str, Any]:
    """Prune and INT8-quantize ``paraphrase-multilingual-MiniLM-L12-v2``."""
    apply_hf_env()
    from safetensors.torch import save_file
    from transformers import AutoModel

    if dst_dir is None:
        dst_dir = MODEL_DIR / "compact" / "minilm"
    dst_dir.mkdir(parents=True, exist_ok=True)

    snapshot_dir = _resolve_hf_snapshot_dir(model_name)
    src_tok_json = snapshot_dir / "tokenizer.json"
    tj = json.loads(src_tok_json.read_text(encoding="utf-8"))

    corpus_ids = collect_corpus_token_ids(src_tok_json, db_path=db_path)
    kept_ids = select_kept_token_ids(tj, corpus_token_ids=corpus_ids)
    prune_tokenizer_json(src_tok_json, dst_dir, kept_ids)

    model = AutoModel.from_pretrained(model_name)
    model.eval()
    orig_vocab = model.config.vocab_size
    pruned_vocab = len(kept_ids)

    kept_tensor = torch.tensor(kept_ids, dtype=torch.long)
    with torch.no_grad():
        emb_weight = model.embeddings.word_embeddings.weight[kept_tensor].clone()

    weight_q, scale = quantize_embedding_int8(emb_weight)
    save_file(
        {"weight_q": weight_q, "scale": scale},
        str(dst_dir / "embeddings_int8.safetensors"),
    )

    non_emb_sd = _quantize_non_embedding_state_dict(
        model,
        skip_prefixes=("embeddings.word_embeddings",),
    )
    save_file(non_emb_sd, str(dst_dir / "model_int8.safetensors"))

    config = model.config
    config.vocab_size = pruned_vocab
    config.save_pretrained(dst_dir)

    meta = {
        "format_version": 2,
        "kind": "embedder",
        "source_model": model_name,
        "orig_vocab_size": orig_vocab,
        "pruned_vocab_size": pruned_vocab,
        "corpus_token_count": len(corpus_ids),
        "quantized_scheme": "per_row_int8_weight_only",
        "padding_idx": int(config.pad_token_id),
    }
    (dst_dir / "compact_meta.json").write_text(
        json.dumps(meta, indent=2), encoding="utf-8"
    )
    meta["disk_bytes"] = _dir_size_bytes(dst_dir)
    return meta


def prepare_compact_models(
    compact_dir: Path | None = None,
    db_path: Path = DB_PATH,
) -> dict[str, Any]:
    """Build both compact models under ``compact_dir`` (default ``data/models/compact``)."""
    base_dir = compact_dir if compact_dir is not None else MODEL_DIR / "compact"
    mlm_meta = prune_and_quantize_masked_lm(
        MASK_LM_MODEL, dst_dir=base_dir / "xlm-roberta-base", db_path=db_path
    )
    emb_meta = prune_and_quantize_embedder(
        SIMILARITY_MODEL, dst_dir=base_dir / "minilm", db_path=db_path
    )
    return {"xlm-roberta-base": mlm_meta, "minilm": emb_meta}
