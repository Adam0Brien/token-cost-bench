package cost

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

// BatchResult holds aggregated cost estimates from a batch input.
type BatchResult struct {
	Estimates []Estimate
	TotalUSD  float64
	Errors    []LineError
}

// LineError records a per-line parsing or validation failure.
type LineError struct {
	Line  int
	Input string
	Err   error
}

func (e LineError) Error() string {
	return fmt.Sprintf("line %d: %v", e.Line, e.Err)
}

// jsonlRow is the expected shape of each JSON object in the JSONL input.
type jsonlRow struct {
	Model       *string  `json:"model"`
	InputTokens *float64 `json:"input_tokens"`
	OutputTokens *float64 `json:"output_tokens"`
}

// EstimateCostFromJSONL reads JSON Lines from r, computes per-line costs via
// EstimateCost, and returns the aggregated result. Empty and whitespace-only
// lines are silently skipped. Malformed lines and validation errors are
// collected in BatchResult.Errors; valid lines are still processed.
func EstimateCostFromJSONL(r io.Reader) BatchResult {
	scanner := bufio.NewScanner(r)
	var result BatchResult
	lineNum := 0

	for scanner.Scan() {
		lineNum++
		raw := scanner.Text()

		// Skip empty / whitespace-only lines.
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			continue
		}

		// Parse JSON.
		var row jsonlRow
		if err := json.Unmarshal([]byte(trimmed), &row); err != nil {
			result.Errors = append(result.Errors, LineError{
				Line:  lineNum,
				Input: raw,
				Err:   fmt.Errorf("invalid JSON: %w", err),
			})
			continue
		}

		// Validate required fields.
		if row.Model == nil {
			result.Errors = append(result.Errors, LineError{
				Line:  lineNum,
				Input: raw,
				Err:   fmt.Errorf("missing required field \"model\""),
			})
			continue
		}
		if row.InputTokens == nil {
			result.Errors = append(result.Errors, LineError{
				Line:  lineNum,
				Input: raw,
				Err:   fmt.Errorf("missing required field \"input_tokens\""),
			})
			continue
		}
		if row.OutputTokens == nil {
			result.Errors = append(result.Errors, LineError{
				Line:  lineNum,
				Input: raw,
				Err:   fmt.Errorf("missing required field \"output_tokens\""),
			})
			continue
		}

		// Validate token counts are non-negative integers.
		inTok := *row.InputTokens
		outTok := *row.OutputTokens
		if inTok != float64(int(inTok)) || inTok < 0 {
			result.Errors = append(result.Errors, LineError{
				Line:  lineNum,
				Input: raw,
				Err:   fmt.Errorf("invalid input_tokens: must be a non-negative integer"),
			})
			continue
		}
		if outTok != float64(int(outTok)) || outTok < 0 {
			result.Errors = append(result.Errors, LineError{
				Line:  lineNum,
				Input: raw,
				Err:   fmt.Errorf("invalid output_tokens: must be a non-negative integer"),
			})
			continue
		}

		est, err := EstimateCost(*row.Model, int(inTok), int(outTok))
		if err != nil {
			result.Errors = append(result.Errors, LineError{
				Line:  lineNum,
				Input: raw,
				Err:   err,
			})
			continue
		}

		result.Estimates = append(result.Estimates, est)
		result.TotalUSD += est.TotalUSD
	}

	return result
}
