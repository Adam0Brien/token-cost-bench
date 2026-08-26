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
	csvFile := fs.String("csv", "", "path to CSV file with columns: model, input_tokens, output_tokens")
	if err := fs.Parse(args); err != nil {
		return err
	}

	if *csvFile != "" {
		return runCSV(*csvFile)
	}

	est, err := cost.EstimateCost(*model, *inTok, *outTok)
	if err != nil {
		return err
	}
	printEstimate(est)
	return nil
}

func runCSV(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("opening CSV: %w", err)
	}
	defer f.Close()

	result, err := cost.ProcessCSV(f)
	if err != nil {
		return err
	}

	for _, row := range result.Rows {
		if row.Err != nil {
			fmt.Fprintf(os.Stderr, "warning: %v\n", row.Err)
			continue
		}
		printEstimate(row.Estimate)
		fmt.Println("---")
	}

	fmt.Printf("rows_processed: %d\n", result.ValidRows+result.ErrorRows)
	fmt.Printf("rows_valid: %d\n", result.ValidRows)
	fmt.Printf("rows_error: %d\n", result.ErrorRows)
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
