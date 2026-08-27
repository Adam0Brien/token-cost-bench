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
			name:      "zero token rows",
			csv:       "model,input_tokens,output_tokens\ngpt-4o,0,0\nclaude-sonnet-4,0,0\n",
			wantCount: 2,
			wantTotal: 0,
		},
		{
			name:      "extra columns ignored",
			csv:       "model,input_tokens,output_tokens,notes,extra\ngpt-4o,1000000,1000000,some note,extra val\n",
			wantCount: 1,
			wantTotal: 12.50,
		},
		{
			name:      "columns in different order",
			csv:       "output_tokens,model,input_tokens\n1000000,gpt-4o,1000000\n",
			wantCount: 1,
			wantTotal: 12.50,
		},
		{
			name:      "whitespace in values",
			csv:       "model,input_tokens,output_tokens\n  gpt-4o  , 1000000 , 1000000 \n",
			wantCount: 1,
			wantTotal: 12.50,
		},
		{
			name:       "empty CSV",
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
			csv:        "input_tokens,output_tokens\n1000,2000\n",
			wantErr:    true,
			errContain: "missing required columns: model",
		},
		{
			name:       "missing input_tokens column",
			csv:        "model,output_tokens\ngpt-4o,1000\n",
			wantErr:    true,
			errContain: "missing required columns: input_tokens",
		},
		{
			name:       "missing multiple columns",
			csv:        "foo,bar\n1,2\n",
			wantErr:    true,
			errContain: "missing required columns",
		},
		{
			name:       "unknown model",
			csv:        "model,input_tokens,output_tokens\nnot-a-model,1000,2000\n",
			wantErr:    true,
			errContain: "unknown model",
		},
		{
			name:       "invalid input tokens",
			csv:        "model,input_tokens,output_tokens\ngpt-4o,abc,1000\n",
			wantErr:    true,
			errContain: "invalid input_tokens",
		},
		{
			name:       "invalid output tokens",
			csv:        "model,input_tokens,output_tokens\ngpt-4o,1000,xyz\n",
			wantErr:    true,
			errContain: "invalid output_tokens",
		},
		{
			name:       "negative input tokens",
			csv:        "model,input_tokens,output_tokens\ngpt-4o,-1,1000\n",
			wantErr:    true,
			errContain: "token counts must be >= 0",
		},
		{
			name:       "negative output tokens",
			csv:        "model,input_tokens,output_tokens\ngpt-4o,1000,-5\n",
			wantErr:    true,
			errContain: "token counts must be >= 0",
		},
		{
			name:       "too few columns in data row",
			csv:        "model,input_tokens,output_tokens\ngpt-4o,1000\n",
			wantErr:    true,
			errContain: "row 2",
		},
		{
			name:       "empty model",
			csv:        "model,input_tokens,output_tokens\n,1000,2000\n",
			wantErr:    true,
			errContain: "model is empty",
		},
		{
			name:      "large token counts",
			csv:       "model,input_tokens,output_tokens\ngpt-4o,1000000000,1000000000\n",
			wantCount: 1,
			wantTotal: 12500.00, // 1B/1M * 2.50 + 1B/1M * 10.00
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := EstimateCostFromCSV(strings.NewReader(tt.csv))
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				if tt.errContain != "" && !strings.Contains(err.Error(), tt.errContain) {
					t.Errorf("error %q does not contain %q", err, tt.errContain)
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
