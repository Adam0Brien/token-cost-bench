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
		wantErrors int
	}{
		{
			name:       "single valid line",
			input:      `{"model":"gpt-4o","input_tokens":1000000,"output_tokens":1000000}`,
			wantCount:  1,
			wantTotal:  12.50,
			wantErrors: 0,
		},
		{
			name: "multiple valid lines",
			input: `{"model":"gpt-4o","input_tokens":1000000,"output_tokens":0}
{"model":"claude-sonnet-4","input_tokens":1000000,"output_tokens":0}`,
			wantCount:  2,
			wantTotal:  5.50,
			wantErrors: 0,
		},
		{
			name: "multiple models aggregated",
			input: `{"model":"gpt-4o","input_tokens":1000000,"output_tokens":1000000}
{"model":"gemini-2.5-flash","input_tokens":1000000,"output_tokens":1000000}`,
			wantCount:  2,
			wantTotal:  13.25,
			wantErrors: 0,
		},
		{
			name:       "empty file",
			input:      "",
			wantCount:  0,
			wantTotal:  0,
			wantErrors: 0,
		},
		{
			name:       "whitespace-only lines",
			input:      "   \n\t\n  \n",
			wantCount:  0,
			wantTotal:  0,
			wantErrors: 0,
		},
		{
			name:       "invalid JSON",
			input:      `not json at all`,
			wantCount:  0,
			wantTotal:  0,
			wantErrors: 1,
		},
		{
			name:       "missing model field",
			input:      `{"input_tokens":100,"output_tokens":100}`,
			wantCount:  0,
			wantTotal:  0,
			wantErrors: 1,
		},
		{
			name:       "missing input_tokens field",
			input:      `{"model":"gpt-4o","output_tokens":100}`,
			wantCount:  0,
			wantTotal:  0,
			wantErrors: 1,
		},
		{
			name:       "missing output_tokens field",
			input:      `{"model":"gpt-4o","input_tokens":100}`,
			wantCount:  0,
			wantTotal:  0,
			wantErrors: 1,
		},
		{
			name:       "unknown model",
			input:      `{"model":"unknown-llm","input_tokens":100,"output_tokens":100}`,
			wantCount:  0,
			wantTotal:  0,
			wantErrors: 1,
		},
		{
			name:       "extra fields ignored",
			input:      `{"model":"gpt-4o","input_tokens":1000000,"output_tokens":0,"extra":"field","count":42}`,
			wantCount:  1,
			wantTotal:  2.50,
			wantErrors: 0,
		},
		{
			name:       "zero tokens valid",
			input:      `{"model":"gpt-4o","input_tokens":0,"output_tokens":0}`,
			wantCount:  1,
			wantTotal:  0,
			wantErrors: 0,
		},
		{
			name:       "negative input_tokens",
			input:      `{"model":"gpt-4o","input_tokens":-1,"output_tokens":0}`,
			wantCount:  0,
			wantTotal:  0,
			wantErrors: 1,
		},
		{
			name:       "negative output_tokens",
			input:      `{"model":"gpt-4o","input_tokens":0,"output_tokens":-5}`,
			wantCount:  0,
			wantTotal:  0,
			wantErrors: 1,
		},
		{
			name:       "fractional tokens invalid",
			input:      `{"model":"gpt-4o","input_tokens":1.5,"output_tokens":0}`,
			wantCount:  0,
			wantTotal:  0,
			wantErrors: 1,
		},
		{
			name: "mixed valid and invalid lines",
			input: `{"model":"gpt-4o","input_tokens":1000000,"output_tokens":0}
not json
{"model":"unknown-model","input_tokens":100,"output_tokens":100}
{"model":"claude-sonnet-4","input_tokens":1000000,"output_tokens":0}`,
			wantCount:  2,
			wantTotal:  5.50,
			wantErrors: 2,
		},
		{
			name: "blank lines between valid lines",
			input: `{"model":"gpt-4o","input_tokens":1000000,"output_tokens":0}

{"model":"claude-sonnet-4","input_tokens":1000000,"output_tokens":0}`,
			wantCount:  2,
			wantTotal:  5.50,
			wantErrors: 0,
		},
		{
			name:       "very large token counts",
			input:      `{"model":"gpt-4o","input_tokens":1000000000,"output_tokens":1000000000}`,
			wantCount:  1,
			wantTotal:  12500.00,
			wantErrors: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			result := EstimateCostFromJSONL(strings.NewReader(tt.input))

			if len(result.Estimates) != tt.wantCount {
				t.Errorf("estimate count = %d, want %d", len(result.Estimates), tt.wantCount)
			}
			if math.Abs(result.TotalUSD-tt.wantTotal) > 1e-6 {
				t.Errorf("total = %v, want %v", result.TotalUSD, tt.wantTotal)
			}
			if len(result.Errors) != tt.wantErrors {
				t.Errorf("error count = %d, want %d; errors: %v", len(result.Errors), tt.wantErrors, result.Errors)
			}
		})
	}
}

func TestEstimateCostFromJSONLReusesEstimateCost(t *testing.T) {
	t.Parallel()

	// Verify that JSONL processing produces the same result as direct EstimateCost.
	input := `{"model":"gpt-4o","input_tokens":500000,"output_tokens":250000}`
	result := EstimateCostFromJSONL(strings.NewReader(input))

	direct, err := EstimateCost("gpt-4o", 500000, 250000)
	if err != nil {
		t.Fatalf("EstimateCost failed: %v", err)
	}

	if len(result.Estimates) != 1 {
		t.Fatalf("expected 1 estimate, got %d", len(result.Estimates))
	}
	if result.Estimates[0] != direct {
		t.Errorf("JSONL estimate %+v != direct estimate %+v", result.Estimates[0], direct)
	}
}
