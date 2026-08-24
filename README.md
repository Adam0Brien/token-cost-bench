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

## Custom pricing file

Supply a JSON file to override built-in prices or add new models:

```bash
./bin/tokencost --pricing-file prices.json --model llama-3 --input-tokens 500 --output-tokens 200
```

The file is a JSON object mapping model names to per-million-token prices:

```json
{
  "gpt-4o": {
    "input_per_million": 2.50,
    "output_per_million": 10.00
  },
  "llama-3": {
    "input_per_million": 0.10,
    "output_per_million": 0.30
  }
}
```

- Models in the file override built-in prices for the same name.
- New models are added to the catalog.
- Built-in models not listed in the file keep their default prices.
- When no `--pricing-file` is supplied, built-in defaults are used (existing behaviour).
- Prices must be `>= 0`. Invalid files produce a descriptive error.

## Develop

```bash
make test
make build
```
