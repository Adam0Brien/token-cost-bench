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
		if models[i-1] >= models[i] {
			t.Fatalf("KnownModels() not sorted: %q >= %q", models[i-1], models[i])
		}
	}
}

// writeTempJSON is a test helper that writes content to a temp file and
// returns the path.
func writeTempJSON(t *testing.T, content string) string {
	t.Helper()
	dir := t.TempDir()
	p := filepath.Join(dir, "pricing.json")
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestLoadPricingFile(t *testing.T) {
	tests := []struct {
		name    string
		json    string
		wantErr string
	}{
		{
			name:    "empty path",
			json:    "", // won't be used
			wantErr: "pricing file path must not be empty",
		},
		{
			name:    "invalid json",
			json:    `{not json}`,
			wantErr: "parsing pricing file",
		},
		{
			name:    "empty object",
			json:    `{}`,
			wantErr: "contains no models",
		},
		{
			name:    "negative input price",
			json:    `{"bad-model": {"input_per_million": -1.0, "output_per_million": 5.0}}`,
			wantErr: "input_per_million must be >= 0",
		},
		{
			name:    "negative output price",
			json:    `{"bad-model": {"input_per_million": 1.0, "output_per_million": -5.0}}`,
			wantErr: "output_per_million must be >= 0",
		},
		{
			name:    "empty model name",
			json:    `{"": {"input_per_million": 1.0, "output_per_million": 5.0}}`,
			wantErr: "empty model name",
		},
		{
			name: "valid new model",
			json: `{"llama-3": {"input_per_million": 0.50, "output_per_million": 1.00}}`,
		},
		{
			name: "override existing model",
			json: `{"gpt-4o": {"input_per_million": 5.00, "output_per_million": 20.00}}`,
		},
		{
			name: "zero prices are valid",
			json: `{"free-model": {"input_per_million": 0, "output_per_million": 0}}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ResetCatalog()

			var err error
			if tt.name == "empty path" {
				err = LoadPricingFile("")
			} else {
				p := writeTempJSON(t, tt.json)
				err = LoadPricingFile(p)
			}

			if tt.wantErr != "" {
				if err == nil {
					t.Fatalf("expected error containing %q, got nil", tt.wantErr)
				}
				if !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("error %q does not contain %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestLoadPricingFileNotFound(t *testing.T) {
	ResetCatalog()
	err := LoadPricingFile("/nonexistent/pricing.json")
	if err == nil {
		t.Fatal("expected error for missing file")
	}
	if !strings.Contains(err.Error(), "reading pricing file") {
		t.Fatalf("error %q does not mention reading pricing file", err)
	}
}

func TestLoadPricingFileOverridesPrice(t *testing.T) {
	ResetCatalog()
	p := writeTempJSON(t, `{"gpt-4o": {"input_per_million": 99.00, "output_per_million": 199.00}}`)
	if err := LoadPricingFile(p); err != nil {
		t.Fatal(err)
	}

	est, err := EstimateCost("gpt-4o", 1_000_000, 1_000_000)
	if err != nil {
		t.Fatal(err)
	}
	want := 99.0 + 199.0
	if math.Abs(est.TotalUSD-want) > 1e-9 {
		t.Errorf("total = %v, want %v", est.TotalUSD, want)
	}
}

func TestLoadPricingFileAddsNewModel(t *testing.T) {
	ResetCatalog()
	p := writeTempJSON(t, `{"my-custom-model": {"input_per_million": 1.00, "output_per_million": 2.00}}`)
	if err := LoadPricingFile(p); err != nil {
		t.Fatal(err)
	}

	est, err := EstimateCost("my-custom-model", 1_000_000, 1_000_000)
	if err != nil {
		t.Fatal(err)
	}
	want := 3.0
	if math.Abs(est.TotalUSD-want) > 1e-9 {
		t.Errorf("total = %v, want %v", est.TotalUSD, want)
	}

	// Built-in models still work.
	if _, err := EstimateCost("gpt-4o", 100, 100); err != nil {
		t.Fatalf("built-in model should still work: %v", err)
	}
}

func TestResetCatalog(t *testing.T) {
	ResetCatalog()
	p := writeTempJSON(t, `{"temp-model": {"input_per_million": 1.00, "output_per_million": 2.00}}`)
	if err := LoadPricingFile(p); err != nil {
		t.Fatal(err)
	}

	// temp-model should be known.
	if _, err := EstimateCost("temp-model", 100, 100); err != nil {
		t.Fatal("temp-model should exist after load")
	}

	ResetCatalog()

	// temp-model should be gone.
	if _, err := EstimateCost("temp-model", 100, 100); err == nil {
		t.Fatal("temp-model should not exist after ResetCatalog")
	}

	// Built-in model should be restored.
	est, err := EstimateCost("gpt-4o", 1_000_000, 1_000_000)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(est.TotalUSD-12.50) > 1e-9 {
		t.Errorf("total = %v, want 12.50 (built-in default)", est.TotalUSD)
	}
}

func TestKnownModelsReflectsLoaded(t *testing.T) {
	ResetCatalog()
	p := writeTempJSON(t, `{"aaa-first-model": {"input_per_million": 1.00, "output_per_million": 2.00}}`)
	if err := LoadPricingFile(p); err != nil {
		t.Fatal(err)
	}

	models := KnownModels()
	if models[0] != "aaa-first-model" {
		t.Errorf("expected aaa-first-model first in sorted list, got %q", models[0])
	}
	ResetCatalog()
}
