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
			t.Fatalf("KnownModels not sorted: %q before %q", models[i-1], models[i])
		}
	}
}

// writeJSON is a test helper that writes content to a temp file and returns
// the path.
func writeJSON(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "pricing.json")
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("writing temp file: %v", err)
	}
	return path
}

func TestLoadPricingFile(t *testing.T) {
	tests := []struct {
		name    string
		json    string
		wantErr bool
		errMsg  string
		check   func(t *testing.T)
	}{
		{
			name: "valid override",
			json: `{"gpt-4o": {"input_per_million": 5.00, "output_per_million": 20.00}}`,
			check: func(t *testing.T) {
				t.Helper()
				est, err := EstimateCost("gpt-4o", 1_000_000, 0)
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if math.Abs(est.InputUSD-5.00) > 1e-9 {
					t.Errorf("input USD = %v, want 5.00", est.InputUSD)
				}
			},
		},
		{
			name: "adds new model",
			json: `{"my-model": {"input_per_million": 1.00, "output_per_million": 2.00}}`,
			check: func(t *testing.T) {
				t.Helper()
				est, err := EstimateCost("my-model", 1_000_000, 1_000_000)
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if math.Abs(est.TotalUSD-3.00) > 1e-9 {
					t.Errorf("total = %v, want 3.00", est.TotalUSD)
				}
				// built-in models should still be present
				_, err = EstimateCost("gpt-4o", 100, 100)
				if err != nil {
					t.Errorf("built-in model gpt-4o missing after adding new model")
				}
			},
		},
		{
			name: "normalizes model name to lowercase",
			json: `{"MY-MODEL": {"input_per_million": 1.00, "output_per_million": 2.00}}`,
			check: func(t *testing.T) {
				t.Helper()
				_, err := EstimateCost("my-model", 100, 100)
				if err != nil {
					t.Errorf("lowercase lookup failed for model added as uppercase: %v", err)
				}
			},
		},
		{
			name:    "empty file content",
			json:    `{}`,
			wantErr: true,
			errMsg:  "pricing file is empty",
		},
		{
			name:    "invalid JSON",
			json:    `{not valid json}`,
			wantErr: true,
			errMsg:  "parsing pricing file",
		},
		{
			name:    "negative input price",
			json:    `{"bad": {"input_per_million": -1.0, "output_per_million": 1.0}}`,
			wantErr: true,
			errMsg:  "input_per_million must be >= 0",
		},
		{
			name:    "negative output price",
			json:    `{"bad": {"input_per_million": 1.0, "output_per_million": -1.0}}`,
			wantErr: true,
			errMsg:  "output_per_million must be >= 0",
		},
		{
			name:    "empty model name",
			json:    `{"": {"input_per_million": 1.0, "output_per_million": 1.0}}`,
			wantErr: true,
			errMsg:  "model name must not be empty",
		},
		{
			name:    "whitespace-only model name",
			json:    `{"   ": {"input_per_million": 1.0, "output_per_million": 1.0}}`,
			wantErr: true,
			errMsg:  "model name must not be empty",
		},
		{
			name: "zero prices are valid",
			json: `{"free-model": {"input_per_million": 0, "output_per_million": 0}}`,
			check: func(t *testing.T) {
				t.Helper()
				est, err := EstimateCost("free-model", 1_000_000, 1_000_000)
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if est.TotalUSD != 0 {
					t.Errorf("total = %v, want 0", est.TotalUSD)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ResetCatalog()

			path := writeJSON(t, tt.json)
			err := LoadPricingFile(path)

			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				if tt.errMsg != "" && !containsStr(err.Error(), tt.errMsg) {
					t.Errorf("error = %q, want substring %q", err.Error(), tt.errMsg)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if tt.check != nil {
				tt.check(t)
			}
		})
	}
}

func TestLoadPricingFileEmptyPath(t *testing.T) {
	err := LoadPricingFile("")
	if err == nil {
		t.Fatal("expected error for empty path, got nil")
	}
}

func TestLoadPricingFileMissing(t *testing.T) {
	err := LoadPricingFile("/no/such/file.json")
	if err == nil {
		t.Fatal("expected error for missing file, got nil")
	}
}

func TestResetCatalog(t *testing.T) {
	ResetCatalog()

	// Add a custom model via pricing file.
	path := writeJSON(t, `{"custom": {"input_per_million": 9.99, "output_per_million": 9.99}}`)
	if err := LoadPricingFile(path); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := EstimateCost("custom", 100, 100); err != nil {
		t.Fatal("custom model should exist before reset")
	}

	ResetCatalog()

	if _, err := EstimateCost("custom", 100, 100); err == nil {
		t.Fatal("custom model should not exist after reset")
	}
	// built-in models must still work
	if _, err := EstimateCost("gpt-4o", 100, 100); err != nil {
		t.Fatalf("built-in model missing after reset: %v", err)
	}
}

func TestKnownModelsDynamic(t *testing.T) {
	ResetCatalog()

	before := len(KnownModels())
	path := writeJSON(t, `{"zeta-model": {"input_per_million": 1.0, "output_per_million": 1.0}}`)
	if err := LoadPricingFile(path); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	after := len(KnownModels())
	if after != before+1 {
		t.Errorf("KnownModels count: before=%d, after=%d, want %d", before, after, before+1)
	}

	// Verify the new model appears in the list.
	found := false
	for _, m := range KnownModels() {
		if m == "zeta-model" {
			found = true
		}
	}
	if !found {
		t.Error("zeta-model not in KnownModels after load")
	}

	ResetCatalog()
}

// containsStr is a small helper to check substring presence without importing
// strings in the test file (the package already imports it).
func containsStr(s, substr string) bool {
	return len(s) >= len(substr) && searchStr(s, substr)
}

func searchStr(s, sub string) bool {
	for i := 0; i <= len(s)-len(sub); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
