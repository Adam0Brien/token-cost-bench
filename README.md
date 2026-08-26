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

Supply `--pricing-file` to override built-in prices or add new models.
The file must be a JSON object mapping model names to price objects:

```json
{
  "gpt-4o": { "input_per_million": 3.00, "output_per_million": 12.00 },
  "my-model": { "input_per_million": 1.00, "output_per_million": 5.00 }
}
```

Entries in the file override matching built-in prices; built-in models not
mentioned in the file keep their defaults.

```bash
./bin/tokencost --pricing-file prices.json --model my-model --input-tokens 1000 --output-tokens 500
```

## Develop

```bash
make test
make build
```
