package cost

import (
	"encoding/csv"
	"strings"
	"testing"
)

func TestFormatTable(t *testing.T) {
	t.Parallel()

	est := Estimate{
		Model:        "gpt-4o",
		InputTokens:  1000,
		OutputTokens: 500,
		InputUSD:     0.002500,
		OutputUSD:    0.005000,
		TotalUSD:     0.007500,
	}
	got := FormatTable(est)

	for _, want := range []string{
		"model: gpt-4o",
		"input_tokens: 1000",
		"output_tokens: 500",
		"input_usd: 0.002500",
		"output_usd: 0.005000",
		"total_usd: 0.007500",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("FormatTable missing %q in:\n%s", want, got)
		}
	}
}

func TestFormatCSV(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		est     Estimate
		wantRow []string
	}{
		{
			name: "basic estimate",
			est: Estimate{
				Model:        "gpt-4o",
				InputTokens:  1_000_000,
				OutputTokens: 1_000_000,
				InputUSD:     2.500000,
				OutputUSD:    10.000000,
				TotalUSD:     12.500000,
			},
			wantRow: []string{"gpt-4o", "2.500000", "10.000000", "1000000", "1000000", "12.500000"},
		},
		{
			name: "zero tokens",
			est: Estimate{
				Model:        "gemini-2.5-flash",
				InputTokens:  0,
				OutputTokens: 0,
				InputUSD:     0,
				OutputUSD:    0,
				TotalUSD:     0,
			},
			wantRow: []string{"gemini-2.5-flash", "0.000000", "0.000000", "0", "0", "0.000000"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := FormatCSV(tt.est)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			r := csv.NewReader(strings.NewReader(got))
			records, err := r.ReadAll()
			if err != nil {
				t.Fatalf("invalid CSV: %v", err)
			}
			if len(records) != 2 {
				t.Fatalf("expected 2 rows (header + data), got %d", len(records))
			}

			wantHeader := []string{"model", "input_price", "output_price", "input_tokens", "output_tokens", "total_cost"}
			for i, h := range wantHeader {
				if records[0][i] != h {
					t.Errorf("header[%d] = %q, want %q", i, records[0][i], h)
				}
			}

			for i, v := range tt.wantRow {
				if records[1][i] != v {
					t.Errorf("row[%d] = %q, want %q", i, records[1][i], v)
				}
			}
		})
	}
}

func TestFormatCSVIsValidCSV(t *testing.T) {
	t.Parallel()

	est, err := EstimateCost("claude-sonnet-4", 500, 200)
	if err != nil {
		t.Fatalf("EstimateCost: %v", err)
	}
	out, err := FormatCSV(est)
	if err != nil {
		t.Fatalf("FormatCSV: %v", err)
	}

	r := csv.NewReader(strings.NewReader(out))
	records, err := r.ReadAll()
	if err != nil {
		t.Fatalf("produced invalid CSV: %v", err)
	}
	if len(records) != 2 {
		t.Errorf("expected 2 rows, got %d", len(records))
	}
	if len(records[0]) != 6 {
		t.Errorf("expected 6 columns, got %d", len(records[0]))
	}
}
