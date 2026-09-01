package cost

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

// BatchResult holds the results of processing multiple cost estimates.
type BatchResult struct {
	Estimates []Estimate
	Errors    []LineError
	TotalUSD  float64
}

// LineError records a per-line parsing or validation failure.
type LineError struct {
	Line int
	Err  error
}

// jsonRecord is used for JSON decoding with pointer fields so we can
// distinguish missing/null from zero.
type jsonRecord struct {
	Model        *string `json:"model"`
	InputTokens  *int    `json:"input_tokens"`
	OutputTokens *int    `json:"output_tokens"`
}

// EstimateCostFromJSONL reads JSON Lines from r, calculates the cost of each
// valid line reusing EstimateCost, and returns aggregated results. Blank lines
// are silently skipped. Malformed or invalid lines are collected in
// BatchResult.Errors rather than aborting the whole file.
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

		// First pass: decode into raw map to check for required fields.
		var raw map[string]json.RawMessage
		if err := json.Unmarshal([]byte(line), &raw); err != nil {
			result.Errors = append(result.Errors, LineError{
				Line: lineNum,
				Err:  fmt.Errorf("invalid JSON: %w", err),
			})
			continue
		}

		// Check required fields exist in the raw map.
		for _, field := range []string{"model", "input_tokens", "output_tokens"} {
			if _, ok := raw[field]; !ok {
				result.Errors = append(result.Errors, LineError{
					Line: lineNum,
					Err:  fmt.Errorf("missing required field %q", field),
				})
				break
			}
		}
		// If we added an error for this line, skip to next.
		if len(result.Errors) > 0 && result.Errors[len(result.Errors)-1].Line == lineNum {
			continue
		}

		// Second pass: decode into typed struct with pointers.
		var rec jsonRecord
		if err := json.Unmarshal([]byte(line), &rec); err != nil {
			result.Errors = append(result.Errors, LineError{
				Line: lineNum,
				Err:  fmt.Errorf("decode error: %w", err),
			})
			continue
		}

		// Validate pointer fields are not null.
		if rec.Model == nil {
			result.Errors = append(result.Errors, LineError{
				Line: lineNum,
				Err:  fmt.Errorf("field %q is null", "model"),
			})
			continue
		}
		if rec.InputTokens == nil {
			result.Errors = append(result.Errors, LineError{
				Line: lineNum,
				Err:  fmt.Errorf("field %q is null", "input_tokens"),
			})
			continue
		}
		if rec.OutputTokens == nil {
			result.Errors = append(result.Errors, LineError{
				Line: lineNum,
				Err:  fmt.Errorf("field %q is null", "output_tokens"),
			})
			continue
		}

		est, err := EstimateCost(*rec.Model, *rec.InputTokens, *rec.OutputTokens)
		if err != nil {
			result.Errors = append(result.Errors, LineError{
				Line: lineNum,
				Err:  err,
			})
			continue
		}

		result.Estimates = append(result.Estimates, est)
		result.TotalUSD += est.TotalUSD
	}

	if err := scanner.Err(); err != nil {
		return result, fmt.Errorf("reading input: %w", err)
	}

	return result, nil
}
