package cost

import (
	"math"
	"strings"
	"testing"
)

func TestEstimateCostFromCSV(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		csv        string
		wantCount  int
		wantTotal  float64
		wantErr    bool
		errContain string
	}{
		{
			name:      "single row",
			csv:       "model,input_tokens,output_tokens\ngpt-4o,1000000,1000000\n",
			wantCount: 1,
			wantTotal: 12.50,
		},
		{
			name:      "multiple rows same model",
			csv:       "model,input_tokens,output_tokens\ngpt-4o,1000000,0\ngpt-4o,0,1000000\n",
			wantCount: 2,
			wantTotal: 12.50,
		},
		{
			name:      "multiple models",
			csv:       "model,input_tokens,output_tokens\ngpt-4o,1000000,0\nclaude-sonnet-4,1000000,0\ngemini-2.5-flash,1000000,0\n",
			wantCount: 3,
			wantTotal: 5.65, // 2.50 + 3.00 + 0.15
		},
		{
			name:      "zero tokens",
			csv:       "model,input_tokens,output_tokens\ngpt-4o,0,0\n",
			wantCount: 1,
			wantTotal: 0,
		},
		{
			name:       "empty file",
			csv:        "",
			wantErr:    true,
			errContain: "empty CSV",
		},
		{
			name:       "header only",
			csv:        "model,input_tokens,output_tokens\n",
			wantErr:    true,
			errContain: "no data rows",
		},
		{
			name:       "missing model column",
			csv:        "input_tokens,output_tokens\n100,200\n",
			wantErr:    true,
			errContain: "missing required CSV columns: model",
		},
		{
			name:       "missing input_tokens column",
			csv:        "model,output_tokens\ngpt-4o,200\n",
			wantErr:    true,
			errContain: "missing required CSV columns: input_tokens",
		},
		{
			name:       "missing all columns",
			csv:        "foo,bar,baz\n1,2,3\n",
			wantErr:    true,
			errContain: "missing required CSV columns",
		},
		{
			name:       "unknown model all rows fail",
			csv:        "model,input_tokens,output_tokens\nnot-a-model,100,200\n",
			wantErr:    true,
			errContain: "all rows failed",
		},
		{
			name:       "invalid input_tokens",
			csv:        "model,input_tokens,output_tokens\ngpt-4o,abc,200\n",
			wantErr:    true,
			errContain: "invalid input_tokens",
		},
		{
			name:       "invalid output_tokens",
			csv:        "model,input_tokens,output_tokens\ngpt-4o,100,xyz\n",
			wantErr:    true,
			errContain: "invalid output_tokens",
		},
		{
			name:       "negative tokens",
			csv:        "model,input_tokens,output_tokens\ngpt-4o,-1,200\n",
			wantErr:    true,
			errContain: "all rows failed",
		},
		{
			name:       "not enough columns in row",
			csv:        "model,input_tokens,output_tokens\ngpt-4o,100\n",
			wantErr:    true,
			errContain: "all rows failed",
		},
		{
			name:       "empty model field",
			csv:        "model,input_tokens,output_tokens\n,100,200\n",
			wantErr:    true,
			errContain: "empty model",
		},
		{
			name:      "extra columns ignored",
			csv:       "model,input_tokens,output_tokens,extra\ngpt-4o,1000000,0,ignored\n",
			wantCount: 1,
			wantTotal: 2.50,
		},
		{
			name:      "columns in different order",
			csv:       "output_tokens,model,input_tokens\n1000000,gpt-4o,1000000\n",
			wantCount: 1,
			wantTotal: 12.50,
		},
		{
			name:      "partial failure returns good rows with error",
			csv:       "model,input_tokens,output_tokens\ngpt-4o,1000000,0\nnot-a-model,100,200\n",
			wantCount: 1,
			wantTotal: 2.50,
			wantErr:   true,
			errContain: "1 row(s) had errors",
		},
		{
			name:      "large token counts",
			csv:       "model,input_tokens,output_tokens\ngpt-4o,100000000,100000000\n",
			wantCount: 1,
			wantTotal: 1250.0, // 100M tokens: 250 input + 1000 output
		},
		{
			name:      "whitespace trimmed",
			csv:       "  model , input_tokens , output_tokens \n gpt-4o , 1000000 , 0 \n",
			wantCount: 1,
			wantTotal: 2.50,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			result, err := EstimateCostFromCSV(strings.NewReader(tt.csv))
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				if tt.errContain != "" && !strings.Contains(err.Error(), tt.errContain) {
					t.Errorf("error %q does not contain %q", err.Error(), tt.errContain)
				}
				// partial failure: still check results
				if tt.wantCount > 0 {
					if len(result.Estimates) != tt.wantCount {
						t.Errorf("count = %d, want %d", len(result.Estimates), tt.wantCount)
					}
					if math.Abs(result.TotalUSD-tt.wantTotal) > 1e-9 {
						t.Errorf("total = %v, want %v", result.TotalUSD, tt.wantTotal)
					}
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(result.Estimates) != tt.wantCount {
				t.Errorf("count = %d, want %d", len(result.Estimates), tt.wantCount)
			}
			if math.Abs(result.TotalUSD-tt.wantTotal) > 1e-9 {
				t.Errorf("total = %v, want %v", result.TotalUSD, tt.wantTotal)
			}
		})
	}
}
