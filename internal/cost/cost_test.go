package cost

import (
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEstimateCost(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		model        string
		in           int
		out          int
		wantTotal    float64
		wantErr      bool
		wantModelKey string
	}{
		{
			name:         "gpt-4o one million in and out",
			model:        "gpt-4o",
			in:           1_000_000,
			out:          1_000_000,
			wantTotal:    12.50,
			wantModelKey: "gpt-4o",
		},
		{
			name:         "normalizes model case",
			model:        "GPT-4O",
			in:           1_000_000,
			out:          0,
			wantTotal:    2.50,
			wantModelKey: "gpt-4o",
		},
		{
			name:         "zero tokens",
			model:        "gemini-2.5-flash",
			in:           0,
			out:          0,
			wantTotal:    0,
			wantModelKey: "gemini-2.5-flash",
		},
		{
			name:    "unknown model",
			model:   "not-a-model",
			in:      10,
			out:     10,
			wantErr: true,
		},
		{
			name:    "negative input",
			model:   "gpt-4o",
			in:      -1,
			out:     0,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := EstimateCost(tt.model, tt.in, tt.out)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.Model != tt.wantModelKey {
				t.Errorf("model = %q, want %q", got.Model, tt.wantModelKey)
			}
			if math.Abs(got.TotalUSD-tt.wantTotal) > 1e-9 {
				t.Errorf("total = %v, want %v", got.TotalUSD, tt.wantTotal)
			}
		})
	}
}

func TestKnownModelsNotEmpty(t *testing.T) {
	t.Parallel()
	if len(KnownModels()) == 0 {
		t.Fatal("KnownModels() is empty")
	}
}

func TestKnownModelsSorted(t *testing.T) {
	t.Parallel()
	models := KnownModels()
	for i := 1; i < len(models); i++ {
		if models[i-1] > models[i] {
			t.Fatalf("KnownModels() not sorted: %q > %q", models[i-1], models[i])
		}
	}
}

func writeTemp(t *testing.T, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "pricing.json")
	if err := os.WriteFile(p, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestLoadPricingFile(t *testing.T) {
	tests := []struct {
		name       string
		json       string
		wantErr    string
		checkModel string
		wantInput  float64
		wantOutput float64
	}{
		{
			name: "override existing model",
			json: `{"gpt-4o": {"input_per_million": 5.00, "output_per_million": 20.00}}`,
			checkModel: "gpt-4o",
			wantInput:  5.00,
			wantOutput: 20.00,
		},
		{
			name: "add new model",
			json: `{"llama-3": {"input_per_million": 0.10, "output_per_million": 0.30}}`,
			checkModel: "llama-3",
			wantInput:  0.10,
			wantOutput: 0.30,
		},
		{
			name: "normalizes model name case",
			json: `{"GPT-5": {"input_per_million": 1.00, "output_per_million": 2.00}}`,
			checkModel: "gpt-5",
			wantInput:  1.00,
			wantOutput: 2.00,
		},
		{
			name:    "empty object",
			json:    `{}`,
			wantErr: "pricing file is empty",
		},
		{
			name:    "invalid JSON",
			json:    `{not json}`,
			wantErr: "parsing pricing file",
		},
		{
			name:    "negative input price",
			json:    `{"bad": {"input_per_million": -1, "output_per_million": 0}}`,
			wantErr: "input_per_million must be >= 0",
		},
		{
			name:    "negative output price",
			json:    `{"bad": {"input_per_million": 0, "output_per_million": -1}}`,
			wantErr: "output_per_million must be >= 0",
		},
		{
			name:    "empty model name",
			json:    `{"": {"input_per_million": 1, "output_per_million": 2}}`,
			wantErr: "empty model name",
		},
		{
			name:    "whitespace-only model name",
			json:    `{"  ": {"input_per_million": 1, "output_per_million": 2}}`,
			wantErr: "empty model name",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ResetCatalog()
			p := writeTemp(t, tt.json)
			err := LoadPricingFile(p)

			if tt.wantErr != "" {
				if err == nil {
					t.Fatalf("expected error containing %q, got nil", tt.wantErr)
				}
				if !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("error = %q, want substring %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			est, err := EstimateCost(tt.checkModel, 1_000_000, 1_000_000)
			if err != nil {
				t.Fatalf("EstimateCost(%q): %v", tt.checkModel, err)
			}
			if math.Abs(est.InputUSD-tt.wantInput) > 1e-9 {
				t.Errorf("input_usd = %v, want %v", est.InputUSD, tt.wantInput)
			}
			if math.Abs(est.OutputUSD-tt.wantOutput) > 1e-9 {
				t.Errorf("output_usd = %v, want %v", est.OutputUSD, tt.wantOutput)
			}
		})
	}
}

func TestLoadPricingFileMissing(t *testing.T) {
	ResetCatalog()
	err := LoadPricingFile("/nonexistent/pricing.json")
	if err == nil {
		t.Fatal("expected error for missing file")
	}
	if !strings.Contains(err.Error(), "reading pricing file") {
		t.Fatalf("error = %q, want 'reading pricing file'", err)
	}
}

func TestLoadPricingFilePreservesBuiltins(t *testing.T) {
	ResetCatalog()
	p := writeTemp(t, `{"llama-3": {"input_per_million": 0.10, "output_per_million": 0.30}}`)
	if err := LoadPricingFile(p); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Built-in model should still work.
	if _, err := EstimateCost("gpt-4o", 100, 100); err != nil {
		t.Fatalf("built-in model gpt-4o broken after load: %v", err)
	}
}

func TestResetCatalog(t *testing.T) {
	ResetCatalog()
	p := writeTemp(t, `{"custom-model": {"input_per_million": 1, "output_per_million": 2}}`)
	if err := LoadPricingFile(p); err != nil {
		t.Fatal(err)
	}
	if _, err := EstimateCost("custom-model", 100, 100); err != nil {
		t.Fatal("custom-model should exist after load")
	}
	ResetCatalog()
	if _, err := EstimateCost("custom-model", 100, 100); err == nil {
		t.Fatal("custom-model should not exist after ResetCatalog")
	}
}

func TestLoadPricingFileZeroPricesAllowed(t *testing.T) {
	ResetCatalog()
	p := writeTemp(t, `{"free-model": {"input_per_million": 0, "output_per_million": 0}}`)
	if err := LoadPricingFile(p); err != nil {
		t.Fatalf("zero prices should be valid: %v", err)
	}
	est, err := EstimateCost("free-model", 1_000_000, 1_000_000)
	if err != nil {
		t.Fatal(err)
	}
	if est.TotalUSD != 0 {
		t.Errorf("total = %v, want 0", est.TotalUSD)
	}
}
