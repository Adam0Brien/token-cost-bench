package cost

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// RowResult holds the outcome of processing one CSV row.
type RowResult struct {
	Row      int
	Estimate Estimate
	Err      error
}

// BatchResult aggregates results from processing a CSV of requests.
type BatchResult struct {
	Rows      []RowResult
	TotalUSD  float64
	ValidRows int
	ErrorRows int
}

// ProcessCSV reads a CSV with columns model, input_tokens, output_tokens
// (header required) and calculates costs using the existing catalog.
// Malformed or invalid rows are recorded as errors; processing continues.
// Returns an error only if the CSV is empty or the header is invalid.
func ProcessCSV(r io.Reader) (BatchResult, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1 // allow variable fields; we validate per-row
	cr.TrimLeadingSpace = true

	// Read header
	header, err := cr.Read()
	if err == io.EOF {
		return BatchResult{}, fmt.Errorf("empty CSV file")
	}
	if err != nil {
		return BatchResult{}, fmt.Errorf("reading CSV header: %w", err)
	}

	if err := validateHeader(header); err != nil {
		return BatchResult{}, err
	}

	var result BatchResult
	rowNum := 1 // 1-based, header is row 0

	for {
		record, err := cr.Read()
		if err == io.EOF {
			break
		}
		rowNum++

		if err != nil {
			result.Rows = append(result.Rows, RowResult{
				Row: rowNum,
				Err: fmt.Errorf("row %d: %w", rowNum, err),
			})
			result.ErrorRows++
			continue
		}

		est, err := parseRow(record, rowNum)
		if err != nil {
			result.Rows = append(result.Rows, RowResult{
				Row: rowNum,
				Err: err,
			})
			result.ErrorRows++
			continue
		}

		result.Rows = append(result.Rows, RowResult{
			Row:      rowNum,
			Estimate: est,
		})
		result.TotalUSD += est.TotalUSD
		result.ValidRows++
	}

	if len(result.Rows) == 0 {
		return BatchResult{}, fmt.Errorf("no data rows in CSV")
	}

	return result, nil
}

// validateHeader checks that the first three columns are the expected names.
func validateHeader(fields []string) error {
	if len(fields) < 3 {
		return fmt.Errorf("CSV header must have at least 3 columns (model, input_tokens, output_tokens), got %d", len(fields))
	}
	want := []string{"model", "input_tokens", "output_tokens"}
	for i, w := range want {
		got := strings.ToLower(strings.TrimSpace(fields[i]))
		if got != w {
			return fmt.Errorf("CSV header column %d: expected %q, got %q", i+1, w, fields[i])
		}
	}
	return nil
}

// parseRow converts a CSV record into an Estimate via EstimateCost.
func parseRow(record []string, rowNum int) (Estimate, error) {
	if len(record) < 3 {
		return Estimate{}, fmt.Errorf("row %d: expected at least 3 columns, got %d", rowNum, len(record))
	}

	model := strings.TrimSpace(record[0])
	if model == "" {
		return Estimate{}, fmt.Errorf("row %d: model is empty", rowNum)
	}

	inTok, err := strconv.Atoi(strings.TrimSpace(record[1]))
	if err != nil {
		return Estimate{}, fmt.Errorf("row %d: invalid input_tokens %q: %w", rowNum, record[1], err)
	}

	outTok, err := strconv.Atoi(strings.TrimSpace(record[2]))
	if err != nil {
		return Estimate{}, fmt.Errorf("row %d: invalid output_tokens %q: %w", rowNum, record[2], err)
	}

	est, err := EstimateCost(model, inTok, outTok)
	if err != nil {
		return Estimate{}, fmt.Errorf("row %d: %w", rowNum, err)
	}

	return est, nil
}
