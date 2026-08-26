package cost

import (
	"math"
	"strings"
	"testing"
)

func TestEstimateCostFromCSV(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		input     string
		wantRows  int
		wantErrs  int
		wantTotal float64
		wantErr   string // non-nil top-level error
	}{
		{
			name:    "empty file",
			input:   "",
			wantErr: "empty CSV file",
		},
		{
			name:      "header only",
			input:     "model,input_tokens,output_tokens\n",
			wantRows:  0,
			wantErrs:  0,
			wantTotal: 0,
		},
		{
			name:      "single valid row",
			input:     "model,input_tokens,output_tokens\ngpt-4o,1000000,1000000\n",
			wantRows:  1,
			wantErrs:  0,
			wantTotal: 12.50,
		},
		{
			name: "multiple rows multiple models",
			input: "model,input_tokens,output_tokens\n" +
				"gpt-4o,1000000,0\n" +
				"claude-sonnet-4,1000000,0\n" +
				"gemini-2.5-flash,1000000,0\n",
			wantRows:  3,
			wantErrs:  0,
			wantTotal: 5.65, // 2.50 + 3.00 + 0.15
		},
		{
			name:      "zero tokens",
			input:     "model,input_tokens,output_tokens\ngpt-4o,0,0\n",
			wantRows:  1,
			wantErrs:  0,
			wantTotal: 0,
		},
		{
			name:      "unknown model row",
			input:     "model,input_tokens,output_tokens\nfake-model,100,200\n",
			wantRows:  0,
			wantErrs:  1,
			wantTotal: 0,
		},
		{
			name: "mix valid and invalid rows",
			input: "model,input_tokens,output_tokens\n" +
				"gpt-4o,1000000,0\n" +
				"bad-model,100,200\n" +
				"claude-sonnet-4,1000000,0\n",
			wantRows:  2,
			wantErrs:  1,
			wantTotal: 5.50, // 2.50 + 3.00
		},
		{
			name:      "invalid input tokens",
			input:     "model,input_tokens,output_tokens\ngpt-4o,abc,200\n",
			wantRows:  0,
			wantErrs:  1,
			wantTotal: 0,
		},
		{
			name:      "invalid output tokens",
			input:     "model,input_tokens,output_tokens\ngpt-4o,100,xyz\n",
			wantRows:  0,
			wantErrs:  1,
			wantTotal: 0,
		},
		{
			name:      "negative input tokens",
			input:     "model,input_tokens,output_tokens\ngpt-4o,-1,200\n",
			wantRows:  0,
			wantErrs:  1,
			wantTotal: 0,
		},
		{
			name:    "missing model column",
			input:   "input_tokens,output_tokens\n100,200\n",
			wantErr: "CSV missing required columns: model",
		},
		{
			name:    "missing all required columns",
			input:   "foo,bar,baz\n1,2,3\n",
			wantErr: "CSV missing required columns: model, input_tokens, output_tokens",
		},
		{
			name: "extra columns ignored",
			input: "model,input_tokens,output_tokens,extra_col\n" +
				"gpt-4o,1000000,1000000,ignored\n",
			wantRows:  1,
			wantErrs:  0,
			wantTotal: 12.50,
		},
		{
			name: "missing columns in data row",
			input: "model,input_tokens,output_tokens\n" +
				"gpt-4o\n",
			wantRows:  0,
			wantErrs:  1,
			wantTotal: 0,
		},
		{
			name:      "empty model name",
			input:     "model,input_tokens,output_tokens\n,100,200\n",
			wantRows:  0,
			wantErrs:  1,
			wantTotal: 0,
		},
		{
			name: "case insensitive header",
			input: "Model,Input_Tokens,Output_Tokens\n" +
				"gpt-4o,1000000,0\n",
			wantRows:  1,
			wantErrs:  0,
			wantTotal: 2.50,
		},
		{
			name: "whitespace in values",
			input: "model,input_tokens,output_tokens\n" +
				" gpt-4o , 1000000 , 0 \n",
			wantRows:  1,
			wantErrs:  0,
			wantTotal: 2.50,
		},
		{
			name: "very large token counts",
			input: "model,input_tokens,output_tokens\n" +
				"gpt-4o,1000000000,1000000000\n",
			wantRows:  1,
			wantErrs:  0,
			wantTotal: 12500.00, // (1B/1M)*2.50 + (1B/1M)*10.00
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			result, err := EstimateCostFromCSV(strings.NewReader(tt.input))

			if tt.wantErr != "" {
				if err == nil {
					t.Fatalf("expected error containing %q, got nil", tt.wantErr)
				}
				if !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("error = %q, want containing %q", err.Error(), tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if len(result.Rows) != tt.wantRows {
				t.Errorf("rows = %d, want %d", len(result.Rows), tt.wantRows)
			}
			if len(result.Errors) != tt.wantErrs {
				t.Errorf("errors = %d, want %d", len(result.Errors), tt.wantErrs)
				for _, e := range result.Errors {
					t.Logf("  row error: %v", e)
				}
			}
			if math.Abs(result.TotalUSD-tt.wantTotal) > 1e-9 {
				t.Errorf("total = %v, want %v", result.TotalUSD, tt.wantTotal)
			}
		})
	}
}

func TestRowErrorFormat(t *testing.T) {
	t.Parallel()
	e := RowError{Line: 5, Message: "bad value"}
	if e.Error() != "line 5: bad value" {
		t.Errorf("got %q", e.Error())
	}
}
