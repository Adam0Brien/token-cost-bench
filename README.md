# token-cost-bench

Small Go CLI used to benchmark the Rehor / HCC AI bot. It estimates USD cost for a
single LLM request from input/output token counts.

Prices in `internal/cost` are **illustrative** (USD per 1M tokens), not live vendor rates.

## Usage

```bash
make build
./bin/tokencost --model gpt-4o --input-tokens 1200 --output-tokens 400
```

### Output format

Use `--format` to choose the output format:

| Value   | Description                            |
|---------|----------------------------------------|
| `table` | Human-readable key-value pairs (default) |
| `csv`   | CSV with headers, suitable for piping    |

```bash
# default table output
./bin/tokencost --model gpt-4o --input-tokens 1200 --output-tokens 400

# CSV output
./bin/tokencost --model gpt-4o --input-tokens 1200 --output-tokens 400 --format csv
```

CSV columns: `model,input_price,output_price,input_tokens,output_tokens,total_cost`.

Known models: `gpt-4o`, `claude-sonnet-4`, `gemini-2.5-flash`.

## Develop

```bash
make test
make build
```
