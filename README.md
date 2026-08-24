# token-cost-bench

Small Go CLI used to benchmark the Rehor / HCC AI bot. It estimates USD cost for a
single LLM request from input/output token counts.

Prices in `internal/cost` are **illustrative** (USD per 1M tokens), not live vendor rates.

## Usage

```bash
make build
./bin/tokencost --model gpt-4o --input-tokens 1200 --output-tokens 400
```

Known models: `gpt-4o`, `claude-sonnet-4`, `gemini-2.5-flash`.

### Flags

| Flag | Default | Description |
|------|---------|-------------|
| `--model` | `gpt-4o` | Model ID to estimate (ignored when `--compare` is set) |
| `--input-tokens` | `0` | Input token count |
| `--output-tokens` | `0` | Output token count |
| `--format` | `text` | Output format: `text` or `json` |
| `--compare` | `false` | Estimate cost for all known models, sorted by `total_usd` ascending |

### Compare all models

```bash
./bin/tokencost --compare --input-tokens 1000000 --output-tokens 500000 --format json
```

## Develop

```bash
make test
make build
```
