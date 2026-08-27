package cost

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// BatchResult holds the results of processing multiple cost estimates.
type BatchResult struct {
	Estimates []Estimate
	TotalUSD  float64
}

// EstimateCostFromCSV reads a CSV with columns model, input_tokens, output_tokens
// and returns an aggregated BatchResult. The first row must be a header.
func EstimateCostFromCSV(r io.Reader) (BatchResult, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1 // allow variable field count; we validate manually
	cr.TrimLeadingSpace = true

	header, err := cr.Read()
	if err == io.EOF {
		return BatchResult{}, fmt.Errorf("empty CSV file")
	}
	if err != nil {
		return BatchResult{}, fmt.Errorf("reading CSV header: %w", err)
	}

	colIdx, err := parseHeader(header)
	if err != nil {
		return BatchResult{}, err
	}

	var result BatchResult
	row := 1 // 1-indexed; header is row 1
	for {
		row++
		record, err := cr.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return BatchResult{}, fmt.Errorf("row %d: %w", row, err)
		}

		est, err := parseRow(record, colIdx, row)
		if err != nil {
			return BatchResult{}, err
		}

		result.Estimates = append(result.Estimates, est)
		result.TotalUSD += est.TotalUSD
	}

	if len(result.Estimates) == 0 {
		return BatchResult{}, fmt.Errorf("CSV contains no data rows")
	}

	return result, nil
}

// columnIndex maps required column names to their positions.
type columnIndex struct {
	model  int
	input  int
	output int
}

func parseHeader(fields []string) (columnIndex, error) {
	idx := columnIndex{model: -1, input: -1, output: -1}
	for i, f := range fields {
		switch strings.ToLower(strings.TrimSpace(f)) {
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
		return columnIndex{}, fmt.Errorf("CSV missing required columns: %s", strings.Join(missing, ", "))
	}
	return idx, nil
}

func parseRow(record []string, idx columnIndex, row int) (Estimate, error) {
	maxCol := idx.model
	if idx.input > maxCol {
		maxCol = idx.input
	}
	if idx.output > maxCol {
		maxCol = idx.output
	}
	if len(record) <= maxCol {
		return Estimate{}, fmt.Errorf("row %d: expected at least %d columns, got %d", row, maxCol+1, len(record))
	}

	model := strings.TrimSpace(record[idx.model])
	if model == "" {
		return Estimate{}, fmt.Errorf("row %d: model is empty", row)
	}

	inTok, err := strconv.Atoi(strings.TrimSpace(record[idx.input]))
	if err != nil {
		return Estimate{}, fmt.Errorf("row %d: invalid input_tokens %q: %w", row, record[idx.input], err)
	}

	outTok, err := strconv.Atoi(strings.TrimSpace(record[idx.output]))
	if err != nil {
		return Estimate{}, fmt.Errorf("row %d: invalid output_tokens %q: %w", row, record[idx.output], err)
	}

	est, err := EstimateCost(model, inTok, outTok)
	if err != nil {
		return Estimate{}, fmt.Errorf("row %d: %w", row, err)
	}
	return est, nil
}
