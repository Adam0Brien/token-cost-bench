package cost

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// BatchResult holds the per-row estimates and the aggregate total.
type BatchResult struct {
	Estimates []Estimate
	TotalUSD  float64
	Rows      int
	Errors    []RowError
}

// RowError describes a single invalid CSV row.
type RowError struct {
	Line    int
	Message string
}

func (e RowError) Error() string {
	return fmt.Sprintf("row %d: %s", e.Line, e.Message)
}

// EstimateFromCSV reads a CSV (with header) from r, computes per-row costs
// using EstimateCost, and returns the aggregated result.
//
// Expected header columns (case-insensitive): model, input_tokens, output_tokens.
// Extra columns are ignored. Malformed or unknown-model rows are collected in
// BatchResult.Errors; valid rows are still processed.
func EstimateFromCSV(r io.Reader) (*BatchResult, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1 // allow variable column counts
	cr.TrimLeadingSpace = true

	// --- read header ---
	header, err := cr.Read()
	if err == io.EOF {
		return nil, fmt.Errorf("empty CSV file")
	}
	if err != nil {
		return nil, fmt.Errorf("reading CSV header: %w", err)
	}

	colIdx, err := mapColumns(header)
	if err != nil {
		return nil, err
	}

	// --- read data rows ---
	result := &BatchResult{}
	lineNum := 1 // header was line 1
	for {
		lineNum++
		record, err := cr.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			result.Errors = append(result.Errors, RowError{Line: lineNum, Message: fmt.Sprintf("parse error: %v", err)})
			continue
		}

		est, rowErr := parseRow(record, colIdx, lineNum)
		if rowErr != nil {
			result.Errors = append(result.Errors, *rowErr)
			continue
		}
		result.Estimates = append(result.Estimates, est)
		result.TotalUSD += est.TotalUSD
		result.Rows++
	}

	if result.Rows == 0 && len(result.Errors) == 0 {
		return nil, fmt.Errorf("CSV file contains only a header row with no data")
	}

	return result, nil
}

// columnIndex stores the positions of required columns.
type columnIndex struct {
	model  int
	input  int
	output int
}

func mapColumns(header []string) (columnIndex, error) {
	idx := columnIndex{model: -1, input: -1, output: -1}
	for i, h := range header {
		switch strings.ToLower(strings.TrimSpace(h)) {
		case "model":
			idx.model = i
		case "input_tokens":
			idx.input = i
		case "output_tokens":
			idx.output = i
		}
	}
	var missing []string
	if idx.model < 0 {
		missing = append(missing, "model")
	}
	if idx.input < 0 {
		missing = append(missing, "input_tokens")
	}
	if idx.output < 0 {
		missing = append(missing, "output_tokens")
	}
	if len(missing) > 0 {
		return idx, fmt.Errorf("CSV missing required columns: %s", strings.Join(missing, ", "))
	}
	return idx, nil
}

func parseRow(record []string, idx columnIndex, line int) (Estimate, *RowError) {
	maxIdx := idx.model
	if idx.input > maxIdx {
		maxIdx = idx.input
	}
	if idx.output > maxIdx {
		maxIdx = idx.output
	}
	if len(record) <= maxIdx {
		return Estimate{}, &RowError{Line: line, Message: "missing columns"}
	}

	model := strings.TrimSpace(record[idx.model])
	if model == "" {
		return Estimate{}, &RowError{Line: line, Message: "empty model"}
	}

	inTok, err := strconv.Atoi(strings.TrimSpace(record[idx.input]))
	if err != nil {
		return Estimate{}, &RowError{Line: line, Message: fmt.Sprintf("invalid input_tokens %q", record[idx.input])}
	}

	outTok, err := strconv.Atoi(strings.TrimSpace(record[idx.output]))
	if err != nil {
		return Estimate{}, &RowError{Line: line, Message: fmt.Sprintf("invalid output_tokens %q", record[idx.output])}
	}

	est, costErr := EstimateCost(model, inTok, outTok)
	if costErr != nil {
		return Estimate{}, &RowError{Line: line, Message: costErr.Error()}
	}

	return est, nil
}
