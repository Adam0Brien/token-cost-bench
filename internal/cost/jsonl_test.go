package cost

import (
	"math"
	"strings"
	"testing"
)

func TestEstimateCostFromJSONL(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		input     string
		wantRows  int
		wantTotal float64
		wantErr   bool
		errSubstr string
	}{
		{
			name:      "single line",
			input:     `{"model":"gpt-4o","input_tokens":1000000,"output_tokens":1000000}`,
			wantRows:  1,
			wantTotal: 12.50,
		},
		{
			name: "multiple lines mixed models",
			input: `{"model":"gpt-4o","input_tokens":1000000,"output_tokens":0}
{"model":"claude-sonnet-4","input_tokens":1000000,"output_tokens":0}`,
			wantRows:  2,
			wantTotal: 5.50, // 2.50 + 3.00
		},
		{
			name:      "empty file",
			input:     "",
			wantRows:  0,
			wantTotal: 0,
		},
		{
			name:      "whitespace-only lines",
			input:     "   \n\t\n  \n",
			wantRows:  0,
			wantTotal: 0,
		},
		{
			name: "blank lines between valid lines",
			input: `{"model":"gpt-4o","input_tokens":500000,"output_tokens":500000}

{"model":"gpt-4o","input_tokens":500000,"output_tokens":500000}`,
			wantRows:  2,
			wantTotal: 12.50, // 2*(1.25+5.00)=12.50
		},
		{
			name:      "zero tokens",
			input:     `{"model":"gpt-4o","input_tokens":0,"output_tokens":0}`,
			wantRows:  1,
			wantTotal: 0,
		},
		{
			name:      "invalid JSON",
			input:     `{not valid json}`,
			wantErr:   true,
			errSubstr: "invalid JSON",
		},
		{
			name:      "missing model field",
			input:     `{"input_tokens":100,"output_tokens":100}`,
			wantErr:   true,
			errSubstr: "missing required field \"model\"",
		},
		{
			name:      "missing input_tokens",
			input:     `{"model":"gpt-4o","output_tokens":100}`,
			wantErr:   true,
			errSubstr: "missing required field \"input_tokens\"",
		},
		{
			name:      "missing output_tokens",
			input:     `{"model":"gpt-4o","input_tokens":100}`,
			wantErr:   true,
			errSubstr: "missing required field \"output_tokens\"",
		},
		{
			name:      "unknown model",
			input:     `{"model":"unknown-model","input_tokens":100,"output_tokens":100}`,
			wantErr:   true,
			errSubstr: "unknown model",
		},
		{
			name:      "negative input tokens",
			input:     `{"model":"gpt-4o","input_tokens":-1,"output_tokens":0}`,
			wantErr:   true,
			errSubstr: "token counts must be >= 0",
		},
		{
			name:      "negative output tokens",
			input:     `{"model":"gpt-4o","input_tokens":0,"output_tokens":-5}`,
			wantErr:   true,
			errSubstr: "token counts must be >= 0",
		},
		{
			name:      "extra fields allowed",
			input:     `{"model":"gpt-4o","input_tokens":1000000,"output_tokens":0,"user":"alice","timestamp":"2026-01-01"}`,
			wantRows:  1,
			wantTotal: 2.50,
		},
		{
			name:      "very large token counts",
			input:     `{"model":"gpt-4o","input_tokens":1000000000,"output_tokens":1000000000}`,
			wantRows:  1,
			wantTotal: 12500.00, // 1B tokens = 1000 * 1M
		},
		{
			name: "all three models",
			input: `{"model":"gpt-4o","input_tokens":1000000,"output_tokens":1000000}
{"model":"claude-sonnet-4","input_tokens":1000000,"output_tokens":1000000}
{"model":"gemini-2.5-flash","input_tokens":1000000,"output_tokens":1000000}`,
			wantRows:  3,
			wantTotal: 31.25, // 12.50 + 18.00 + 0.75
		},
		{
			name: "error on second line preserves line number",
			input: `{"model":"gpt-4o","input_tokens":100,"output_tokens":100}
{"model":"bad-model","input_tokens":100,"output_tokens":100}`,
			wantErr:   true,
			errSubstr: "line 2",
		},
		{
			name:      "string instead of number for input_tokens",
			input:     `{"model":"gpt-4o","input_tokens":"one hundred","output_tokens":100}`,
			wantErr:   true,
			errSubstr: "line 1",
		},
		{
			name:      "null input_tokens",
			input:     `{"model":"gpt-4o","input_tokens":null,"output_tokens":100}`,
			wantErr:   true,
			errSubstr: "missing required field \"input_tokens\"",
		},
		{
			name:      "model case normalization",
			input:     `{"model":"GPT-4O","input_tokens":1000000,"output_tokens":0}`,
			wantRows:  1,
			wantTotal: 2.50,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := EstimateCostFromJSONL(strings.NewReader(tt.input))
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				if tt.errSubstr != "" && !strings.Contains(err.Error(), tt.errSubstr) {
					t.Errorf("error %q does not contain %q", err.Error(), tt.errSubstr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(got.Estimates) != tt.wantRows {
				t.Errorf("got %d estimates, want %d", len(got.Estimates), tt.wantRows)
			}
			if math.Abs(got.TotalUSD-tt.wantTotal) > 1e-6 {
				t.Errorf("total = %.6f, want %.6f", got.TotalUSD, tt.wantTotal)
			}
		})
	}
}

func TestEstimateCostFromJSONL_PreservesEstimateFields(t *testing.T) {
	t.Parallel()
	input := `{"model":"gpt-4o","input_tokens":2000000,"output_tokens":500000}`
	got, err := EstimateCostFromJSONL(strings.NewReader(input))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got.Estimates) != 1 {
		t.Fatalf("got %d estimates, want 1", len(got.Estimates))
	}
	est := got.Estimates[0]
	if est.Model != "gpt-4o" {
		t.Errorf("model = %q, want gpt-4o", est.Model)
	}
	if est.InputTokens != 2_000_000 {
		t.Errorf("input_tokens = %d, want 2000000", est.InputTokens)
	}
	if est.OutputTokens != 500_000 {
		t.Errorf("output_tokens = %d, want 500000", est.OutputTokens)
	}
	// input: 2M * 2.50/1M = 5.00, output: 0.5M * 10.00/1M = 5.00
	wantInput := 5.0
	wantOutput := 5.0
	if math.Abs(est.InputUSD-wantInput) > 1e-9 {
		t.Errorf("input_usd = %.6f, want %.6f", est.InputUSD, wantInput)
	}
	if math.Abs(est.OutputUSD-wantOutput) > 1e-9 {
		t.Errorf("output_usd = %.6f, want %.6f", est.OutputUSD, wantOutput)
	}
}
