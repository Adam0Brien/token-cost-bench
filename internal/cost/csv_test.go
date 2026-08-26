package cost

import (
	"math"
	"strings"
	"testing"
)

func TestProcessCSV_ValidMultipleRows(t *testing.T) {
	t.Parallel()
	input := `model,input_tokens,output_tokens
gpt-4o,1000000,500000
claude-sonnet-4,200000,100000
gemini-2.5-flash,1000000,1000000
`
	result, err := ProcessCSV(strings.NewReader(input))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.ValidRows != 3 {
		t.Errorf("valid rows = %d, want 3", result.ValidRows)
	}
	if result.ErrorRows != 0 {
		t.Errorf("error rows = %d, want 0", result.ErrorRows)
	}
	// gpt-4o: 1M*2.50/1M + 500K*10.00/1M = 2.50 + 5.00 = 7.50
	// claude-sonnet-4: 200K*3.00/1M + 100K*15.00/1M = 0.60 + 1.50 = 2.10
	// gemini-2.5-flash: 1M*0.15/1M + 1M*0.60/1M = 0.15 + 0.60 = 0.75
	// total = 10.35
	wantTotal := 10.35
	if math.Abs(result.TotalUSD-wantTotal) > 1e-9 {
		t.Errorf("total = %v, want %v", result.TotalUSD, wantTotal)
	}
}

func TestProcessCSV_SingleRow(t *testing.T) {
	t.Parallel()
	input := `model,input_tokens,output_tokens
gpt-4o,1000000,1000000
`
	result, err := ProcessCSV(strings.NewReader(input))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.ValidRows != 1 {
		t.Errorf("valid rows = %d, want 1", result.ValidRows)
	}
	wantTotal := 12.50
	if math.Abs(result.TotalUSD-wantTotal) > 1e-9 {
		t.Errorf("total = %v, want %v", result.TotalUSD, wantTotal)
	}
}

func TestProcessCSV_ZeroTokens(t *testing.T) {
	t.Parallel()
	input := `model,input_tokens,output_tokens
gpt-4o,0,0
`
	result, err := ProcessCSV(strings.NewReader(input))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.ValidRows != 1 {
		t.Errorf("valid rows = %d, want 1", result.ValidRows)
	}
	if result.TotalUSD != 0 {
		t.Errorf("total = %v, want 0", result.TotalUSD)
	}
}

func TestProcessCSV_ExtraColumns(t *testing.T) {
	t.Parallel()
	input := `model,input_tokens,output_tokens,extra_col
gpt-4o,1000000,1000000,ignored
`
	result, err := ProcessCSV(strings.NewReader(input))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.ValidRows != 1 {
		t.Errorf("valid rows = %d, want 1", result.ValidRows)
	}
}

func TestProcessCSV_EmptyFile(t *testing.T) {
	t.Parallel()
	_, err := ProcessCSV(strings.NewReader(""))
	if err == nil {
		t.Fatal("expected error for empty file")
	}
	if !strings.Contains(err.Error(), "empty CSV") {
		t.Errorf("error = %q, want mention of empty CSV", err.Error())
	}
}

func TestProcessCSV_HeaderOnly(t *testing.T) {
	t.Parallel()
	_, err := ProcessCSV(strings.NewReader("model,input_tokens,output_tokens\n"))
	if err == nil {
		t.Fatal("expected error for header-only CSV")
	}
	if !strings.Contains(err.Error(), "no data rows") {
		t.Errorf("error = %q, want mention of no data rows", err.Error())
	}
}

func TestProcessCSV_InvalidHeader(t *testing.T) {
	t.Parallel()
	_, err := ProcessCSV(strings.NewReader("wrong,headers,here\nfoo,1,2\n"))
	if err == nil {
		t.Fatal("expected error for invalid header")
	}
	if !strings.Contains(err.Error(), "header") {
		t.Errorf("error = %q, want mention of header", err.Error())
	}
}

func TestProcessCSV_TooFewHeaderColumns(t *testing.T) {
	t.Parallel()
	_, err := ProcessCSV(strings.NewReader("model,input_tokens\n"))
	if err == nil {
		t.Fatal("expected error for too few header columns")
	}
}

func TestProcessCSV_UnknownModel(t *testing.T) {
	t.Parallel()
	input := `model,input_tokens,output_tokens
gpt-4o,1000000,1000000
unknown-model,500,500
`
	result, err := ProcessCSV(strings.NewReader(input))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.ValidRows != 1 {
		t.Errorf("valid rows = %d, want 1", result.ValidRows)
	}
	if result.ErrorRows != 1 {
		t.Errorf("error rows = %d, want 1", result.ErrorRows)
	}
	// Only the valid gpt-4o row contributes to total
	wantTotal := 12.50
	if math.Abs(result.TotalUSD-wantTotal) > 1e-9 {
		t.Errorf("total = %v, want %v", result.TotalUSD, wantTotal)
	}
}

func TestProcessCSV_InvalidTokenCount(t *testing.T) {
	t.Parallel()
	input := `model,input_tokens,output_tokens
gpt-4o,abc,1000
`
	result, err := ProcessCSV(strings.NewReader(input))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.ValidRows != 0 {
		t.Errorf("valid rows = %d, want 0", result.ValidRows)
	}
	if result.ErrorRows != 1 {
		t.Errorf("error rows = %d, want 1", result.ErrorRows)
	}
}

func TestProcessCSV_NegativeTokenCount(t *testing.T) {
	t.Parallel()
	input := `model,input_tokens,output_tokens
gpt-4o,-100,1000
`
	result, err := ProcessCSV(strings.NewReader(input))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.ValidRows != 0 {
		t.Errorf("valid rows = %d, want 0", result.ValidRows)
	}
	if result.ErrorRows != 1 {
		t.Errorf("error rows = %d, want 1", result.ErrorRows)
	}
}

func TestProcessCSV_MissingColumns(t *testing.T) {
	t.Parallel()
	input := `model,input_tokens,output_tokens
gpt-4o,1000
`
	result, err := ProcessCSV(strings.NewReader(input))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.ErrorRows != 1 {
		t.Errorf("error rows = %d, want 1", result.ErrorRows)
	}
}

func TestProcessCSV_EmptyModel(t *testing.T) {
	t.Parallel()
	input := `model,input_tokens,output_tokens
,1000,2000
`
	result, err := ProcessCSV(strings.NewReader(input))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.ErrorRows != 1 {
		t.Errorf("error rows = %d, want 1", result.ErrorRows)
	}
}

func TestProcessCSV_MixedValidAndInvalid(t *testing.T) {
	t.Parallel()
	input := `model,input_tokens,output_tokens
gpt-4o,1000000,0
bad-model,100,100
claude-sonnet-4,500000,500000
gpt-4o,abc,100
`
	result, err := ProcessCSV(strings.NewReader(input))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.ValidRows != 2 {
		t.Errorf("valid rows = %d, want 2", result.ValidRows)
	}
	if result.ErrorRows != 2 {
		t.Errorf("error rows = %d, want 2", result.ErrorRows)
	}
	if len(result.Rows) != 4 {
		t.Errorf("total rows = %d, want 4", len(result.Rows))
	}
	// gpt-4o: 1M*2.50/1M = 2.50
	// claude-sonnet-4: 500K*3.00/1M + 500K*15.00/1M = 1.50 + 7.50 = 9.00
	// total = 11.50
	wantTotal := 11.50
	if math.Abs(result.TotalUSD-wantTotal) > 1e-9 {
		t.Errorf("total = %v, want %v", result.TotalUSD, wantTotal)
	}
}

func TestProcessCSV_WhitespaceHandling(t *testing.T) {
	t.Parallel()
	input := `model,input_tokens,output_tokens
 gpt-4o , 1000000 , 1000000
`
	result, err := ProcessCSV(strings.NewReader(input))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.ValidRows != 1 {
		t.Errorf("valid rows = %d, want 1", result.ValidRows)
	}
}

func TestProcessCSV_CaseInsensitiveHeader(t *testing.T) {
	t.Parallel()
	input := `Model,Input_Tokens,Output_Tokens
gpt-4o,1000000,1000000
`
	result, err := ProcessCSV(strings.NewReader(input))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.ValidRows != 1 {
		t.Errorf("valid rows = %d, want 1", result.ValidRows)
	}
}
