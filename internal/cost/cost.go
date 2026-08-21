package cost

import (
	"fmt"
	"strings"
)

// Prices are illustrative USD per 1M tokens. Keep this table as the single
// source of truth for known models.
var catalog = map[string]ModelPrice{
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

// ModelPrice is USD per million input/output tokens.
type ModelPrice struct {
	InputPerMillion  float64
	OutputPerMillion float64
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

// KnownModels returns catalog keys in a stable order.
func KnownModels() []string {
	return []string{"gpt-4o", "claude-sonnet-4", "gemini-2.5-flash"}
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
