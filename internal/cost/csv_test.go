package cost

import (
	"math"
	"strings"
	"testing"
)

func TestEstimateFromCSV(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		csv        string
		wantRows   int
		wantErrors int
		wantTotal  float64
		wantErr    string // non-empty → expect top-level error containing this
	}{
		{
			name: "single valid row",
			csv: "model,input_tokens,output_tokens\n" +
				"gpt-4o,1000000,1000000\n",
			wantRows:  1,
			wantTotal: 12.50,
		},
		{
			name: "multiple models",
			csv: "model,input_tokens,output_tokens\n" +
				"gpt-4o,1000000,0\n" +
				"claude-sonnet-4,1000000,0\n" +
				"gemini-2.5-flash,1000000,0\n",
			wantRows:  3,
			wantTotal: 2.50 + 3.00 + 0.15,
		},
		{
			name: "zero tokens",
			csv: "model,input_tokens,output_tokens\n" +
				"gpt-4o,0,0\n",
			wantRows:  1,
			wantTotal: 0,
		},
		{
			name: "extra columns ignored",
			csv: "model,input_tokens,output_tokens,extra_col\n" +
				"gpt-4o,500000,500000,foo\n",
			wantRows:  1,
			wantTotal: 500000.0/1_000_000*2.50 + 500000.0/1_000_000*10.00,
		},
		{
			name:    "empty csv",
			csv:     "",
			wantErr: "empty CSV file",
		},
		{
			name:    "header only",
			csv:     "model,input_tokens,output_tokens\n",
			wantErr: "header row with no data",
		},
		{
			name:    "missing model column",
			csv:     "input_tokens,output_tokens\n1000,2000\n",
			wantErr: "missing required columns: model",
		},
		{
			name:    "missing multiple columns",
			csv:     "model\n gpt-4o\n",
			wantErr: "missing required columns",
		},
		{
			name: "unknown model row error",
			csv: "model,input_tokens,output_tokens\n" +
				"gpt-4o,1000000,0\n" +
				"not-a-model,1000,1000\n",
			wantRows:   1,
			wantErrors: 1,
			wantTotal:  2.50,
		},
		{
			name: "invalid token count",
			csv: "model,input_tokens,output_tokens\n" +
				"gpt-4o,abc,1000\n",
			wantRows:   0,
			wantErrors: 1,
		},
		{
			name: "negative tokens row error",
			csv: "model,input_tokens,output_tokens\n" +
				"gpt-4o,-1,0\n",
			wantRows:   0,
			wantErrors: 1,
		},
		{
			name: "missing columns in data row",
			csv: "model,input_tokens,output_tokens\n" +
				"gpt-4o,1000\n",
			wantRows:   0,
			wantErrors: 1,
		},
		{
			name: "mixed valid and invalid rows",
			csv: "model,input_tokens,output_tokens\n" +
				"gpt-4o,1000000,0\n" +
				"bad-model,100,100\n" +
				"claude-sonnet-4,1000000,1000000\n" +
				"gpt-4o,abc,0\n",
			wantRows:   2,
			wantErrors: 2,
			wantTotal:  2.50 + 3.00 + 15.00,
		},
		{
			name: "case insensitive header",
			csv: "Model,Input_Tokens,Output_Tokens\n" +
				"gpt-4o,1000000,0\n",
			wantRows:  1,
			wantTotal: 2.50,
		},
		{
			name: "whitespace in values",
			csv: "model,input_tokens,output_tokens\n" +
				" gpt-4o , 1000000 , 0 \n",
			wantRows:  1,
			wantTotal: 2.50,
		},
		{
			name: "empty model field",
			csv: "model,input_tokens,output_tokens\n" +
				",1000,1000\n",
			wantRows:   0,
			wantErrors: 1,
		},
		{
			name: "large token counts",
			csv: "model,input_tokens,output_tokens\n" +
				"gpt-4o,1000000000,1000000000\n",
			wantRows:  1,
			wantTotal: 1000.0*2.50 + 1000.0*10.00,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			result, err := EstimateFromCSV(strings.NewReader(tt.csv))
			if tt.wantErr != "" {
				if err == nil {
					t.Fatalf("expected error containing %q, got nil", tt.wantErr)
				}
				if !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("error %q does not contain %q", err.Error(), tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if result.Rows != tt.wantRows {
				t.Errorf("rows = %d, want %d", result.Rows, tt.wantRows)
			}
			if len(result.Errors) != tt.wantErrors {
				t.Errorf("errors = %d, want %d; errors: %v", len(result.Errors), tt.wantErrors, result.Errors)
			}
			if math.Abs(result.TotalUSD-tt.wantTotal) > 1e-9 {
				t.Errorf("total = %.6f, want %.6f", result.TotalUSD, tt.wantTotal)
			}
		})
	}
}
