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
		wantN      int     // expected number of estimates
		wantTotal  float64 // expected TotalUSD (within tolerance)
		wantErrN   int     // expected number of row errors
		wantFatal  bool    // expect a non-nil top-level error
		fatalMsg   string  // substring expected in top-level error
	}{
		{
			name:      "single valid row",
			csv:       "model,input_tokens,output_tokens\ngpt-4o,1000000,1000000\n",
			wantN:     1,
			wantTotal: 12.50,
		},
		{
			name:      "multiple rows multiple models",
			csv:       "model,input_tokens,output_tokens\ngpt-4o,1000000,0\nclaude-sonnet-4,1000000,0\ngemini-2.5-flash,1000000,0\n",
			wantN:     3,
			wantTotal: 5.65, // 2.50 + 3.00 + 0.15
		},
		{
			name:      "zero token row is valid",
			csv:       "model,input_tokens,output_tokens\ngpt-4o,0,0\n",
			wantN:     1,
			wantTotal: 0,
		},
		{
			name:      "columns in different order",
			csv:       "output_tokens,model,input_tokens\n1000000,gpt-4o,1000000\n",
			wantN:     1,
			wantTotal: 12.50,
		},
		{
			name:      "extra columns ignored",
			csv:       "model,input_tokens,output_tokens,notes\ngpt-4o,1000000,1000000,test\n",
			wantN:     1,
			wantTotal: 12.50,
		},
		{
			name:      "unknown model produces row error",
			csv:       "model,input_tokens,output_tokens\nunknown-model,100,200\n",
			wantN:     0,
			wantErrN:  1,
			wantTotal: 0,
		},
		{
			name:      "invalid input_tokens produces row error",
			csv:       "model,input_tokens,output_tokens\ngpt-4o,abc,100\n",
			wantN:     0,
			wantErrN:  1,
			wantTotal: 0,
		},
		{
			name:      "negative tokens produces row error",
			csv:       "model,input_tokens,output_tokens\ngpt-4o,-1,100\n",
			wantN:     0,
			wantErrN:  1,
			wantTotal: 0,
		},
		{
			name:      "mixed valid and invalid rows",
			csv:       "model,input_tokens,output_tokens\ngpt-4o,1000000,0\nbad-model,100,100\nclaude-sonnet-4,1000000,0\n",
			wantN:     2,
			wantErrN:  1,
			wantTotal: 5.50, // 2.50 + 3.00
		},
		{
			name:      "header only no data rows",
			csv:       "model,input_tokens,output_tokens\n",
			wantN:     0,
			wantTotal: 0,
		},
		{
			name:      "empty CSV",
			csv:       "",
			wantFatal: true,
			fatalMsg:  "empty CSV",
		},
		{
			name:      "missing model column",
			csv:       "input_tokens,output_tokens\n100,200\n",
			wantFatal: true,
			fatalMsg:  "missing required column",
		},
		{
			name:      "missing input_tokens column",
			csv:       "model,output_tokens\ngpt-4o,200\n",
			wantFatal: true,
			fatalMsg:  "missing required column",
		},
		{
			name:      "row with too few columns",
			csv:       "model,input_tokens,output_tokens\ngpt-4o,100\n",
			wantN:     0,
			wantErrN:  1,
			wantTotal: 0,
		},
		{
			name:      "empty model field",
			csv:       "model,input_tokens,output_tokens\n,100,200\n",
			wantN:     0,
			wantErrN:  1,
			wantTotal: 0,
		},
		{
			name:      "large token counts",
			csv:       "model,input_tokens,output_tokens\ngpt-4o,1000000000,1000000000\n",
			wantN:     1,
			wantTotal: 12500.0, // 1B tokens: 1000 * 2.50 + 1000 * 10.00
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			result, err := EstimateCostFromCSV(strings.NewReader(tt.csv))

			if tt.wantFatal {
				if err == nil {
					t.Fatalf("expected error containing %q, got nil", tt.fatalMsg)
				}
				if !strings.Contains(err.Error(), tt.fatalMsg) {
					t.Fatalf("error = %q, want substring %q", err.Error(), tt.fatalMsg)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(result.Estimates) != tt.wantN {
				t.Errorf("estimates count = %d, want %d", len(result.Estimates), tt.wantN)
			}
			if len(result.Errors) != tt.wantErrN {
				t.Errorf("row errors count = %d, want %d", len(result.Errors), tt.wantErrN)
			}
			if math.Abs(result.TotalUSD-tt.wantTotal) > 1e-9 {
				t.Errorf("TotalUSD = %v, want %v", result.TotalUSD, tt.wantTotal)
			}
		})
	}
}
