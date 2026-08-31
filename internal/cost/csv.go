package cost

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// BatchResult aggregates cost estimates from multiple CSV rows.
type BatchResult struct {
	Estimates []Estimate
	TotalUSD  float64
}

// EstimateCostFromCSV reads a CSV with columns model, input_tokens,
// output_tokens (header required) and returns aggregated cost estimates.
// It reuses EstimateCost for each row. Malformed rows and unknown models
// produce per-row errors collected in the returned error.
func EstimateCostFromCSV(r io.Reader) (BatchResult, error) {
	reader := csv.NewReader(r)
	reader.TrimLeadingSpace = true
	reader.FieldsPerRecord = -1 // allow variable columns; we validate ourselves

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
	var errs []string
	rowNum := 1 // 1-indexed, header was row 1

	for {
		rowNum++
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			errs = append(errs, fmt.Sprintf("row %d: %v", rowNum, err))
			continue
		}

		est, err := parseRow(record, colIdx, rowNum)
		if err != nil {
			errs = append(errs, err.Error())
			continue
		}
		result.Estimates = append(result.Estimates, est)
		result.TotalUSD += est.TotalUSD
	}

	if len(result.Estimates) == 0 && len(errs) > 0 {
		return BatchResult{}, fmt.Errorf("all rows failed:\n%s", strings.Join(errs, "\n"))
	}

	if len(result.Estimates) == 0 {
		return BatchResult{}, fmt.Errorf("no data rows in CSV")
	}

	if len(errs) > 0 {
		return result, fmt.Errorf("%d row(s) had errors:\n%s", len(errs), strings.Join(errs, "\n"))
	}

	return result, nil
}

// columnIndex maps required column names to their positions.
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

func parseRow(record []string, idx columnIndex, rowNum int) (Estimate, error) {
	maxNeeded := idx.model
	if idx.input > maxNeeded {
		maxNeeded = idx.input
	}
	if idx.output > maxNeeded {
		maxNeeded = idx.output
	}
	if len(record) <= maxNeeded {
		return Estimate{}, fmt.Errorf("row %d: not enough columns (got %d, need at least %d)", rowNum, len(record), maxNeeded+1)
	}

	model := strings.TrimSpace(record[idx.model])
	if model == "" {
		return Estimate{}, fmt.Errorf("row %d: empty model", rowNum)
	}

	inTok, err := strconv.Atoi(strings.TrimSpace(record[idx.input]))
	if err != nil {
		return Estimate{}, fmt.Errorf("row %d: invalid input_tokens %q: %v", rowNum, record[idx.input], err)
	}

	outTok, err := strconv.Atoi(strings.TrimSpace(record[idx.output]))
	if err != nil {
		return Estimate{}, fmt.Errorf("row %d: invalid output_tokens %q: %v", rowNum, record[idx.output], err)
	}

	est, err := EstimateCost(model, inTok, outTok)
	if err != nil {
		return Estimate{}, fmt.Errorf("row %d: %v", rowNum, err)
	}
	return est, nil
}
