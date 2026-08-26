package cost

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// RowError reports a problem with a specific CSV row.
type RowError struct {
	Line    int
	Message string
}

func (e RowError) Error() string {
	return fmt.Sprintf("line %d: %s", e.Line, e.Message)
}

// BatchResult holds aggregated results from a CSV batch run.
type BatchResult struct {
	Rows     []Estimate
	Errors   []RowError
	TotalUSD float64
}

// EstimateCostFromCSV reads a CSV with columns model, input_tokens,
// output_tokens. It calculates per-row costs using EstimateCost and
// aggregates the total. Malformed rows and unknown models are collected
// as errors without aborting the batch.
//
// The first row must be a header containing at least the three required
// columns (case-insensitive). Extra columns are ignored.
func EstimateCostFromCSV(r io.Reader) (BatchResult, error) {
	reader := csv.NewReader(r)
	reader.FieldsPerRecord = -1 // allow variable column counts
	reader.TrimLeadingSpace = true

	// Read header
	header, err := reader.Read()
	if err == io.EOF {
		return BatchResult{}, fmt.Errorf("empty CSV file")
	}
	if err != nil {
		return BatchResult{}, fmt.Errorf("reading CSV header: %w", err)
	}

	colIdx, err := mapColumns(header)
	if err != nil {
		return BatchResult{}, err
	}

	var result BatchResult
	lineNum := 1 // header was line 1

	for {
		lineNum++
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			result.Errors = append(result.Errors, RowError{Line: lineNum, Message: err.Error()})
			continue
		}

		est, rowErr := parseRow(record, colIdx, lineNum)
		if rowErr != nil {
			result.Errors = append(result.Errors, *rowErr)
			continue
		}

		result.Rows = append(result.Rows, est)
		result.TotalUSD += est.TotalUSD
	}

	if len(result.Rows) == 0 && len(result.Errors) == 0 {
		return result, nil // header-only file, no data rows
	}

	return result, nil
}

// columnIndex stores the positions of the required CSV columns.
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
		case "input_tokens", "input tokens":
			idx.input = i
		case "output_tokens", "output tokens":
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
	maxRequired := idx.model
	if idx.input > maxRequired {
		maxRequired = idx.input
	}
	if idx.output > maxRequired {
		maxRequired = idx.output
	}

	if len(record) <= maxRequired {
		return Estimate{}, &RowError{Line: line, Message: fmt.Sprintf("expected at least %d columns, got %d", maxRequired+1, len(record))}
	}

	model := strings.TrimSpace(record[idx.model])
	if model == "" {
		return Estimate{}, &RowError{Line: line, Message: "empty model name"}
	}

	inTok, err := strconv.Atoi(strings.TrimSpace(record[idx.input]))
	if err != nil {
		return Estimate{}, &RowError{Line: line, Message: fmt.Sprintf("invalid input_tokens %q: %v", record[idx.input], err)}
	}

	outTok, err := strconv.Atoi(strings.TrimSpace(record[idx.output]))
	if err != nil {
		return Estimate{}, &RowError{Line: line, Message: fmt.Sprintf("invalid output_tokens %q: %v", record[idx.output], err)}
	}

	est, costErr := EstimateCost(model, inTok, outTok)
	if costErr != nil {
		return Estimate{}, &RowError{Line: line, Message: costErr.Error()}
	}

	return est, nil
}
