package cost

import (
	"math"
	"strings"
	"testing"
)

func TestEstimateFromCSV(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		input     string
		wantRows  int
		wantTotal float64
		wantErr   bool
		errSubstr string
	}{
		{
			name:      "single row",
			input:     "model,input_tokens,output_tokens\ngpt-4o,1000000,1000000\n",
			wantRows:  1,
			wantTotal: 12.50,
		},
		{
			name:      "multiple rows same model",
			input:     "model,input_tokens,output_tokens\ngpt-4o,1000000,0\ngpt-4o,1000000,0\n",
			wantRows:  2,
			wantTotal: 5.00,
		},
		{
			name:      "multiple models",
			input:     "model,input_tokens,output_tokens\ngpt-4o,1000000,0\nclaude-sonnet-4,1000000,0\ngemini-2.5-flash,1000000,0\n",
			wantRows:  3,
			wantTotal: 5.65, // 2.50 + 3.00 + 0.15
		},
		{
			name:      "zero tokens",
			input:     "model,input_tokens,output_tokens\ngpt-4o,0,0\n",
			wantRows:  1,
			wantTotal: 0,
		},
		{
			name:      "extra columns ignored",
			input:     "model,input_tokens,output_tokens,notes\ngpt-4o,1000000,1000000,test\n",
			wantRows:  1,
			wantTotal: 12.50,
		},
		{
			name:      "empty csv",
			input:     "",
			wantErr:   true,
			errSubstr: "empty",
		},
		{
			name:      "header only",
			input:     "model,input_tokens,output_tokens\n",
			wantErr:   true,
			errSubstr: "no data rows",
		},
		{
			name:      "unknown model",
			input:     "model,input_tokens,output_tokens\nnot-a-model,100,100\n",
			wantErr:   true,
			errSubstr: "unknown model",
		},
		{
			name:      "negative input tokens",
			input:     "model,input_tokens,output_tokens\ngpt-4o,-1,0\n",
			wantErr:   true,
			errSubstr: "token counts must be >= 0",
		},
		{
			name:      "invalid input tokens",
			input:     "model,input_tokens,output_tokens\ngpt-4o,abc,0\n",
			wantErr:   true,
			errSubstr: "invalid input_tokens",
		},
		{
			name:      "invalid output tokens",
			input:     "model,input_tokens,output_tokens\ngpt-4o,100,xyz\n",
			wantErr:   true,
			errSubstr: "invalid output_tokens",
		},
		{
			name:      "missing columns in row",
			input:     "model,input_tokens,output_tokens\ngpt-4o,100\n",
			wantErr:   true,
			errSubstr: "expected at least 3 columns",
		},
		{
			name:      "empty model",
			input:     "model,input_tokens,output_tokens\n,100,100\n",
			wantErr:   true,
			errSubstr: "model is empty",
		},
		{
			name:      "bad header",
			input:     "wrong,input_tokens,output_tokens\ngpt-4o,100,100\n",
			wantErr:   true,
			errSubstr: "csv header column 1",
		},
		{
			name:      "too few header columns",
			input:     "model,input_tokens\ngpt-4o,100\n",
			wantErr:   true,
			errSubstr: "csv header",
		},
		{
			name:      "large token counts",
			input:     "model,input_tokens,output_tokens\ngpt-4o,100000000,100000000\n",
			wantRows:  1,
			wantTotal: 1250.00, // 100M tokens: 250 input + 1000 output
		},
		{
			name:      "whitespace trimmed",
			input:     "model,input_tokens,output_tokens\n  gpt-4o , 1000000 , 1000000 \n",
			wantRows:  1,
			wantTotal: 12.50,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := EstimateFromCSV(strings.NewReader(tt.input))
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				if tt.errSubstr != "" && !strings.Contains(err.Error(), tt.errSubstr) {
					t.Errorf("error %q should contain %q", err, tt.errSubstr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(got.Rows) != tt.wantRows {
				t.Errorf("rows = %d, want %d", len(got.Rows), tt.wantRows)
			}
			if math.Abs(got.TotalUSD-tt.wantTotal) > 1e-9 {
				t.Errorf("total = %v, want %v", got.TotalUSD, tt.wantTotal)
			}
		})
	}
}
