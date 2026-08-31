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
		wantRows   int
		wantTotal  float64
		wantErr    bool
		errContain string
	}{
		{
			name: "single row",
			csv:  "model,input_tokens,output_tokens\ngpt-4o,1000000,1000000\n",
			wantRows:  1,
			wantTotal: 12.50,
		},
		{
			name: "multiple rows different models",
			csv: "model,input_tokens,output_tokens\n" +
				"gpt-4o,1000000,0\n" +
				"claude-sonnet-4,1000000,0\n" +
				"gemini-2.5-flash,1000000,0\n",
			wantRows:  3,
			wantTotal: 2.50 + 3.00 + 0.15,
		},
		{
			name: "zero tokens",
			csv:  "model,input_tokens,output_tokens\ngpt-4o,0,0\n",
			wantRows:  1,
			wantTotal: 0,
		},
		{
			name: "extra columns ignored",
			csv:  "model,input_tokens,output_tokens,notes,cost_center\ngpt-4o,1000000,1000000,test,acme\n",
			wantRows:  1,
			wantTotal: 12.50,
		},
		{
			name: "columns in different order",
			csv:  "output_tokens,model,input_tokens\n1000000,gpt-4o,1000000\n",
			wantRows:  1,
			wantTotal: 12.50,
		},
		{
			name:       "empty CSV",
			csv:        "",
			wantErr:    true,
			errContain: "empty CSV",
		},
		{
			name:       "header only no data",
			csv:        "model,input_tokens,output_tokens\n",
			wantErr:    true,
			errContain: "no data rows",
		},
		{
			name:       "missing model column",
			csv:        "input_tokens,output_tokens\n1000,2000\n",
			wantErr:    true,
			errContain: "missing required CSV columns: model",
		},
		{
			name:       "missing input_tokens column",
			csv:        "model,output_tokens\ngpt-4o,1000\n",
			wantErr:    true,
			errContain: "missing required CSV columns: input_tokens",
		},
		{
			name:       "missing output_tokens column",
			csv:        "model,input_tokens\ngpt-4o,1000\n",
			wantErr:    true,
			errContain: "missing required CSV columns: output_tokens",
		},
		{
			name:       "unknown model",
			csv:        "model,input_tokens,output_tokens\nnot-a-model,100,200\n",
			wantErr:    true,
			errContain: "unknown model",
		},
		{
			name:       "invalid input_tokens non-numeric",
			csv:        "model,input_tokens,output_tokens\ngpt-4o,abc,200\n",
			wantErr:    true,
			errContain: "invalid input_tokens",
		},
		{
			name:       "invalid output_tokens non-numeric",
			csv:        "model,input_tokens,output_tokens\ngpt-4o,100,xyz\n",
			wantErr:    true,
			errContain: "invalid output_tokens",
		},
		{
			name:       "negative input tokens",
			csv:        "model,input_tokens,output_tokens\ngpt-4o,-1,0\n",
			wantErr:    true,
			errContain: "token counts must be >= 0",
		},
		{
			name:       "negative output tokens",
			csv:        "model,input_tokens,output_tokens\ngpt-4o,0,-5\n",
			wantErr:    true,
			errContain: "token counts must be >= 0",
		},
		{
			name:       "too few columns in row",
			csv:        "model,input_tokens,output_tokens\ngpt-4o,100\n",
			wantErr:    true,
			errContain: "not enough columns",
		},
		{
			name:       "empty model field",
			csv:        "model,input_tokens,output_tokens\n,100,200\n",
			wantErr:    true,
			errContain: "model is empty",
		},
		{
			name: "large token counts",
			csv:  "model,input_tokens,output_tokens\ngpt-4o,1000000000,500000000\n",
			wantRows:  1,
			wantTotal: (1_000_000_000.0/1_000_000)*2.50 + (500_000_000.0/1_000_000)*10.00,
		},
		{
			name: "whitespace in values",
			csv:  "model, input_tokens , output_tokens\n gpt-4o , 1000000 , 1000000 \n",
			wantRows:  1,
			wantTotal: 12.50,
		},
		{
			name: "case insensitive model",
			csv:  "model,input_tokens,output_tokens\nGPT-4O,1000000,0\n",
			wantRows:  1,
			wantTotal: 2.50,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := EstimateCostFromCSV(strings.NewReader(tt.csv))
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				if tt.errContain != "" && !strings.Contains(err.Error(), tt.errContain) {
					t.Errorf("error %q does not contain %q", err.Error(), tt.errContain)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(got.Estimates) != tt.wantRows {
				t.Errorf("got %d estimates, want %d", len(got.Estimates), tt.wantRows)
			}
			if math.Abs(got.TotalUSD-tt.wantTotal) > 1e-9 {
				t.Errorf("total = %v, want %v", got.TotalUSD, tt.wantTotal)
			}
		})
	}
}
