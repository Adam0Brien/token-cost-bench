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

You can override or extend the built-in model prices by supplying a JSON file
with `--pricing-file`:

```bash
./bin/tokencost --pricing-file prices.json --model llama-3 --input-tokens 500 --output-tokens 200
```

The JSON schema is a map of model name to per-million-token prices:

```json
{
  "llama-3": {
    "input_per_million": 0.10,
    "output_per_million": 0.30
  },
  "gpt-4o": {
    "input_per_million": 3.00,
    "output_per_million": 12.00
  }
}
```

- Entries in the file **override** any built-in price for the same model key.
- New model names are **added** to the catalog.
- Model names are case-insensitive (stored lowercase).
- Prices must be `>= 0`. Invalid files are rejected with an error.
- When no `--pricing-file` is supplied, the built-in defaults are used (unchanged behaviour).

## Develop

```bash
make test
make build
```
