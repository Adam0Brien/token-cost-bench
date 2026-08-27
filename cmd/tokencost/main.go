package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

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

	var output string
	fs.StringVar(&output, "output", "", "write results to file instead of stdout")
	fs.StringVar(&output, "o", "", "write results to file instead of stdout (shorthand)")

	if err := fs.Parse(args); err != nil {
		return err
	}

	est, err := cost.EstimateCost(*model, *inTok, *outTok)
	if err != nil {
		return err
	}

	var buf strings.Builder
	fmt.Fprintf(&buf, "model: %s\n", est.Model)
	fmt.Fprintf(&buf, "input_tokens: %d\n", est.InputTokens)
	fmt.Fprintf(&buf, "output_tokens: %d\n", est.OutputTokens)
	fmt.Fprintf(&buf, "input_usd: %.6f\n", est.InputUSD)
	fmt.Fprintf(&buf, "output_usd: %.6f\n", est.OutputUSD)
	fmt.Fprintf(&buf, "total_usd: %.6f\n", est.TotalUSD)

	if output != "" {
		return os.WriteFile(output, []byte(buf.String()), 0644)
	}
	_, err = fmt.Print(buf.String())
	return err
}
