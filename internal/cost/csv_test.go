package cost

import (
	"math"
	"strings"
	"testing"
)

func TestProcessCSV(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		input         string
		wantRows      int
		wantErrors    int
		wantTotalUSD  float64
		checkEstimate func(t *testing.T, result BatchResult)
	}{
		{
			name: "single valid row with header",
			input: "model,input_tokens,output_tokens\n" +
				"gpt-4o,1000000,1000000\n",
			wantRows:     1,
			wantErrors:   0,
			wantTotalUSD: 12.50,
		},
		{
			name: "multiple models",
			input: "model,input_tokens,output_tokens\n" +
				"gpt-4o,1000000,0\n" +
				"claude-sonnet-4,1000000,0\n" +
				"gemini-2.5-flash,1000000,0\n",
			wantRows:     3,
			wantErrors:   0,
			wantTotalUSD: 2.50 + 3.00 + 0.15,
		},
		{
			name: "multiple rows same model",
			input: "model,input_tokens,output_tokens\n" +
				"gpt-4o,500000,500000\n" +
				"gpt-4o,500000,500000\n",
			wantRows:     2,
			wantErrors:   0,
			wantTotalUSD: 2 * (0.5*2.50 + 0.5*10.00),
		},
		{
			name:         "empty file",
			input:        "",
			wantRows:     0,
			wantErrors:   0,
			wantTotalUSD: 0,
		},
		{
			name:         "header only",
			input:        "model,input_tokens,output_tokens\n",
			wantRows:     0,
			wantErrors:   0,
			wantTotalUSD: 0,
		},
		{
			name: "unknown model",
			input: "model,input_tokens,output_tokens\n" +
				"not-a-model,100,200\n",
			wantRows:     0,
			wantErrors:   1,
			wantTotalUSD: 0,
		},
		{
			name: "mixed valid and invalid rows",
			input: "model,input_tokens,output_tokens\n" +
				"gpt-4o,1000000,0\n" +
				"not-a-model,100,200\n" +
				"claude-sonnet-4,1000000,0\n",
			wantRows:     2,
			wantErrors:   1,
			wantTotalUSD: 2.50 + 3.00,
		},
		{
			name: "missing columns",
			input: "model,input_tokens,output_tokens\n" +
				"gpt-4o,100\n",
			wantRows:   0,
			wantErrors: 1,
		},
		{
			name: "extra columns ignored",
			input: "model,input_tokens,output_tokens,extra\n" +
				"gpt-4o,1000000,1000000,ignored\n",
			wantRows:     1,
			wantErrors:   0,
			wantTotalUSD: 12.50,
		},
		{
			name: "invalid input_tokens",
			input: "model,input_tokens,output_tokens\n" +
				"gpt-4o,abc,100\n",
			wantRows:   0,
			wantErrors: 1,
		},
		{
			name: "invalid output_tokens",
			input: "model,input_tokens,output_tokens\n" +
				"gpt-4o,100,xyz\n",
			wantRows:   0,
			wantErrors: 1,
		},
		{
			name: "negative token counts",
			input: "model,input_tokens,output_tokens\n" +
				"gpt-4o,-1,100\n",
			wantRows:   0,
			wantErrors: 1,
		},
		{
			name: "zero token row",
			input: "model,input_tokens,output_tokens\n" +
				"gpt-4o,0,0\n",
			wantRows:     1,
			wantErrors:   0,
			wantTotalUSD: 0,
		},
		{
			name: "whitespace trimming",
			input: "model,input_tokens,output_tokens\n" +
				"  gpt-4o , 1000000 , 1000000 \n",
			wantRows:     1,
			wantErrors:   0,
			wantTotalUSD: 12.50,
		},
		{
			name: "no header data rows only",
			input: "gpt-4o,1000000,1000000\n" +
				"claude-sonnet-4,1000000,0\n",
			wantRows:     2,
			wantErrors:   0,
			wantTotalUSD: 12.50 + 3.00,
		},
		{
			name: "empty model field",
			input: "model,input_tokens,output_tokens\n" +
				",100,200\n",
			wantRows:   0,
			wantErrors: 1,
		},
		{
			name: "very large token counts",
			input: "model,input_tokens,output_tokens\n" +
				"gpt-4o,1000000000,1000000000\n",
			wantRows:     1,
			wantErrors:   0,
			wantTotalUSD: 1000*2.50 + 1000*10.00,
		},
		{
			name: "case insensitive header",
			input: "Model,Input_Tokens,Output_Tokens\n" +
				"gpt-4o,1000000,0\n",
			wantRows:     1,
			wantErrors:   0,
			wantTotalUSD: 2.50,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			result := ProcessCSV(strings.NewReader(tt.input))

			if got := len(result.Estimates); got != tt.wantRows {
				t.Errorf("estimates count = %d, want %d", got, tt.wantRows)
			}
			if got := len(result.Errors); got != tt.wantErrors {
				t.Errorf("errors count = %d, want %d", got, tt.wantErrors)
				for _, e := range result.Errors {
					t.Logf("  error: %v", e)
				}
			}
			if tt.wantTotalUSD != 0 || tt.wantRows > 0 {
				if math.Abs(result.TotalUSD-tt.wantTotalUSD) > 1e-9 {
					t.Errorf("totalUSD = %v, want %v", result.TotalUSD, tt.wantTotalUSD)
				}
			}
			if tt.checkEstimate != nil {
				tt.checkEstimate(t, result)
			}
		})
	}
}

func TestProcessCSVReusesEstimateCost(t *testing.T) {
	t.Parallel()
	// Verify that ProcessCSV produces the same result as direct EstimateCost calls.
	input := "model,input_tokens,output_tokens\ngpt-4o,500000,250000\n"
	result := ProcessCSV(strings.NewReader(input))
	if len(result.Estimates) != 1 {
		t.Fatalf("expected 1 estimate, got %d", len(result.Estimates))
	}
	direct, err := EstimateCost("gpt-4o", 500000, 250000)
	if err != nil {
		t.Fatalf("EstimateCost error: %v", err)
	}
	if result.Estimates[0] != direct {
		t.Errorf("ProcessCSV estimate %+v != direct EstimateCost %+v", result.Estimates[0], direct)
	}
}

func TestRowErrorFormat(t *testing.T) {
	t.Parallel()
	e := RowError{Line: 3, Message: "bad value"}
	want := "line 3: bad value"
	if got := e.Error(); got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}
}
