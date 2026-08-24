package cost

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
)

// defaultCatalog holds the built-in illustrative prices (USD per 1M tokens).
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

// catalog is the active price table. It starts as a copy of defaultCatalog
// and may be extended or overridden by LoadPricingFile.
var catalog map[string]ModelPrice

func init() {
	ResetCatalog()
}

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

// LoadPricingFile reads a JSON pricing file and merges the entries into
// the active catalog. Existing models are overridden; new models are added.
// The file must contain a JSON object mapping model names to prices:
//
//	{
//	  "gpt-4o": { "input_per_million": 2.50, "output_per_million": 10.00 }
//	}
func LoadPricingFile(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("reading pricing file: %w", err)
	}

	var prices map[string]ModelPrice
	if err := json.Unmarshal(data, &prices); err != nil {
		return fmt.Errorf("parsing pricing file: %w", err)
	}

	if len(prices) == 0 {
		return fmt.Errorf("pricing file is empty: no models defined")
	}

	for name, p := range prices {
		key := strings.ToLower(strings.TrimSpace(name))
		if key == "" {
			return fmt.Errorf("pricing file contains an empty model name")
		}
		if p.InputPerMillion < 0 {
			return fmt.Errorf("model %q: input_per_million must be >= 0 (got %v)", key, p.InputPerMillion)
		}
		if p.OutputPerMillion < 0 {
			return fmt.Errorf("model %q: output_per_million must be >= 0 (got %v)", key, p.OutputPerMillion)
		}
		catalog[key] = p
	}
	return nil
}

// ResetCatalog restores the catalog to the built-in defaults.
func ResetCatalog() {
	catalog = make(map[string]ModelPrice, len(defaultCatalog))
	for k, v := range defaultCatalog {
		catalog[k] = v
	}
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
