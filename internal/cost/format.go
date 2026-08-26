package cost

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"strconv"
)

// FormatTable renders an Estimate in the default human-readable format.
func FormatTable(est Estimate) string {
	return fmt.Sprintf(
		"model: %s\ninput_tokens: %d\noutput_tokens: %d\ninput_usd: %.6f\noutput_usd: %.6f\ntotal_usd: %.6f\n",
		est.Model, est.InputTokens, est.OutputTokens,
		est.InputUSD, est.OutputUSD, est.TotalUSD,
	)
}

// FormatCSV renders an Estimate as a single CSV record with a header row.
func FormatCSV(est Estimate) (string, error) {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)

	header := []string{"model", "input_price", "output_price", "input_tokens", "output_tokens", "total_cost"}
	if err := w.Write(header); err != nil {
		return "", fmt.Errorf("writing csv header: %w", err)
	}

	row := []string{
		est.Model,
		strconv.FormatFloat(est.InputUSD, 'f', 6, 64),
		strconv.FormatFloat(est.OutputUSD, 'f', 6, 64),
		strconv.Itoa(est.InputTokens),
		strconv.Itoa(est.OutputTokens),
		strconv.FormatFloat(est.TotalUSD, 'f', 6, 64),
	}
	if err := w.Write(row); err != nil {
		return "", fmt.Errorf("writing csv row: %w", err)
	}

	w.Flush()
	if err := w.Error(); err != nil {
		return "", fmt.Errorf("flushing csv: %w", err)
	}
	return buf.String(), nil
}
