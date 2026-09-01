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
		wantTotal  float64
		wantErr    bool
		errContain string
	}{
		{
			name:      "single valid line",
			input:     `{"model":"gpt-4o","input_tokens":1000000,"output_tokens":1000000}`,
			wantCount: 1,
			wantTotal: 12.50,
		},
		{
			name: "multiple lines multiple models",
			input: `{"model":"gpt-4o","input_tokens":1000000,"output_tokens":0}
{"model":"claude-sonnet-4","input_tokens":1000000,"output_tokens":0}
{"model":"gemini-2.5-flash","input_tokens":1000000,"output_tokens":0}`,
			wantCount: 3,
			wantTotal: 5.65,
		},
		{
			name:      "empty file",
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
			name:       "invalid JSON",
			input:      `{not json}`,
			wantErr:    true,
			errContain: "line 1: invalid JSON",
		},
		{
			name:       "missing model field",
			input:      `{"input_tokens":100,"output_tokens":100}`,
			wantErr:    true,
			errContain: "missing required field \"model\"",
		},
		{
			name:       "missing input_tokens field",
			input:      `{"model":"gpt-4o","output_tokens":100}`,
			wantErr:    true,
			errContain: "missing required field \"input_tokens\"",
		},
		{
			name:       "missing output_tokens field",
			input:      `{"model":"gpt-4o","input_tokens":100}`,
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
			name:       "negative input tokens",
			input:      `{"model":"gpt-4o","input_tokens":-1,"output_tokens":0}`,
			wantErr:    true,
			errContain: "token counts must be >= 0",
		},
		{
			name:       "negative output tokens",
			input:      `{"model":"gpt-4o","input_tokens":0,"output_tokens":-5}`,
			wantErr:    true,
			errContain: "token counts must be >= 0",
		},
		{
			name:      "zero tokens",
			input:     `{"model":"gpt-4o","input_tokens":0,"output_tokens":0}`,
			wantCount: 1,
			wantTotal: 0,
		},
		{
			name:      "extra fields ignored",
			input:     `{"model":"gpt-4o","input_tokens":1000000,"output_tokens":0,"extra":"field","count":42}`,
			wantCount: 1,
			wantTotal: 2.50,
		},
		{
			name: "blank lines between records",
			input: `{"model":"gpt-4o","input_tokens":1000000,"output_tokens":0}

{"model":"gpt-4o","input_tokens":1000000,"output_tokens":0}`,
			wantCount: 2,
			wantTotal: 5.00,
		},
		{
			name:       "error on second line includes line number",
			input:      "{\"model\":\"gpt-4o\",\"input_tokens\":1000000,\"output_tokens\":0}\n{bad json}",
			wantErr:    true,
			errContain: "line 2",
		},
		{
			name:      "very large token counts",
			input:     `{"model":"gpt-4o","input_tokens":1000000000,"output_tokens":1000000000}`,
			wantCount: 1,
			wantTotal: 12500.00,
		},
		{
			name:      "model case normalization",
			input:     `{"model":"GPT-4O","input_tokens":1000000,"output_tokens":0}`,
			wantCount: 1,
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
				if tt.errContain != "" && !strings.Contains(err.Error(), tt.errContain) {
					t.Errorf("error %q should contain %q", err.Error(), tt.errContain)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(got.Estimates) != tt.wantCount {
				t.Errorf("estimate count = %d, want %d", len(got.Estimates), tt.wantCount)
			}
			if math.Abs(got.TotalUSD-tt.wantTotal) > 1e-9 {
				t.Errorf("total = %v, want %v", got.TotalUSD, tt.wantTotal)
			}
		})
	}
}
