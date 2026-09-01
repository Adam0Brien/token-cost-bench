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
		wantLen    int
		wantTotal  float64
		wantErr    bool
		errContain string
	}{
		{
			name:      "single line gpt-4o",
			input:     `{"model":"gpt-4o","input_tokens":1000000,"output_tokens":1000000}`,
			wantLen:   1,
			wantTotal: 12.50,
		},
		{
			name: "multiple lines mixed models",
			input: `{"model":"gpt-4o","input_tokens":1000000,"output_tokens":0}
{"model":"claude-sonnet-4","input_tokens":1000000,"output_tokens":0}`,
			wantLen:   2,
			wantTotal: 5.50, // 2.50 + 3.00
		},
		{
			name: "multiple models with output",
			input: `{"model":"gpt-4o","input_tokens":1000000,"output_tokens":1000000}
{"model":"gemini-2.5-flash","input_tokens":1000000,"output_tokens":1000000}`,
			wantLen:   2,
			wantTotal: 13.25, // 12.50 + 0.75
		},
		{
			name:      "zero tokens",
			input:     `{"model":"gpt-4o","input_tokens":0,"output_tokens":0}`,
			wantLen:   1,
			wantTotal: 0,
		},
		{
			name:      "empty file",
			input:     "",
			wantLen:   0,
			wantTotal: 0,
		},
		{
			name:      "whitespace only lines",
			input:     "   \n\n  \n",
			wantLen:   0,
			wantTotal: 0,
		},
		{
			name: "blank lines between records",
			input: `{"model":"gpt-4o","input_tokens":1000000,"output_tokens":0}

{"model":"gpt-4o","input_tokens":1000000,"output_tokens":0}`,
			wantLen:   2,
			wantTotal: 5.00,
		},
		{
			name:       "invalid JSON",
			input:      `{not valid json}`,
			wantErr:    true,
			errContain: "line 1",
		},
		{
			name:       "missing model field",
			input:      `{"input_tokens":100,"output_tokens":100}`,
			wantErr:    true,
			errContain: "missing required field \"model\"",
		},
		{
			name:       "missing input_tokens",
			input:      `{"model":"gpt-4o","output_tokens":100}`,
			wantErr:    true,
			errContain: "missing required field \"input_tokens\"",
		},
		{
			name:       "missing output_tokens",
			input:      `{"model":"gpt-4o","input_tokens":100}`,
			wantErr:    true,
			errContain: "missing required field \"output_tokens\"",
		},
		{
			name:       "null input_tokens",
			input:      `{"model":"gpt-4o","input_tokens":null,"output_tokens":100}`,
			wantErr:    true,
			errContain: "missing required field \"input_tokens\"",
		},
		{
			name:       "null output_tokens",
			input:      `{"model":"gpt-4o","input_tokens":100,"output_tokens":null}`,
			wantErr:    true,
			errContain: "missing required field \"output_tokens\"",
		},
		{
			name:       "unknown model",
			input:      `{"model":"unknown-model","input_tokens":100,"output_tokens":100}`,
			wantErr:    true,
			errContain: "unknown model",
		},
		{
			name:       "negative input_tokens",
			input:      `{"model":"gpt-4o","input_tokens":-1,"output_tokens":0}`,
			wantErr:    true,
			errContain: "line 1",
		},
		{
			name:       "negative output_tokens",
			input:      `{"model":"gpt-4o","input_tokens":0,"output_tokens":-5}`,
			wantErr:    true,
			errContain: "line 1",
		},
		{
			name:      "extra fields ignored",
			input:     `{"model":"gpt-4o","input_tokens":1000000,"output_tokens":0,"extra":"ignored","another":42}`,
			wantLen:   1,
			wantTotal: 2.50,
		},
		{
			name:       "error on second line reports line 2",
			input:      "{\"model\":\"gpt-4o\",\"input_tokens\":1000,\"output_tokens\":1000}\n{bad json}",
			wantErr:    true,
			errContain: "line 2",
		},
		{
			name:      "very large token counts",
			input:     `{"model":"gpt-4o","input_tokens":1000000000,"output_tokens":1000000000}`,
			wantLen:   1,
			wantTotal: 12500.00, // 1B tokens = 1000 * 1M
		},
		{
			name:       "string instead of number for tokens",
			input:      `{"model":"gpt-4o","input_tokens":"100","output_tokens":100}`,
			wantErr:    true,
			errContain: "line 1",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			r := strings.NewReader(tt.input)
			got, err := EstimateCostFromJSONL(r)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				if tt.errContain != "" && !strings.Contains(err.Error(), tt.errContain) {
					t.Errorf("error %q should contain %q", err.Error(), tt.errContain)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(got.Estimates) != tt.wantLen {
				t.Errorf("got %d estimates, want %d", len(got.Estimates), tt.wantLen)
			}
			if math.Abs(got.TotalUSD-tt.wantTotal) > 1e-9 {
				t.Errorf("total = %v, want %v", got.TotalUSD, tt.wantTotal)
			}
		})
	}
}
