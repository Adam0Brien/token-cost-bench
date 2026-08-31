package cost

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// RowError records a per-row parsing or validation failure.
type RowError struct {
	Line    int
	Message string
}

func (e RowError) Error() string {
	return fmt.Sprintf("line %d: %s", e.Line, e.Message)
}

// BatchResult aggregates cost estimates from a CSV input.
type BatchResult struct {
	Estimates []Estimate
	TotalUSD  float64
	Errors    []RowError
}

// EstimateCostFromCSV reads CSV rows with columns model, input_tokens, and
// output_tokens (in any order), computes costs using EstimateCost, and returns
// an aggregated BatchResult. Malformed or invalid rows are collected as Errors
// rather than aborting the entire batch.
func EstimateCostFromCSV(r io.Reader) (BatchResult, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1 // allow variable column counts
	cr.TrimLeadingSpace = true

	header, err := cr.Read()
	if err == io.EOF {
		return BatchResult{}, fmt.Errorf("empty CSV: no header row")
	}
	if err != nil {
		return BatchResult{}, fmt.Errorf("reading CSV header: %w", err)
	}

	modelIdx, inIdx, outIdx, colErr := resolveColumns(header)
	if colErr != nil {
		return BatchResult{}, colErr
	}

	var result BatchResult
	lineNum := 1 // header was line 1

	for {
		lineNum++
		record, err := cr.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			result.Errors = append(result.Errors, RowError{Line: lineNum, Message: err.Error()})
			continue
		}

		est, rowErr := parseRow(record, modelIdx, inIdx, outIdx, lineNum)
		if rowErr != nil {
			result.Errors = append(result.Errors, *rowErr)
			continue
		}

		result.Estimates = append(result.Estimates, est)
		result.TotalUSD += est.TotalUSD
	}

	return result, nil
}

// resolveColumns maps required column names to their indices in the header.
func resolveColumns(header []string) (modelIdx, inIdx, outIdx int, err error) {
	modelIdx, inIdx, outIdx = -1, -1, -1
	for i, col := range header {
		switch strings.ToLower(strings.TrimSpace(col)) {
		case "model":
			modelIdx = i
		case "input_tokens":
			inIdx = i
		case "output_tokens":
			outIdx = i
		}
	}

	var missing []string
	if modelIdx == -1 {
		missing = append(missing, "model")
	}
	if inIdx == -1 {
		missing = append(missing, "input_tokens")
	}
	if outIdx == -1 {
		missing = append(missing, "output_tokens")
	}
	if len(missing) > 0 {
		return 0, 0, 0, fmt.Errorf("CSV missing required column(s): %s", strings.Join(missing, ", "))
	}
	return modelIdx, inIdx, outIdx, nil
}

// parseRow extracts values from a single CSV record and delegates to EstimateCost.
func parseRow(record []string, modelIdx, inIdx, outIdx, lineNum int) (Estimate, *RowError) {
	maxIdx := modelIdx
	if inIdx > maxIdx {
		maxIdx = inIdx
	}
	if outIdx > maxIdx {
		maxIdx = outIdx
	}
	if len(record) <= maxIdx {
		return Estimate{}, &RowError{Line: lineNum, Message: "row has too few columns"}
	}

	model := strings.TrimSpace(record[modelIdx])
	if model == "" {
		return Estimate{}, &RowError{Line: lineNum, Message: "model is empty"}
	}

	inTok, err := strconv.Atoi(strings.TrimSpace(record[inIdx]))
	if err != nil {
		return Estimate{}, &RowError{Line: lineNum, Message: fmt.Sprintf("invalid input_tokens: %v", err)}
	}

	outTok, err := strconv.Atoi(strings.TrimSpace(record[outIdx]))
	if err != nil {
		return Estimate{}, &RowError{Line: lineNum, Message: fmt.Sprintf("invalid output_tokens: %v", err)}
	}

	est, costErr := EstimateCost(model, inTok, outTok)
	if costErr != nil {
		return Estimate{}, &RowError{Line: lineNum, Message: costErr.Error()}
	}

	return est, nil
}
