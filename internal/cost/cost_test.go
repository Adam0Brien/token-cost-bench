package cost

import (
	"math"
	"os"
	"path/filepath"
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
		if models[i] < models[i-1] {
			t.Fatalf("KnownModels() not sorted: %v", models)
		}
	}
}

// writeTempJSON is a test helper that writes content to a temp file and
// returns the path. The file is cleaned up when the test finishes.
func writeTempJSON(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "pricing.json")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoadPricingFile(t *testing.T) {
	tests := []struct {
		name    string
		json    string
		wantErr string
	}{
		{
			name: "valid override",
			json: `{"gpt-4o": {"input_per_million": 5.00, "output_per_million": 20.00}}`,
		},
		{
			name: "valid new model",
			json: `{"llama-3": {"input_per_million": 0.10, "output_per_million": 0.30}}`,
		},
		{
			name: "valid zero prices",
			json: `{"free-model": {"input_per_million": 0, "output_per_million": 0}}`,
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
			json:    `{"bad": {"input_per_million": -1, "output_per_million": 1}}`,
			wantErr: "input_per_million must be >= 0",
		},
		{
			name:    "negative output price",
			json:    `{"bad": {"input_per_million": 1, "output_per_million": -5}}`,
			wantErr: "output_per_million must be >= 0",
		},
		{
			name:    "empty model name",
			json:    `{"": {"input_per_million": 1, "output_per_million": 1}}`,
			wantErr: "empty model name",
		},
		{
			name:    "whitespace-only model name",
			json:    `{"   ": {"input_per_million": 1, "output_per_million": 1}}`,
			wantErr: "empty model name",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Reset catalog to defaults before each sub-test.
			ResetCatalog()

			path := writeTempJSON(t, tt.json)
			err := LoadPricingFile(path)

			if tt.wantErr != "" {
				if err == nil {
					t.Fatalf("expected error containing %q, got nil", tt.wantErr)
				}
				if got := err.Error(); !contains(got, tt.wantErr) {
					t.Fatalf("error = %q, want substring %q", got, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestLoadPricingFileOverridesExisting(t *testing.T) {
	ResetCatalog()

	path := writeTempJSON(t, `{"gpt-4o": {"input_per_million": 99.00, "output_per_million": 199.00}}`)
	if err := LoadPricingFile(path); err != nil {
		t.Fatal(err)
	}

	est, err := EstimateCost("gpt-4o", 1_000_000, 1_000_000)
	if err != nil {
		t.Fatal(err)
	}
	wantTotal := 99.0 + 199.0
	if math.Abs(est.TotalUSD-wantTotal) > 1e-9 {
		t.Errorf("total = %v, want %v", est.TotalUSD, wantTotal)
	}
}

func TestLoadPricingFileAddsNewModel(t *testing.T) {
	ResetCatalog()

	path := writeTempJSON(t, `{"llama-3": {"input_per_million": 0.10, "output_per_million": 0.30}}`)
	if err := LoadPricingFile(path); err != nil {
		t.Fatal(err)
	}

	est, err := EstimateCost("llama-3", 1_000_000, 1_000_000)
	if err != nil {
		t.Fatal(err)
	}
	wantTotal := 0.10 + 0.30
	if math.Abs(est.TotalUSD-wantTotal) > 1e-9 {
		t.Errorf("total = %v, want %v", est.TotalUSD, wantTotal)
	}

	// Built-in models must still work.
	if _, err := EstimateCost("claude-sonnet-4", 1000, 1000); err != nil {
		t.Fatalf("built-in model broken after load: %v", err)
	}
}

func TestLoadPricingFilePreservesDefaults(t *testing.T) {
	ResetCatalog()

	// Load a file that only adds a new model.
	path := writeTempJSON(t, `{"new-model": {"input_per_million": 1, "output_per_million": 2}}`)
	if err := LoadPricingFile(path); err != nil {
		t.Fatal(err)
	}

	// All three built-in models must still be present.
	for _, m := range []string{"gpt-4o", "claude-sonnet-4", "gemini-2.5-flash"} {
		if _, err := EstimateCost(m, 100, 100); err != nil {
			t.Errorf("built-in model %q missing after load: %v", m, err)
		}
	}
}

func TestLoadPricingFileNotFound(t *testing.T) {
	ResetCatalog()
	err := LoadPricingFile("/tmp/does-not-exist-pricing.json")
	if err == nil {
		t.Fatal("expected error for missing file")
	}
	if got := err.Error(); !contains(got, "reading pricing file") {
		t.Fatalf("error = %q, want substring %q", got, "reading pricing file")
	}
}

func TestResetCatalog(t *testing.T) {
	ResetCatalog()

	// Mutate catalog.
	path := writeTempJSON(t, `{"custom": {"input_per_million": 1, "output_per_million": 1}}`)
	if err := LoadPricingFile(path); err != nil {
		t.Fatal(err)
	}
	if _, err := EstimateCost("custom", 100, 100); err != nil {
		t.Fatal("custom model should exist before reset")
	}

	// Reset and verify custom model is gone.
	ResetCatalog()
	if _, err := EstimateCost("custom", 100, 100); err == nil {
		t.Fatal("custom model should not exist after reset")
	}
}

func TestLoadPricingFileNormalizesCase(t *testing.T) {
	ResetCatalog()

	path := writeTempJSON(t, `{"MY-MODEL": {"input_per_million": 1, "output_per_million": 2}}`)
	if err := LoadPricingFile(path); err != nil {
		t.Fatal(err)
	}
	if _, err := EstimateCost("my-model", 1000, 1000); err != nil {
		t.Fatalf("case-normalized lookup failed: %v", err)
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && searchString(s, substr)
}

func searchString(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
