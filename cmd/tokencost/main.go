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

	var quiet bool
	fs.BoolVar(&quiet, "quiet", false, "output only the total cost as a plain number")
	fs.BoolVar(&quiet, "q", false, "output only the total cost as a plain number (shorthand)")

	if err := fs.Parse(args); err != nil {
		return err
	}

	est, err := cost.EstimateCost(*model, *inTok, *outTok)
	if err != nil {
		return err
	}

	if quiet {
		fmt.Printf("%.6f\n", est.TotalUSD)
		return nil
	}

	fmt.Printf("model: %s\n", est.Model)
	fmt.Printf("input_tokens: %d\n", est.InputTokens)
	fmt.Printf("output_tokens: %d\n", est.OutputTokens)
	fmt.Printf("input_usd: %.6f\n", est.InputUSD)
	fmt.Printf("output_usd: %.6f\n", est.OutputUSD)
	fmt.Printf("total_usd: %.6f\n", est.TotalUSD)
	return nil
}
