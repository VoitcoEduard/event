"""Low-RAM runtime loaders for pruned, INT8-quantized Scripture Slip models.

Provides drop-in compact replacements for ``xlm-roberta-base`` (masked LM) and
``paraphrase-multilingual-MiniLM-L12-v2`` (sentence embedder) without ever
allocating the full FP32 weights at load time:

* ``Int8SharedEmbedding`` and ``Int8SharedLMDecoder`` share a single per-row
  ``int8`` embedding matrix (``weight_q`` + ``scale``).
* ``Int8Linear`` stores transformer linear weights in per-row ``int8`` +
  ``float32`` scale (weight-only quantization, avoiding per-tensor ``qnnpack``
  activation distortion on multilingual transformers).
* ``CompactMaskedLM.logits_at_position`` evaluates ``lm_head`` only at the
  single masked token position rather than over the full sequence.
"""

from __future__ import annotations

import json
from pathlib import Path

import torch
import torch.nn as nn
import torch.nn.functional as F

_REQUIRED_FILES = (
    "compact_meta.json",
    "config.json",
    "tokenizer.json",
    "embeddings_int8.safetensors",
    "model_int8.safetensors",
)


class Int8SharedEmbedding(nn.Module):
    """Per-row INT8 embedding lookup that dequantizes only the accessed rows."""

    def __init__(
        self,
        weight_q: torch.Tensor,
        scale: torch.Tensor,
        padding_idx: int | None = None,
    ) -> None:
        super().__init__()
        self.register_buffer("weight_q", weight_q)
        self.register_buffer("scale", scale)
        self.padding_idx = padding_idx

    def forward(self, input_ids: torch.Tensor) -> torch.Tensor:
        emb = self.weight_q[input_ids].to(torch.float32) * self.scale[input_ids].unsqueeze(-1)
        if self.padding_idx is not None:
            emb = emb.masked_fill(input_ids.unsqueeze(-1) == self.padding_idx, 0.0)
        return emb


class Int8SharedLMDecoder(nn.Module):
    """Chunked INT8 LM decoder sharing ``weight_q`` and ``scale`` with the embedding."""

    def __init__(
        self,
        weight_q: torch.Tensor,
        scale: torch.Tensor,
        bias: torch.Tensor | None = None,
        chunk_size: int = 8192,
    ) -> None:
        super().__init__()
        self.register_buffer("weight_q", weight_q)
        self.register_buffer("scale", scale)
        if bias is not None:
            self.register_buffer("bias", bias)
        else:
            self.bias = None
        self.vocab_size = int(weight_q.shape[0])
        self.chunk_size = chunk_size

    def forward(self, hidden: torch.Tensor) -> torch.Tensor:
        orig_shape = hidden.shape[:-1]
        h_2d = hidden.reshape(-1, hidden.shape[-1])
        chunks: list[torch.Tensor] = []
        for start in range(0, self.vocab_size, self.chunk_size):
            end = min(start + self.chunk_size, self.vocab_size)
            w_chunk = self.weight_q[start:end].to(torch.float32)
            logits_chunk = torch.matmul(h_2d, w_chunk.t()) * self.scale[start:end]
            if self.bias is not None:
                logits_chunk = logits_chunk + self.bias[start:end]
            chunks.append(logits_chunk)
        return torch.cat(chunks, dim=-1).reshape(*orig_shape, self.vocab_size)


class Int8Linear(nn.Module):
    """Per-row INT8 weight-only linear layer (FP32 activations)."""

    def __init__(
        self,
        in_features: int,
        out_features: int,
        has_bias: bool = True,
    ) -> None:
        super().__init__()
        self.in_features = in_features
        self.out_features = out_features
        self.register_buffer("weight_q", torch.empty((out_features, in_features), dtype=torch.int8))
        self.register_buffer("scale", torch.empty((out_features, 1), dtype=torch.float32))
        if has_bias:
            self.register_buffer("bias", torch.empty((out_features,), dtype=torch.float32))
        else:
            self.bias = None

    def forward(self, x: torch.Tensor) -> torch.Tensor:
        w = self.weight_q.to(torch.float32) * self.scale
        return F.linear(x, w, self.bias)


class CompactMaskedLM(nn.Module):
    """Wrapper around a quantized ``XLMRobertaForMaskedLM`` skeleton."""

    def __init__(self, base_model: nn.Module) -> None:
        super().__init__()
        self.base = base_model
        self.config = base_model.config

    def _apply_lm_head(self, hidden: torch.Tensor) -> torch.Tensor:
        x = self.base.lm_head.dense(hidden)
        x = F.gelu(x)
        x = self.base.lm_head.layer_norm(x)
        return self.base.lm_head.decoder(x)

    def logits_at_position(
        self,
        input_ids: torch.Tensor,
        attention_mask: torch.Tensor | None,
        position: int | torch.Tensor,
    ) -> torch.Tensor:
        """Compute vocabulary logits only at ``position``, skipping other tokens."""
        outputs = self.base.roberta(
            input_ids=input_ids,
            attention_mask=attention_mask,
            return_dict=True,
        )
        hidden = outputs.last_hidden_state[:, position, :]
        return self._apply_lm_head(hidden)

    def logits_at_positions(
        self,
        input_ids: torch.Tensor,
        attention_mask: torch.Tensor | None,
        positions: torch.Tensor,
    ) -> torch.Tensor:
        """Compute vocabulary logits at per-item ``positions`` ``(B,)``."""
        outputs = self.base.roberta(
            input_ids=input_ids,
            attention_mask=attention_mask,
            return_dict=True,
        )
        batch_idx = torch.arange(input_ids.shape[0], device=input_ids.device)
        hidden = outputs.last_hidden_state[batch_idx, positions, :]
        return self._apply_lm_head(hidden)

    def forward(
        self,
        input_ids: torch.Tensor,
        attention_mask: torch.Tensor | None = None,
        **kwargs,
    ):
        return self.base(input_ids=input_ids, attention_mask=attention_mask, **kwargs)


class CompactEmbedder(nn.Module):
    """Wrapper around a quantized ``BertModel`` skeleton."""

    def __init__(self, base_model: nn.Module) -> None:
        super().__init__()
        self.base = base_model
        self.config = base_model.config

    def forward(
        self,
        input_ids: torch.Tensor,
        attention_mask: torch.Tensor | None = None,
        **kwargs,
    ):
        return self.base(input_ids=input_ids, attention_mask=attention_mask, **kwargs)


def _resolve_submodel_dir(model_dir: Path, subdir: str) -> Path:
    model_dir = Path(model_dir)
    if (model_dir / "compact_meta.json").exists():
        return model_dir
    return model_dir / subdir


def _dir_is_ready(sub_dir: Path) -> bool:
    return sub_dir.is_dir() and all((sub_dir / fname).is_file() for fname in _REQUIRED_FILES)


def compact_models_ready(model_dir: Path) -> bool:
    """Return True if both compact models exist and contain all required files."""
    model_dir = Path(model_dir)
    return _dir_is_ready(model_dir / "xlm-roberta-base") and _dir_is_ready(
        model_dir / "minilm"
    )


def _replace_linears_with_int8(
    module: nn.Module,
    prefix: str = "",
    skip_prefixes: tuple[str, ...] = (),
) -> None:
    """Recursively replace ``nn.Linear`` modules with ``Int8Linear``."""
    for name, child in list(module.named_children()):
        full_name = f"{prefix}.{name}" if prefix else name
        if any(full_name == p or full_name.startswith(f"{p}.") for p in skip_prefixes):
            continue
        if isinstance(child, nn.Linear):
            setattr(
                module,
                name,
                Int8Linear(
                    child.in_features,
                    child.out_features,
                    has_bias=child.bias is not None,
                ),
            )
        else:
            _replace_linears_with_int8(child, full_name, skip_prefixes)


def _materialize_meta_tensors(module: nn.Module) -> None:
    """Replace any remaining ``meta`` parameters/buffers with CPU tensors."""
    for mod in module.modules():
        for pname, param in list(mod._parameters.items()):
            if param is not None and param.device.type == "meta":
                mod._parameters[pname] = nn.Parameter(
                    torch.empty(param.shape, dtype=param.dtype, device="cpu"),
                    requires_grad=False,
                )
        for bname, buf in list(mod._buffers.items()):
            if buf is not None and buf.device.type == "meta":
                if bname == "position_ids":
                    val = torch.arange(buf.shape[-1], dtype=buf.dtype, device="cpu").reshape(
                        buf.shape
                    )
                else:
                    val = torch.zeros(buf.shape, dtype=buf.dtype, device="cpu")
                mod._buffers[bname] = val


def _load_tokenizer(sub_dir: Path):
    from transformers import AutoTokenizer

    return AutoTokenizer.from_pretrained(str(sub_dir), local_files_only=True)


def load_compact_masked_lm(model_dir: Path) -> tuple[object, CompactMaskedLM]:
    """Load the pruned, INT8-quantized masked LM without allocating FP32 weights."""
    from safetensors.torch import load_file
    from transformers import AutoConfig, AutoModelForMaskedLM

    sub_dir = _resolve_submodel_dir(model_dir, "xlm-roberta-base")
    meta = json.loads((sub_dir / "compact_meta.json").read_text(encoding="utf-8"))

    tokenizer = _load_tokenizer(sub_dir)
    config = AutoConfig.from_pretrained(str(sub_dir), local_files_only=True)

    with torch.device("meta"):
        model = AutoModelForMaskedLM.from_config(config)

    emb_tensors = load_file(str(sub_dir / "embeddings_int8.safetensors"), device="cpu")
    weight_q = emb_tensors["weight_q"]
    scale = emb_tensors["scale"]
    lm_bias = emb_tensors["lm_head_bias"]

    padding_idx = meta.get("padding_idx", getattr(config, "pad_token_id", None))
    model.roberta.embeddings.word_embeddings = Int8SharedEmbedding(
        weight_q, scale, padding_idx=padding_idx
    )
    model.lm_head.decoder = Int8SharedLMDecoder(weight_q, scale, bias=lm_bias)
    model.lm_head.bias = nn.Parameter(torch.zeros(1), requires_grad=False)

    _replace_linears_with_int8(
        model,
        skip_prefixes=("roberta.embeddings.word_embeddings", "lm_head.decoder"),
    )

    sd = load_file(str(sub_dir / "model_int8.safetensors"), device="cpu")
    model.load_state_dict(sd, strict=False, assign=True)
    _materialize_meta_tensors(model)
    model.eval()
    return tokenizer, CompactMaskedLM(model)


def load_compact_embedder(model_dir: Path) -> tuple[object, CompactEmbedder]:
    """Load the pruned, INT8-quantized sentence embedder without allocating FP32 weights."""
    from safetensors.torch import load_file
    from transformers import AutoConfig, AutoModel

    sub_dir = _resolve_submodel_dir(model_dir, "minilm")
    meta = json.loads((sub_dir / "compact_meta.json").read_text(encoding="utf-8"))

    tokenizer = _load_tokenizer(sub_dir)
    config = AutoConfig.from_pretrained(str(sub_dir), local_files_only=True)

    with torch.device("meta"):
        model = AutoModel.from_config(config)

    emb_tensors = load_file(str(sub_dir / "embeddings_int8.safetensors"), device="cpu")
    weight_q = emb_tensors["weight_q"]
    scale = emb_tensors["scale"]

    padding_idx = meta.get("padding_idx", getattr(config, "pad_token_id", None))
    model.embeddings.word_embeddings = Int8SharedEmbedding(
        weight_q, scale, padding_idx=padding_idx
    )

    _replace_linears_with_int8(
        model,
        skip_prefixes=("embeddings.word_embeddings",),
    )

    sd = load_file(str(sub_dir / "model_int8.safetensors"), device="cpu")
    model.load_state_dict(sd, strict=False, assign=True)
    _materialize_meta_tensors(model)
    model.eval()
    return tokenizer, CompactEmbedder(model)
