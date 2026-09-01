package cost

import (
	"math"
	"strings"
	"testing"
)

func TestEstimateCostFromJSONL(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		input      string
		wantCount  int
		wantErrs   int
		wantTotal  float64
		checkFunc  func(t *testing.T, br BatchResult)
	}{
		{
			name:      "single valid line",
			input:     `{"model":"gpt-4o","input_tokens":1000000,"output_tokens":1000000}`,
			wantCount: 1,
			wantTotal: 12.50,
		},
		{
			name: "multiple valid lines",
			input: `{"model":"gpt-4o","input_tokens":1000000,"output_tokens":0}
{"model":"claude-sonnet-4","input_tokens":1000000,"output_tokens":0}`,
			wantCount: 2,
			wantTotal: 5.50,
		},
		{
			name: "multiple models aggregated",
			input: `{"model":"gpt-4o","input_tokens":500000,"output_tokens":500000}
{"model":"gemini-2.5-flash","input_tokens":1000000,"output_tokens":1000000}
{"model":"claude-sonnet-4","input_tokens":100000,"output_tokens":100000}`,
			wantCount: 3,
			wantTotal: 6.25 + 0.75 + 1.80,
		},
		{
			name:      "empty input",
			input:     "",
			wantCount: 0,
			wantTotal: 0,
		},
		{
			name:      "whitespace only lines",
			input:     "   \n\n  \n",
			wantCount: 0,
			wantTotal: 0,
		},
		{
			name:      "blank lines between valid",
			input:     `{"model":"gpt-4o","input_tokens":1000000,"output_tokens":0}` + "\n\n" + `{"model":"gpt-4o","input_tokens":0,"output_tokens":1000000}`,
			wantCount: 2,
			wantTotal: 12.50,
		},
		{
			name:     "invalid JSON",
			input:    `{not json}`,
			wantErrs: 1,
		},
		{
			name:     "missing model field",
			input:    `{"input_tokens":100,"output_tokens":100}`,
			wantErrs: 1,
		},
		{
			name:     "missing input_tokens field",
			input:    `{"model":"gpt-4o","output_tokens":100}`,
			wantErrs: 1,
		},
		{
			name:     "missing output_tokens field",
			input:    `{"model":"gpt-4o","input_tokens":100}`,
			wantErrs: 1,
		},
		{
			name:     "null model",
			input:    `{"model":null,"input_tokens":100,"output_tokens":100}`,
			wantErrs: 1,
		},
		{
			name:     "null input_tokens",
			input:    `{"model":"gpt-4o","input_tokens":null,"output_tokens":100}`,
			wantErrs: 1,
		},
		{
			name:     "null output_tokens",
			input:    `{"model":"gpt-4o","input_tokens":100,"output_tokens":null}`,
			wantErrs: 1,
		},
		{
			name:     "unknown model",
			input:    `{"model":"not-a-model","input_tokens":100,"output_tokens":100}`,
			wantErrs: 1,
		},
		{
			name:     "negative tokens",
			input:    `{"model":"gpt-4o","input_tokens":-1,"output_tokens":100}`,
			wantErrs: 1,
		},
		{
			name:      "zero tokens",
			input:     `{"model":"gpt-4o","input_tokens":0,"output_tokens":0}`,
			wantCount: 1,
			wantTotal: 0,
		},
		{
			name:      "extra fields ignored",
			input:     `{"model":"gpt-4o","input_tokens":1000000,"output_tokens":0,"extra":"ignored","count":42}`,
			wantCount: 1,
			wantTotal: 2.50,
		},
		{
			name: "mix of valid and invalid",
			input: `{"model":"gpt-4o","input_tokens":1000000,"output_tokens":0}
{bad json}
{"model":"gpt-4o","input_tokens":1000000,"output_tokens":0}`,
			wantCount: 2,
			wantErrs:  1,
			wantTotal: 5.00,
		},
		{
			name:      "very large token counts",
			input:     `{"model":"gpt-4o","input_tokens":1000000000,"output_tokens":1000000000}`,
			wantCount: 1,
			wantTotal: 12500.00,
		},
		{
			name:     "string instead of int for tokens",
			input:    `{"model":"gpt-4o","input_tokens":"100","output_tokens":100}`,
			wantErrs: 1,
		},
		{
			name: "error line numbers are correct",
			input: `{"model":"gpt-4o","input_tokens":1000000,"output_tokens":0}
{bad}
{"model":"gpt-4o","input_tokens":1000000,"output_tokens":0}`,
			checkFunc: func(t *testing.T, br BatchResult) {
				if len(br.Errors) != 1 {
					t.Fatalf("want 1 error, got %d", len(br.Errors))
				}
				if br.Errors[0].Line != 2 {
					t.Errorf("error line = %d, want 2", br.Errors[0].Line)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			br, err := EstimateCostFromJSONL(strings.NewReader(tt.input))
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if tt.checkFunc != nil {
				tt.checkFunc(t, br)
				return
			}

			if len(br.Estimates) != tt.wantCount {
				t.Errorf("estimate count = %d, want %d", len(br.Estimates), tt.wantCount)
			}
			if len(br.Errors) != tt.wantErrs {
				t.Errorf("error count = %d, want %d", len(br.Errors), tt.wantErrs)
				for _, e := range br.Errors {
					t.Logf("  line %d: %v", e.Line, e.Err)
				}
			}
			if math.Abs(br.TotalUSD-tt.wantTotal) > 1e-6 {
				t.Errorf("total = %.6f, want %.6f", br.TotalUSD, tt.wantTotal)
			}
		})
	}
}
