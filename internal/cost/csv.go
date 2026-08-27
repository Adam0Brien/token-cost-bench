package cost

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// RowError describes a validation or parsing error on a specific CSV line.
type RowError struct {
	Line    int
	Message string
}

func (e RowError) Error() string {
	return fmt.Sprintf("line %d: %s", e.Line, e.Message)
}

// BatchResult holds aggregated results from CSV batch processing.
type BatchResult struct {
	Estimates []Estimate
	Errors    []RowError
	TotalUSD  float64
}

// ProcessCSV reads a CSV with columns model, input_tokens, output_tokens,
// computes the cost of every valid row using EstimateCost, and returns
// aggregated results. Malformed or invalid rows are collected as errors;
// processing continues for remaining rows.
//
// The first row is treated as a header and skipped if it matches the
// expected column names (case-insensitive). If it does not look like a
// header it is processed as data.
func ProcessCSV(r io.Reader) BatchResult {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1 // allow variable columns; we validate ourselves
	cr.TrimLeadingSpace = true

	var result BatchResult
	lineNum := 0

	for {
		record, err := cr.Read()
		if err == io.EOF {
			break
		}
		lineNum++
		if err != nil {
			result.Errors = append(result.Errors, RowError{Line: lineNum, Message: fmt.Sprintf("csv parse error: %v", err)})
			continue
		}

		// Skip header row.
		if lineNum == 1 && isHeader(record) {
			continue
		}

		if len(record) < 3 {
			result.Errors = append(result.Errors, RowError{
				Line:    lineNum,
				Message: fmt.Sprintf("expected at least 3 columns, got %d", len(record)),
			})
			continue
		}

		model := strings.TrimSpace(record[0])
		if model == "" {
			result.Errors = append(result.Errors, RowError{Line: lineNum, Message: "empty model"})
			continue
		}

		inTok, err := strconv.Atoi(strings.TrimSpace(record[1]))
		if err != nil {
			result.Errors = append(result.Errors, RowError{
				Line:    lineNum,
				Message: fmt.Sprintf("invalid input_tokens %q: %v", record[1], err),
			})
			continue
		}

		outTok, err := strconv.Atoi(strings.TrimSpace(record[2]))
		if err != nil {
			result.Errors = append(result.Errors, RowError{
				Line:    lineNum,
				Message: fmt.Sprintf("invalid output_tokens %q: %v", record[2], err),
			})
			continue
		}

		est, err := EstimateCost(model, inTok, outTok)
		if err != nil {
			result.Errors = append(result.Errors, RowError{Line: lineNum, Message: err.Error()})
			continue
		}

		result.Estimates = append(result.Estimates, est)
		result.TotalUSD += est.TotalUSD
	}

	return result
}

// isHeader returns true when the record looks like a CSV header row.
func isHeader(record []string) bool {
	if len(record) < 3 {
		return false
	}
	h0 := strings.ToLower(strings.TrimSpace(record[0]))
	h1 := strings.ToLower(strings.TrimSpace(record[1]))
	h2 := strings.ToLower(strings.TrimSpace(record[2]))
	return h0 == "model" && (h1 == "input_tokens" || h1 == "input tokens") &&
		(h2 == "output_tokens" || h2 == "output tokens")
}
