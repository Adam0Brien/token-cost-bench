package cost

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

// BatchResult aggregates estimates for multiple requests.
type BatchResult struct {
	Estimates []Estimate
	TotalUSD  float64
}

// jsonlRecord is the expected shape of each JSONL line.
type jsonlRecord struct {
	Model        string `json:"model"`
	InputTokens  *int   `json:"input_tokens"`
	OutputTokens *int   `json:"output_tokens"`
}

// EstimateCostFromJSONL reads JSON Lines from r, computes per-line costs
// via EstimateCost, and returns an aggregated BatchResult.
//
// Blank lines are skipped. Malformed JSON, missing required fields, and
// unknown models cause an immediate error referencing the 1-based line number.
func EstimateCostFromJSONL(r io.Reader) (BatchResult, error) {
	var result BatchResult
	scanner := bufio.NewScanner(r)
	lineNum := 0

	for scanner.Scan() {
		lineNum++
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		// First pass: decode into raw map to validate fields.
		var raw map[string]json.RawMessage
		if err := json.Unmarshal([]byte(line), &raw); err != nil {
			return BatchResult{}, fmt.Errorf("line %d: invalid JSON: %w", lineNum, err)
		}

		// Check required fields exist in the raw map.
		for _, field := range []string{"model", "input_tokens", "output_tokens"} {
			if _, ok := raw[field]; !ok {
				return BatchResult{}, fmt.Errorf("line %d: missing required field %q", lineNum, field)
			}
		}

		// Second pass: decode into typed struct.
		var rec jsonlRecord
		if err := json.Unmarshal([]byte(line), &rec); err != nil {
			return BatchResult{}, fmt.Errorf("line %d: %w", lineNum, err)
		}

		if rec.InputTokens == nil {
			return BatchResult{}, fmt.Errorf("line %d: missing required field \"input_tokens\"", lineNum)
		}
		if rec.OutputTokens == nil {
			return BatchResult{}, fmt.Errorf("line %d: missing required field \"output_tokens\"", lineNum)
		}

		est, err := EstimateCost(rec.Model, *rec.InputTokens, *rec.OutputTokens)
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
