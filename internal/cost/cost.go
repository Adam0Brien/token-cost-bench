package cost

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
)

// defaultCatalog holds the built-in prices so ResetCatalog can restore them.
var defaultCatalog = map[string]ModelPrice{
	"gpt-4o": {
		InputPerMillion:  2.50,
		OutputPerMillion: 10.00,
	},
	"claude-sonnet-4": {
		InputPerMillion:  3.00,
		OutputPerMillion: 15.00,
	},
	"gemini-2.5-flash": {
		InputPerMillion:  0.15,
		OutputPerMillion: 0.60,
	},
}

// catalog is the active price table. It starts as a copy of defaultCatalog and
// can be extended or overridden by LoadPricingFile.
var catalog = copyMap(defaultCatalog)

// ModelPrice is USD per million input/output tokens.
type ModelPrice struct {
	InputPerMillion  float64 `json:"input_per_million"`
	OutputPerMillion float64 `json:"output_per_million"`
}

// Estimate is the cost of a single request in USD.
type Estimate struct {
	Model        string
	InputTokens  int
	OutputTokens int
	InputUSD     float64
	OutputUSD    float64
	TotalUSD     float64
}

// KnownModels returns catalog keys in sorted order.
func KnownModels() []string {
	keys := make([]string, 0, len(catalog))
	for k := range catalog {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// LoadPricingFile reads a JSON pricing file and merges its entries into the
// catalog, overriding any built-in prices that share the same key. The file
// must contain a JSON object mapping model names to ModelPrice objects:
//
//	{
//	  "gpt-4o": {"input_per_million": 3.00, "output_per_million": 12.00},
//	  "my-model": {"input_per_million": 1.00, "output_per_million": 5.00}
//	}
func LoadPricingFile(path string) error {
	if path == "" {
		return fmt.Errorf("pricing file path must not be empty")
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("reading pricing file: %w", err)
	}

	var prices map[string]ModelPrice
	if err := json.Unmarshal(data, &prices); err != nil {
		return fmt.Errorf("parsing pricing file: %w", err)
	}

	if len(prices) == 0 {
		return fmt.Errorf("pricing file is empty (no models defined)")
	}

	for name, p := range prices {
		if strings.TrimSpace(name) == "" {
			return fmt.Errorf("model name must not be empty")
		}
		if p.InputPerMillion < 0 {
			return fmt.Errorf("model %q: input_per_million must be >= 0 (got %v)", name, p.InputPerMillion)
		}
		if p.OutputPerMillion < 0 {
			return fmt.Errorf("model %q: output_per_million must be >= 0 (got %v)", name, p.OutputPerMillion)
		}
	}

	for name, p := range prices {
		catalog[strings.ToLower(strings.TrimSpace(name))] = p
	}
	return nil
}

// ResetCatalog restores the catalog to its built-in defaults. Useful in tests.
func ResetCatalog() {
	catalog = copyMap(defaultCatalog)
}

// copyMap returns a shallow copy of m.
func copyMap(m map[string]ModelPrice) map[string]ModelPrice {
	out := make(map[string]ModelPrice, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}

// EstimateCost computes USD cost for a model and token counts.
func EstimateCost(model string, inputTokens, outputTokens int) (Estimate, error) {
	if inputTokens < 0 || outputTokens < 0 {
		return Estimate{}, fmt.Errorf("token counts must be >= 0")
	}
	key := strings.ToLower(strings.TrimSpace(model))
	price, ok := catalog[key]
	if !ok {
		return Estimate{}, fmt.Errorf("unknown model %q (known: %s)", model, strings.Join(KnownModels(), ", "))
	}
	in := float64(inputTokens) / 1_000_000 * price.InputPerMillion
	out := float64(outputTokens) / 1_000_000 * price.OutputPerMillion
	return Estimate{
		Model:        key,
		InputTokens:  inputTokens,
		OutputTokens: outputTokens,
		InputUSD:     in,
		OutputUSD:    out,
		TotalUSD:     in + out,
	}, nil
}
