"""Tests for vocabulary pruning, INT8 shared embeddings, and compact loaders."""

from __future__ import annotations

import json
from pathlib import Path

import pytest
import torch
import torch.nn as nn

from app.config import MODEL_DIR
from app.pipeline.compact import (
    CompactEmbedder,
    CompactMaskedLM,
    Int8SharedEmbedding,
    Int8SharedLMDecoder,
    compact_models_ready,
    load_compact_embedder,
    load_compact_masked_lm,
)
from app.pipeline.prune import (
    _quantize_non_embedding_state_dict,
    prune_tokenizer_json,
    quantize_embedding_int8,
    select_kept_token_ids,
)


class TestVocabSelection:
    def test_unigram_keeps_specials_corpus_and_4lang(self):
        tj = {
            "model": {
                "type": "Unigram",
                "unk_id": 3,
                "vocab": [
                    ["<s>", 0.0],
                    ["<pad>", 0.0],
                    ["</s>", 0.0],
                    ["<unk>", 0.0],
                    ["▁heaven", -3.0],
                    ["▁небо", -3.5],
                    ["▁pământul", -4.0],
                    ["▁taivas", -4.1],
                    ["▁東京", -5.0],  # CJK: pruned
                    ["▁الله", -5.1],  # Arabic: pruned
                    ["▁weird_corpus_tok", -9.0],  # kept via corpus_token_ids
                    ["<mask>", 0.0],
                ],
            },
            "added_tokens": [
                {"id": 0, "content": "<s>", "special": True},
                {"id": 3, "content": "<unk>", "special": True},
                {"id": 11, "content": "<mask>", "special": True},
            ],
        }
        kept = select_kept_token_ids(tj, corpus_token_ids={10})
        kept_pieces = [tj["model"]["vocab"][i][0] for i in kept]
        assert "<s>" in kept_pieces
        assert "<unk>" in kept_pieces
        assert "<mask>" in kept_pieces
        assert "▁heaven" in kept_pieces
        assert "▁небо" in kept_pieces
        assert "▁pământul" in kept_pieces
        assert "▁taivas" in kept_pieces
        assert "▁weird_corpus_tok" in kept_pieces
        assert "▁東京" not in kept_pieces
        assert "▁الله" not in kept_pieces

    def test_wordpiece_keeps_subwords_and_chars(self):
        tj = {
            "model": {
                "type": "WordPiece",
                "unk_id": 1,
                "vocab": {
                    "[PAD]": 0,
                    "[UNK]": 1,
                    "[CLS]": 2,
                    "[SEP]": 3,
                    "[MASK]": 4,
                    "heaven": 5,
                    "##ly": 6,
                    "a": 7,
                    "##b": 8,
                    "東京": 9,
                },
            },
            "added_tokens": [
                {"id": 1, "content": "[UNK]", "special": True},
                {"id": 4, "content": "[MASK]", "special": True},
            ],
        }
        kept = select_kept_token_ids(tj, corpus_token_ids=set())
        inv = {v: k for k, v in tj["model"]["vocab"].items()}
        kept_pieces = {inv[i] for i in kept}
        assert {"[PAD]", "[UNK]", "[CLS]", "[SEP]", "[MASK]", "heaven", "##ly", "a", "##b"} <= kept_pieces
        assert "東京" not in kept_pieces


class TestPruneTokenizerJson:
    def test_remaps_unk_and_mask_ids(self, tmp_path: Path):
        src = tmp_path / "src"
        dst = tmp_path / "dst"
        src.mkdir()

        tj = {
            "version": "1.0",
            "model": {
                "type": "Unigram",
                "unk_id": 3,
                "vocab": [
                    ["<s>", 0.0],
                    ["<pad>", 0.0],
                    ["</s>", 0.0],
                    ["<unk>", 0.0],
                    ["▁東京", -5.0],  # pruned
                    ["▁light", -3.0],
                    ["<mask>", 0.0],
                ],
            },
            "added_tokens": [
                {"id": 0, "content": "<s>", "special": True},
                {"id": 1, "content": "<pad>", "special": True},
                {"id": 2, "content": "</s>", "special": True},
                {"id": 3, "content": "<unk>", "special": True},
                {"id": 6, "content": "<mask>", "special": True},
            ],
        }
        src_tj = src / "tokenizer.json"
        src_tj.write_text(json.dumps(tj), encoding="utf-8")

        old_to_new = prune_tokenizer_json(src_tj, dst, kept_ids=[0, 1, 2, 3, 5, 6])
        assert old_to_new[6] == 5

        out_tj = json.loads((dst / "tokenizer.json").read_text(encoding="utf-8"))
        assert len(out_tj["model"]["vocab"]) == 6
        assert out_tj["model"]["unk_id"] == 3
        mask_entry = next(a for a in out_tj["added_tokens"] if a["content"] == "<mask>")
        assert mask_entry["id"] == 5
        assert (dst / "tokenizer_config.json").is_file()
        assert (dst / "special_tokens_map.json").is_file()


class TestInt8SharedModules:
    def test_quantize_and_shared_embedding_decoder(self):
        torch.manual_seed(0)
        weight = torch.randn(10, 16)
        bias = torch.randn(10)
        weight_q, scale = quantize_embedding_int8(weight)

        assert weight_q.dtype == torch.int8
        assert scale.dtype == torch.float32
        assert weight_q.shape == (10, 16)
        assert scale.shape == (10,)

        emb = Int8SharedEmbedding(weight_q, scale, padding_idx=1)
        dec = Int8SharedLMDecoder(weight_q, scale, bias=bias, chunk_size=3)

        # Shared underlying storage
        assert emb.weight_q is dec.weight_q
        assert emb.scale is dec.scale

        ids = torch.tensor([[0, 1, 5]])
        out_emb = emb(ids)
        assert torch.all(out_emb[0, 1] == 0.0)
        assert torch.allclose(out_emb[0, 2], weight[5], atol=0.05)

        h = torch.randn(2, 16)
        expected_logits = h @ weight.t() + bias
        actual_logits = dec(h)
        assert actual_logits.shape == (2, 10)
        assert torch.allclose(actual_logits, expected_logits, atol=0.15)


class TestCompactLoadersSynthetic:
    def test_compact_models_ready_checks_required_files(self, tmp_path: Path):
        assert compact_models_ready(tmp_path) is False
        for sub in ("xlm-roberta-base", "minilm"):
            d = tmp_path / sub
            d.mkdir(parents=True)
            for fname in (
                "compact_meta.json",
                "config.json",
                "tokenizer.json",
                "embeddings_int8.safetensors",
                "model_int8.safetensors",
            ):
                (d / fname).write_text("x", encoding="utf-8")
        assert compact_models_ready(tmp_path) is True

    def test_synthetic_masked_lm_and_embedder_roundtrip(self, tmp_path: Path):
        from safetensors.torch import save_file
        from tokenizers import Tokenizer
        from tokenizers.models import WordLevel
        from tokenizers.pre_tokenizers import Whitespace
        from transformers import BertConfig, BertModel, XLMRobertaConfig, XLMRobertaForMaskedLM

        # Build a tiny WordLevel tokenizer.json compatible with AutoTokenizer
        vocab = {"<s>": 0, "<pad>": 1, "</s>": 2, "<unk>": 3, "hello": 4, "world": 5, "<mask>": 6}
        tok = Tokenizer(WordLevel(vocab=vocab, unk_token="<unk>"))
        tok.pre_tokenizer = Whitespace()
        tok_cfg = {
            "model_max_length": 32,
            "bos_token": "<s>",
            "eos_token": "</s>",
            "unk_token": "<unk>",
            "pad_token": "<pad>",
            "mask_token": "<mask>",
            "tokenizer_class": "PreTrainedTokenizerFast",
        }

        # 1. Tiny CompactMaskedLM
        mlm_dir = tmp_path / "xlm-roberta-base"
        mlm_dir.mkdir()
        tok.save(str(mlm_dir / "tokenizer.json"))
        (mlm_dir / "tokenizer_config.json").write_text(json.dumps(tok_cfg), encoding="utf-8")

        mlm_cfg = XLMRobertaConfig(
            vocab_size=7,
            hidden_size=16,
            num_hidden_layers=1,
            num_attention_heads=2,
            intermediate_size=32,
            max_position_embeddings=34,
            pad_token_id=1,
        )
        mlm_cfg.save_pretrained(mlm_dir)
        mlm_full = XLMRobertaForMaskedLM(mlm_cfg).eval()
        wq, sc = quantize_embedding_int8(mlm_full.roberta.embeddings.word_embeddings.weight)
        save_file(
            {"weight_q": wq, "scale": sc, "lm_head_bias": mlm_full.lm_head.bias.detach().clone()},
            str(mlm_dir / "embeddings_int8.safetensors"),
        )
        sd_mlm = _quantize_non_embedding_state_dict(
            mlm_full,
            skip_prefixes=(
                "roberta.embeddings.word_embeddings",
                "lm_head.decoder",
                "lm_head.bias",
            ),
        )
        save_file(sd_mlm, str(mlm_dir / "model_int8.safetensors"))
        (mlm_dir / "compact_meta.json").write_text(
            json.dumps({"format_version": 2, "padding_idx": 1}),
            encoding="utf-8",
        )

        # 2. Tiny CompactEmbedder
        emb_dir = tmp_path / "minilm"
        emb_dir.mkdir()
        tok.save(str(emb_dir / "tokenizer.json"))
        (emb_dir / "tokenizer_config.json").write_text(json.dumps(tok_cfg), encoding="utf-8")

        emb_cfg = BertConfig(
            vocab_size=7,
            hidden_size=16,
            num_hidden_layers=1,
            num_attention_heads=2,
            intermediate_size=32,
            max_position_embeddings=34,
            pad_token_id=1,
        )
        emb_cfg.save_pretrained(emb_dir)
        emb_full = BertModel(emb_cfg).eval()
        wq2, sc2 = quantize_embedding_int8(emb_full.embeddings.word_embeddings.weight)
        save_file({"weight_q": wq2, "scale": sc2}, str(emb_dir / "embeddings_int8.safetensors"))
        sd_emb = _quantize_non_embedding_state_dict(
            emb_full,
            skip_prefixes=("embeddings.word_embeddings",),
        )
        save_file(sd_emb, str(emb_dir / "model_int8.safetensors"))
        (emb_dir / "compact_meta.json").write_text(
            json.dumps({"format_version": 2, "padding_idx": 1}),
            encoding="utf-8",
        )

        assert compact_models_ready(tmp_path) is True

        c_mlm_tok, c_mlm = load_compact_masked_lm(tmp_path)
        assert isinstance(c_mlm, CompactMaskedLM)
        assert all(p.device.type == "cpu" for p in c_mlm.parameters())
        assert all(b.device.type == "cpu" for b in c_mlm.buffers())

        enc = c_mlm_tok("hello <mask> world", return_tensors="pt")
        pos = int((enc["input_ids"] == c_mlm_tok.mask_token_id).nonzero(as_tuple=False)[0][1])
        with torch.inference_mode():
            logits_pos = c_mlm.logits_at_position(enc["input_ids"], enc["attention_mask"], pos)
            logits_full = c_mlm(enc["input_ids"], enc["attention_mask"]).logits[:, pos, :]
        assert logits_pos.shape == (1, 7)
        assert torch.allclose(logits_pos, logits_full, atol=1e-4)

        # Batched logits_at_positions with different mask positions per item
        batch_enc = c_mlm_tok(
            ["hello <mask> world", "<mask> hello world"],
            padding=True,
            return_tensors="pt",
        )
        positions = torch.tensor(
            [
                int((batch_enc["input_ids"][0] == c_mlm_tok.mask_token_id).nonzero(as_tuple=False)[0]),
                int((batch_enc["input_ids"][1] == c_mlm_tok.mask_token_id).nonzero(as_tuple=False)[0]),
            ],
            dtype=torch.long,
        )
        with torch.inference_mode():
            logits_batch = c_mlm.logits_at_positions(
                batch_enc["input_ids"], batch_enc["attention_mask"], positions
            )
            full_batch = c_mlm(batch_enc["input_ids"], batch_enc["attention_mask"]).logits
            expected_batch = full_batch[torch.arange(2), positions, :]
        assert logits_batch.shape == (2, 7)
        assert torch.allclose(logits_batch, expected_batch, atol=1e-4)

        c_emb_tok, c_emb = load_compact_embedder(tmp_path)
        assert isinstance(c_emb, CompactEmbedder)
        enc2 = c_emb_tok("hello world", return_tensors="pt")
        with torch.inference_mode():
            out = c_emb(enc2["input_ids"], enc2["attention_mask"])
        assert out.last_hidden_state.shape == (1, enc2["input_ids"].shape[1], 16)


@pytest.mark.skipif(
    not compact_models_ready(MODEL_DIR / "compact"),
    reason="Compact models not yet built under data/models/compact",
)
class TestBuiltCompactModels:
    def test_real_compact_models_load_and_infer(self):
        compact_dir = MODEL_DIR / "compact"
        mlm_tok, mlm = load_compact_masked_lm(compact_dir)
        enc = mlm_tok("In the beginning God created the <mask> and the earth.", return_tensors="pt")
        pos = int((enc["input_ids"] == mlm_tok.mask_token_id).nonzero(as_tuple=False)[0][1])
        with torch.inference_mode():
            logits = mlm.logits_at_position(enc["input_ids"], enc["attention_mask"], pos)[0]
        top_tokens = [mlm_tok.convert_ids_to_tokens(i) for i in torch.topk(logits, k=5).indices.tolist()]
        assert len(top_tokens) == 5

        emb_tok, emb = load_compact_embedder(compact_dir)
        enc2 = emb_tok(["heaven", "sky"], padding=True, return_tensors="pt")
        with torch.inference_mode():
            out = emb(enc2["input_ids"], enc2["attention_mask"])
        assert out.last_hidden_state.shape[0] == 2
        assert out.last_hidden_state.shape[2] == 384
