package cost

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// BatchResult holds the aggregated result of processing multiple requests.
type BatchResult struct {
	Rows     []Estimate
	TotalUSD float64
}

// EstimateFromCSV reads a CSV with columns model, input_tokens, output_tokens
// and returns per-row estimates plus the aggregate total. It reuses
// EstimateCost for each row so pricing logic stays in one place.
func EstimateFromCSV(r io.Reader) (BatchResult, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1 // allow variable fields; we validate ourselves
	cr.TrimLeadingSpace = true

	records, err := cr.ReadAll()
	if err != nil {
		return BatchResult{}, fmt.Errorf("csv parse error: %w", err)
	}

	if len(records) == 0 {
		return BatchResult{}, fmt.Errorf("csv is empty")
	}

	// Validate header.
	header := records[0]
	if err := validateHeader(header); err != nil {
		return BatchResult{}, err
	}

	if len(records) == 1 {
		return BatchResult{}, fmt.Errorf("csv contains header but no data rows")
	}

	var result BatchResult
	for i, rec := range records[1:] {
		lineNum := i + 2 // 1-indexed, skip header

		if len(rec) < 3 {
			return BatchResult{}, fmt.Errorf("row %d: expected at least 3 columns, got %d", lineNum, len(rec))
		}

		model := strings.TrimSpace(rec[0])
		if model == "" {
			return BatchResult{}, fmt.Errorf("row %d: model is empty", lineNum)
		}

		inTok, err := strconv.Atoi(strings.TrimSpace(rec[1]))
		if err != nil {
			return BatchResult{}, fmt.Errorf("row %d: invalid input_tokens %q: %w", lineNum, rec[1], err)
		}

		outTok, err := strconv.Atoi(strings.TrimSpace(rec[2]))
		if err != nil {
			return BatchResult{}, fmt.Errorf("row %d: invalid output_tokens %q: %w", lineNum, rec[2], err)
		}

		est, err := EstimateCost(model, inTok, outTok)
		if err != nil {
			return BatchResult{}, fmt.Errorf("row %d: %w", lineNum, err)
		}

		result.Rows = append(result.Rows, est)
		result.TotalUSD += est.TotalUSD
	}

	return result, nil
}

func validateHeader(h []string) error {
	if len(h) < 3 {
		return fmt.Errorf("csv header: expected at least 3 columns (model,input_tokens,output_tokens), got %d", len(h))
	}
	want := []string{"model", "input_tokens", "output_tokens"}
	for i, w := range want {
		got := strings.ToLower(strings.TrimSpace(h[i]))
		if got != w {
			return fmt.Errorf("csv header column %d: expected %q, got %q", i+1, w, h[i])
		}
	}
	return nil
}
