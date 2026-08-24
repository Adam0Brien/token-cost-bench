package main

import (
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		args    []string
		wantErr string
	}{
		{
			name: "default flags",
			args: []string{"--input-tokens", "1000", "--output-tokens", "500"},
		},
		{
			name: "json format single model",
			args: []string{"--model", "claude-sonnet-4", "--input-tokens", "1000", "--output-tokens", "500", "--format", "json"},
		},
		{
			name: "compare text",
			args: []string{"--compare", "--input-tokens", "1000000", "--output-tokens", "1000000"},
		},
		{
			name: "compare json",
			args: []string{"--compare", "--input-tokens", "1000000", "--output-tokens", "1000000", "--format", "json"},
		},
		{
			name: "compare ignores model flag",
			args: []string{"--compare", "--model", "gpt-4o", "--input-tokens", "100", "--output-tokens", "100"},
		},
		{
			name:    "unknown format",
			args:    []string{"--format", "xml", "--input-tokens", "10", "--output-tokens", "10"},
			wantErr: "unknown format",
		},
		{
			name:    "unknown model",
			args:    []string{"--model", "nope", "--input-tokens", "10", "--output-tokens", "10"},
			wantErr: "unknown model",
		},
		{
			name:    "negative tokens",
			args:    []string{"--input-tokens", "-1", "--output-tokens", "10"},
			wantErr: "token counts must be >= 0",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := run(tt.args)
			if tt.wantErr != "" {
				if err == nil {
					t.Fatalf("expected error containing %q, got nil", tt.wantErr)
				}
				if !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("error %q does not contain %q", err.Error(), tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}
