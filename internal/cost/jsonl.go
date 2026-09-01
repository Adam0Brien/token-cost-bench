package cost

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

// BatchResult aggregates the cost of multiple requests.
type BatchResult struct {
	Estimates []Estimate
	TotalUSD  float64
}

// jsonlRecord is the expected shape of each JSON Lines object.
type jsonlRecord struct {
	Model        *string `json:"model"`
	InputTokens  *int    `json:"input_tokens"`
	OutputTokens *int    `json:"output_tokens"`
}

// EstimateCostFromJSONL reads JSON Lines from r, computes per-line costs via
// EstimateCost, and returns the aggregated result. Blank lines are skipped.
// Any parse or validation error includes the 1-based line number.
func EstimateCostFromJSONL(r io.Reader) (BatchResult, error) {
	scanner := bufio.NewScanner(r)
	var result BatchResult
	lineNum := 0

	for scanner.Scan() {
		lineNum++
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		var raw json.RawMessage
		if err := json.Unmarshal([]byte(line), &raw); err != nil {
			return BatchResult{}, fmt.Errorf("line %d: invalid JSON: %w", lineNum, err)
		}

		var rec jsonlRecord
		if err := json.Unmarshal(raw, &rec); err != nil {
			return BatchResult{}, fmt.Errorf("line %d: %w", lineNum, err)
		}

		if rec.Model == nil {
			return BatchResult{}, fmt.Errorf("line %d: missing required field \"model\"", lineNum)
		}
		if rec.InputTokens == nil {
			return BatchResult{}, fmt.Errorf("line %d: missing required field \"input_tokens\"", lineNum)
		}
		if rec.OutputTokens == nil {
			return BatchResult{}, fmt.Errorf("line %d: missing required field \"output_tokens\"", lineNum)
		}

		est, err := EstimateCost(*rec.Model, *rec.InputTokens, *rec.OutputTokens)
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
