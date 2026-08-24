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
		if models[i] < models[i-1] {
			t.Fatalf("KnownModels() not sorted: %v", models)
		}
	}
}

// writeTempJSON writes data to a temp file and returns its path.
func writeTempJSON(t *testing.T, data string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "pricing.json")
	if err := os.WriteFile(p, []byte(data), 0644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestLoadPricingFile(t *testing.T) {
	tests := []struct {
		name      string
		json      string
		wantErr   string // substring match; empty = no error
		checkFunc func(t *testing.T)
	}{
		{
			name: "valid file adds new model",
			json: `{"my-model": {"input_per_million": 1.00, "output_per_million": 5.00}}`,
			checkFunc: func(t *testing.T) {
				t.Helper()
				est, err := EstimateCost("my-model", 1_000_000, 1_000_000)
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if math.Abs(est.TotalUSD-6.00) > 1e-9 {
					t.Errorf("total = %v, want 6.00", est.TotalUSD)
				}
			},
		},
		{
			name: "overrides built-in price",
			json: `{"gpt-4o": {"input_per_million": 99.00, "output_per_million": 99.00}}`,
			checkFunc: func(t *testing.T) {
				t.Helper()
				est, err := EstimateCost("gpt-4o", 1_000_000, 0)
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if math.Abs(est.InputUSD-99.00) > 1e-9 {
					t.Errorf("input = %v, want 99.00", est.InputUSD)
				}
			},
		},
		{
			name: "built-in models preserved alongside new",
			json: `{"custom": {"input_per_million": 1.00, "output_per_million": 2.00}}`,
			checkFunc: func(t *testing.T) {
				t.Helper()
				// Built-in claude-sonnet-4 should still be available.
				_, err := EstimateCost("claude-sonnet-4", 100, 100)
				if err != nil {
					t.Fatalf("built-in model missing after load: %v", err)
				}
				// New model also available.
				_, err = EstimateCost("custom", 100, 100)
				if err != nil {
					t.Fatalf("new model missing after load: %v", err)
				}
			},
		},
		{
			name: "normalizes model name case",
			json: `{"MY-MODEL": {"input_per_million": 1.00, "output_per_million": 2.00}}`,
			checkFunc: func(t *testing.T) {
				t.Helper()
				_, err := EstimateCost("my-model", 100, 100)
				if err != nil {
					t.Fatalf("lowered key not found: %v", err)
				}
			},
		},
		{
			name: "zero prices are valid",
			json: `{"free-model": {"input_per_million": 0, "output_per_million": 0}}`,
			checkFunc: func(t *testing.T) {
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
		{
			name:    "empty object",
			json:    `{}`,
			wantErr: "pricing file is empty",
		},
		{
			name:    "negative input price",
			json:    `{"bad": {"input_per_million": -1, "output_per_million": 1}}`,
			wantErr: "input_per_million must be >= 0",
		},
		{
			name:    "negative output price",
			json:    `{"bad": {"input_per_million": 1, "output_per_million": -1}}`,
			wantErr: "output_per_million must be >= 0",
		},
		{
			name:    "invalid JSON",
			json:    `{not json}`,
			wantErr: "parsing pricing file",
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
			ResetCatalog()
			t.Cleanup(ResetCatalog)

			p := writeTempJSON(t, tt.json)
			err := LoadPricingFile(p)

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
			if tt.checkFunc != nil {
				tt.checkFunc(t)
			}
		})
	}
}

func TestLoadPricingFileMissing(t *testing.T) {
	ResetCatalog()
	t.Cleanup(ResetCatalog)

	err := LoadPricingFile("/nonexistent/path.json")
	if err == nil {
		t.Fatal("expected error for missing file")
	}
	if !strings.Contains(err.Error(), "reading pricing file") {
		t.Errorf("error %q does not mention reading", err)
	}
}

func TestResetCatalog(t *testing.T) {
	ResetCatalog()
	t.Cleanup(ResetCatalog)

	// Load a custom model.
	p := writeTempJSON(t, `{"tmp-model": {"input_per_million": 1, "output_per_million": 1}}`)
	if err := LoadPricingFile(p); err != nil {
		t.Fatal(err)
	}
	if _, err := EstimateCost("tmp-model", 100, 100); err != nil {
		t.Fatal("tmp-model should exist after load")
	}

	// Reset should remove it.
	ResetCatalog()
	if _, err := EstimateCost("tmp-model", 100, 100); err == nil {
		t.Fatal("tmp-model should be gone after reset")
	}
}

func TestNoPricingFileDefaultsUnchanged(t *testing.T) {
	t.Parallel()
	// Without loading any file, built-in models should work.
	for _, m := range []string{"gpt-4o", "claude-sonnet-4", "gemini-2.5-flash"} {
		if _, err := EstimateCost(m, 100, 100); err != nil {
			t.Errorf("built-in model %q failed: %v", m, err)
		}
	}
}
