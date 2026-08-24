package cost

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
)

// builtinCatalog holds the compiled-in prices. These are used when no
// external pricing file is supplied.
var builtinCatalog = map[string]ModelPrice{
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

// catalog is the active price table. It starts as a copy of builtinCatalog
// and may be extended or overridden by LoadPricingFile.
var catalog map[string]ModelPrice

func init() {
	catalog = copyPrices(builtinCatalog)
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

// LoadPricingFile reads a JSON pricing file and merges it into the catalog.
// The file must contain a JSON object mapping model names to prices:
//
//	{
//	  "gpt-4o": {"input_per_million": 2.50, "output_per_million": 10.00},
//	  "my-model": {"input_per_million": 1.00, "output_per_million": 5.00}
//	}
//
// Models in the file override built-in prices for the same key.
// New models are added to the catalog.
func LoadPricingFile(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("reading pricing file: %w", err)
	}

	var filePrices map[string]ModelPrice
	if err := json.Unmarshal(data, &filePrices); err != nil {
		return fmt.Errorf("parsing pricing file: %w", err)
	}

	if len(filePrices) == 0 {
		return fmt.Errorf("pricing file is empty: no models defined")
	}

	for name, price := range filePrices {
		name = strings.ToLower(strings.TrimSpace(name))
		if name == "" {
			return fmt.Errorf("pricing file contains an empty model name")
		}
		if price.InputPerMillion < 0 {
			return fmt.Errorf("model %q: input_per_million must be >= 0 (got %v)", name, price.InputPerMillion)
		}
		if price.OutputPerMillion < 0 {
			return fmt.Errorf("model %q: output_per_million must be >= 0 (got %v)", name, price.OutputPerMillion)
		}
	}

	// Merge: start from built-in, overlay file prices.
	merged := copyPrices(builtinCatalog)
	for name, price := range filePrices {
		merged[strings.ToLower(strings.TrimSpace(name))] = price
	}
	catalog = merged
	return nil
}

// resetCatalog restores the catalog to built-in defaults. Exported for
// testing only.
func ResetCatalog() {
	catalog = copyPrices(builtinCatalog)
}

func copyPrices(src map[string]ModelPrice) map[string]ModelPrice {
	dst := make(map[string]ModelPrice, len(src))
	for k, v := range src {
		dst[k] = v
	}
	return dst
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
