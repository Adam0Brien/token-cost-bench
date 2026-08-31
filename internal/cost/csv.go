package cost

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// BatchResult aggregates cost estimates for multiple requests.
type BatchResult struct {
	Estimates []Estimate
	TotalUSD  float64
}

// EstimateCostFromCSV reads a CSV with columns model, input_tokens,
// output_tokens and returns a BatchResult. The first row must be a header.
// Extra columns are ignored. Malformed rows and unknown models produce errors.
func EstimateCostFromCSV(r io.Reader) (BatchResult, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1 // allow variable column count
	cr.TrimLeadingSpace = true

	header, err := cr.Read()
	if err == io.EOF {
		return BatchResult{}, fmt.Errorf("empty CSV: no header row")
	}
	if err != nil {
		return BatchResult{}, fmt.Errorf("reading CSV header: %w", err)
	}

	colIdx, err := mapColumns(header)
	if err != nil {
		return BatchResult{}, err
	}

	var result BatchResult
	line := 1 // header was line 1
	for {
		line++
		record, err := cr.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return BatchResult{}, fmt.Errorf("line %d: %w", line, err)
		}

		est, err := parseRow(record, colIdx, line)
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

// columnIndex holds the positions of required columns.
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
		return idx, fmt.Errorf("missing required CSV columns: %s", strings.Join(missing, ", "))
	}
	return idx, nil
}

func parseRow(record []string, idx columnIndex, line int) (Estimate, error) {
	maxCol := idx.model
	if idx.input > maxCol {
		maxCol = idx.input
	}
	if idx.output > maxCol {
		maxCol = idx.output
	}
	if len(record) <= maxCol {
		return Estimate{}, fmt.Errorf("line %d: not enough columns (got %d, need at least %d)", line, len(record), maxCol+1)
	}

	model := strings.TrimSpace(record[idx.model])
	if model == "" {
		return Estimate{}, fmt.Errorf("line %d: model is empty", line)
	}

	inTok, err := strconv.Atoi(strings.TrimSpace(record[idx.input]))
	if err != nil {
		return Estimate{}, fmt.Errorf("line %d: invalid input_tokens %q: %w", line, record[idx.input], err)
	}

	outTok, err := strconv.Atoi(strings.TrimSpace(record[idx.output]))
	if err != nil {
		return Estimate{}, fmt.Errorf("line %d: invalid output_tokens %q: %w", line, record[idx.output], err)
	}

	est, err := EstimateCost(model, inTok, outTok)
	if err != nil {
		return Estimate{}, fmt.Errorf("line %d: %w", line, err)
	}
	return est, nil
}
