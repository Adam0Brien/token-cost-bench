package main

import (
	"flag"
	"fmt"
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
	jsonlFile := fs.String("jsonl", "", "path to JSONL file for batch cost estimation")
	if err := fs.Parse(args); err != nil {
		return err
	}

	if *jsonlFile != "" {
		return runJSONL(*jsonlFile)
	}

	est, err := cost.EstimateCost(*model, *inTok, *outTok)
	if err != nil {
		return err
	}
	printEstimate(est)
	return nil
}

func runJSONL(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("opening JSONL file: %w", err)
	}
	defer f.Close()

	result, err := cost.EstimateCostFromJSONL(f)
	if err != nil {
		return err
	}

	for i, est := range result.Estimates {
		if i > 0 {
			fmt.Println("---")
		}
		printEstimate(est)
	}

	for _, e := range result.Errors {
		fmt.Fprintf(os.Stderr, "line %d: %v\n", e.Line, e.Err)
	}

	fmt.Println("===")
	fmt.Printf("requests: %d\n", len(result.Estimates))
	fmt.Printf("errors: %d\n", len(result.Errors))
	fmt.Printf("total_usd: %.6f\n", result.TotalUSD)
	return nil
}

func printEstimate(est cost.Estimate) {
	fmt.Printf("model: %s\n", est.Model)
	fmt.Printf("input_tokens: %d\n", est.InputTokens)
	fmt.Printf("output_tokens: %d\n", est.OutputTokens)
	fmt.Printf("input_usd: %.6f\n", est.InputUSD)
	fmt.Printf("output_usd: %.6f\n", est.OutputUSD)
	fmt.Printf("total_usd: %.6f\n", est.TotalUSD)
}
