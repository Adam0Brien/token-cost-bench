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

### Custom pricing file

Supply a JSON file to override built-in prices or add new models:

```bash
./bin/tokencost --pricing-file prices.json --model my-model --input-tokens 1000 --output-tokens 500
```

The file maps model names to per-million-token prices:

```json
{
  "gpt-4o": {
    "input_per_million": 2.50,
    "output_per_million": 10.00
  },
  "my-model": {
    "input_per_million": 1.00,
    "output_per_million": 5.00
  }
}
```

- Models in the file **override** built-in prices for the same name.
- New model names are **added** to the catalog.
- Built-in prices are retained for any model not listed in the file.
- When no `--pricing-file` is given, behaviour is unchanged.

## Develop

```bash
make test
make build
```
