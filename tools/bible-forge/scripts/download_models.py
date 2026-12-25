"""Download the Hugging Face models into the project-local cache.

Run once (needs network); afterwards everything works fully offline.
"""

from __future__ import annotations

import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent.parent))

from app.config import MASK_LM_MODEL, SIMILARITY_MODEL, apply_hf_env  # noqa: E402


def main() -> int:
    apply_hf_env()
    from transformers import AutoModelForMaskedLM, AutoTokenizer

    print(f"[models] downloading {MASK_LM_MODEL} ...")
    AutoTokenizer.from_pretrained(MASK_LM_MODEL)
    AutoModelForMaskedLM.from_pretrained(MASK_LM_MODEL)

    print(f"[models] downloading {SIMILARITY_MODEL} ...")
    from transformers import AutoModel

    AutoTokenizer.from_pretrained(SIMILARITY_MODEL)

    AutoModel.from_pretrained(SIMILARITY_MODEL)

    print("[models] done — models are cached under data/models/")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
