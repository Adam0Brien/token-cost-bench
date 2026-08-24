package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"os"

	"github.com/Adam0Brien/token-cost-bench/internal/cost"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	fs := flag.NewFlagSet("tokencost", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	model := fs.String("model", "gpt-4o", "model id (gpt-4o, claude-sonnet-4, gemini-2.5-flash)")
	inTok := fs.Int("input-tokens", 0, "input token count")
	outTok := fs.Int("output-tokens", 0, "output token count")
	format := fs.String("format", "text", "output format: text or json")
	compare := fs.Bool("compare", false, "estimate cost for all known models, sorted by total_usd")
	if err := fs.Parse(args); err != nil {
		return err
	}

	if *format != "text" && *format != "json" {
		return fmt.Errorf("unknown format %q (supported: text, json)", *format)
	}

	if *compare {
		return runCompare(*inTok, *outTok, *format)
	}
	return runSingle(*model, *inTok, *outTok, *format)
}

// round10 rounds to 10 decimal places to avoid float noise in JSON output.
func round10(f float64) float64 {
	return math.Round(f*1e10) / 1e10
}

func runSingle(model string, inTok, outTok int, format string) error {
	est, err := cost.EstimateCost(model, inTok, outTok)
	if err != nil {
		return err
	}
	if format == "json" {
		return printJSON(est)
	}
	printText(est)
	return nil
}

func runCompare(inTok, outTok int, format string) error {
	results, err := cost.EstimateAll(inTok, outTok)
	if err != nil {
		return err
	}
	if format == "json" {
		return printJSON(results)
	}
	for i, est := range results {
		if i > 0 {
			fmt.Println("---")
		}
		printText(est)
	}
	return nil
}

func printText(est cost.Estimate) {
	fmt.Printf("model: %s\n", est.Model)
	fmt.Printf("input_tokens: %d\n", est.InputTokens)
	fmt.Printf("output_tokens: %d\n", est.OutputTokens)
	fmt.Printf("input_usd: %.6f\n", est.InputUSD)
	fmt.Printf("output_usd: %.6f\n", est.OutputUSD)
	fmt.Printf("total_usd: %.6f\n", est.TotalUSD)
}

func printJSON(v any) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}
