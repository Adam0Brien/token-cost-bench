package cost

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

// BatchResult aggregates cost estimates from multiple requests.
type BatchResult struct {
	Estimates []Estimate
	TotalUSD  float64
}

// jsonlRow is the expected shape of each JSON object in the JSONL input.
type jsonlRow struct {
	Model        string  `json:"model"`
	InputTokens  *int    `json:"input_tokens"`
	OutputTokens *int    `json:"output_tokens"`

	// raw holds the decoded map so we can detect unexpected types
	// without rejecting extra fields.
}

// EstimateCostFromJSONL reads a JSONL stream and returns aggregated cost
// estimates. Each non-empty line must be a JSON object with "model",
// "input_tokens", and "output_tokens" fields. Blank / whitespace-only
// lines are silently skipped.
//
// The function reuses EstimateCost for every valid row so that pricing
// logic is never duplicated.
func EstimateCostFromJSONL(r io.Reader) (BatchResult, error) {
	scanner := bufio.NewScanner(r)
	var result BatchResult
	lineNum := 0

	for scanner.Scan() {
		lineNum++
		line := scanner.Text()

		// Skip blank / whitespace-only lines.
		if strings.TrimSpace(line) == "" {
			continue
		}

		// First pass: decode into a raw map to validate types.
		var raw map[string]json.RawMessage
		if err := json.Unmarshal([]byte(line), &raw); err != nil {
			return BatchResult{}, fmt.Errorf("line %d: invalid JSON: %w", lineNum, err)
		}

		// Require model, input_tokens, output_tokens.
		if _, ok := raw["model"]; !ok {
			return BatchResult{}, fmt.Errorf("line %d: missing required field \"model\"", lineNum)
		}
		if _, ok := raw["input_tokens"]; !ok {
			return BatchResult{}, fmt.Errorf("line %d: missing required field \"input_tokens\"", lineNum)
		}
		if _, ok := raw["output_tokens"]; !ok {
			return BatchResult{}, fmt.Errorf("line %d: missing required field \"output_tokens\"", lineNum)
		}

		// Second pass: decode into the typed struct.
		var row jsonlRow
		dec := json.NewDecoder(strings.NewReader(line))
		dec.DisallowUnknownFields() // we actually want extra fields to pass through
		// Use standard Unmarshal instead — extra fields are fine.
		if err := json.Unmarshal([]byte(line), &row); err != nil {
			return BatchResult{}, fmt.Errorf("line %d: %w", lineNum, err)
		}

		// Validate that input_tokens and output_tokens decoded as numbers.
		// json.Unmarshal will fail for non-numeric types on *int, but
		// null would leave the pointer nil.
		if row.InputTokens == nil {
			return BatchResult{}, fmt.Errorf("line %d: missing required field \"input_tokens\"", lineNum)
		}
		if row.OutputTokens == nil {
			return BatchResult{}, fmt.Errorf("line %d: missing required field \"output_tokens\"", lineNum)
		}

		est, err := EstimateCost(row.Model, *row.InputTokens, *row.OutputTokens)
		if err != nil {
			return BatchResult{}, fmt.Errorf("line %d: %w", lineNum, err)
		}

		result.Estimates = append(result.Estimates, est)
		result.TotalUSD += est.TotalUSD
	}

	if err := scanner.Err(); err != nil {
		return BatchResult{}, fmt.Errorf("reading input: %w", err)
	}

	return result, nil
}
