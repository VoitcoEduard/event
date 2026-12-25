# Scripture Slip — bible-forge

Offline tooling for the Scripture Slip solo Bible game. It imports public-domain
scripture corpora (English KJV, Russian Synodal, Romanian Cornilescu), uses local
masked-language models to plant subtle word swaps, and caches ready-to-serve
puzzles in SQLite. The Go backend and the Vue frontend read the exported packs;
no model inference happens during gameplay.

Everything is local-first: the corpus files, Hugging Face model cache, SQLite
database and generated packs all live under `data/` unless overridden.

## Requirements

- Python 3.11 or 3.12
- [`uv`](https://docs.astral.sh/uv/) (recommended) or `pip`
- Roughly 4 GB of disk space for the default models and corpus cache

## Setup

```bash
cd tools/bible-forge
uv sync
```

`uv sync` installs the runtime and development dependencies, including the spaCy
language models pinned as direct wheel URLs.

## Usage

The `scripture-slip` console script is the main entry point:

```bash
# Create the SQLite schema.
uv run scripture-slip init-db

# Download (if needed) and import the corpora.
uv run scripture-slip import --langs en ru ro

# Pre-generate puzzles for the cache.
uv run scripture-slip generate --count 1000 --difficulty medium

# Inspect corpus and cache statistics.
uv run scripture-slip stats
```

Useful options:

| Command | Description |
| --- | --- |
| `init-db` | Create the SQLite schema at `data/scripture_slip.db`. |
| `import` | Import verses from the cached corpus files. Use `--no-download` when the raw files are already present. |
| `generate` | Fill the puzzle cache. `--count` sets the target per language, `--difficulty` is `easy`, `medium` or `hard`, and `--subprocess` runs generation in a child process so ML memory is released on exit. |
| `prepare-models` | Prune and INT8-quantize the models into `data/models/compact/` for low-memory hosts. |
| `stats` | Print verse and puzzle counts per language. |

Generation is also available directly through the worker script:

```bash
uv run python scripts/run_worker.py --count 1000 --langs en
```

## Exporting packs

The Go backend ships precomputed data. Regenerate it from the SQLite cache:

```bash
uv run python scripts/export_packs.py
```

By default this writes canonical book metadata, gzipped Scripture Slip packs and
tokenizer golden fixtures into the `backend/` tree. Override the destinations
with `--books-out`, `--slip-out-dir` and `--golden-out`.

## Configuration

| Variable | Default | Purpose |
| --- | --- | --- |
| `SCRIPTURE_SLIP_DATA` | `./data` | Root directory for corpora, models and the database. |
| `SCRIPTURE_SLIP_DB` | `$SCRIPTURE_SLIP_DATA/scripture_slip.db` | SQLite database path. |
| `SCRIPTURE_SLIP_MODEL_MODE` | `auto` | Model variant: `auto`, `compact` or `full`. |
| `SCRIPTURE_SLIP_BATCH_SIZE` | `8` | Batch size for two-pass generation. |

## Layout

```
app/            corpus import, SQLite access, tokenization and generation pipeline
scripts/        import, generation, model preparation, benchmarking and pack export
tests/          pytest suite (uses a throw-away SQLite database)
data/           corpus cache, model cache and the generated database
```

## Tests

```bash
uv run pytest
```

The suite writes to a temporary database, so it never touches `data/scripture_slip.db`.
