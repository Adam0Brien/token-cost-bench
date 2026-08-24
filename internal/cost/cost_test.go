package cost

import (
	"math"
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

func TestEstimateAll(t *testing.T) {
	t.Parallel()

	t.Run("returns all models sorted by total", func(t *testing.T) {
		t.Parallel()
		results, err := EstimateAll(1_000_000, 1_000_000)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(results) != len(KnownModels()) {
			t.Fatalf("got %d results, want %d", len(results), len(KnownModels()))
		}
		// verify sorted ascending by TotalUSD
		for i := 1; i < len(results); i++ {
			if results[i].TotalUSD < results[i-1].TotalUSD {
				t.Errorf("results not sorted: [%d].TotalUSD=%v < [%d].TotalUSD=%v",
					i, results[i].TotalUSD, i-1, results[i-1].TotalUSD)
			}
		}
		// cheapest should be gemini
		if results[0].Model != "gemini-2.5-flash" {
			t.Errorf("cheapest model = %q, want gemini-2.5-flash", results[0].Model)
		}
	})

	t.Run("negative tokens", func(t *testing.T) {
		t.Parallel()
		_, err := EstimateAll(-1, 100)
		if err == nil {
			t.Fatal("expected error for negative tokens")
		}
	})

	t.Run("zero tokens", func(t *testing.T) {
		t.Parallel()
		results, err := EstimateAll(0, 0)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		for _, r := range results {
			if r.TotalUSD != 0 {
				t.Errorf("model %q: total = %v, want 0", r.Model, r.TotalUSD)
			}
		}
	})
}

func TestKnownModelsNotEmpty(t *testing.T) {
	t.Parallel()
	if len(KnownModels()) == 0 {
		t.Fatal("KnownModels() is empty")
	}
}
