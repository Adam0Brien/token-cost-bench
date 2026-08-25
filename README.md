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

You can override or extend the built-in prices by supplying a JSON pricing file
with the `--pricing-file` flag:

```bash
./bin/tokencost --pricing-file prices.json --model my-model --input-tokens 1000 --output-tokens 500
```

The file must contain a JSON object mapping model names to per-million-token
prices:

```json
{
  "my-model": {
    "input_per_million": 1.00,
    "output_per_million": 3.50
  },
  "gpt-4o": {
    "input_per_million": 2.50,
    "output_per_million": 10.00
  }
}
```

Models in the file override any built-in price with the same name. Models not in
the file keep their built-in price. When no `--pricing-file` is supplied, the
CLI uses the compiled-in defaults.

## Develop

```bash
make test
make build
```
