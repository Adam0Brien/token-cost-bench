package main

import (
	"bytes"
	"io"
	"os"
	"strings"
	"testing"
)

// captureStdout runs fn and returns whatever it wrote to stdout.
func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = w
	fn()
	w.Close()
	os.Stdout = old
	var buf bytes.Buffer
	if _, err := io.Copy(&buf, r); err != nil {
		t.Fatal(err)
	}
	return buf.String()
}

func TestRunVerboseOutput(t *testing.T) {
	out := captureStdout(t, func() {
		if err := run([]string{"-model", "gpt-4o", "-input-tokens", "1000", "-output-tokens", "500"}); err != nil {
			t.Fatal(err)
		}
	})

	for _, want := range []string{"model:", "input_tokens:", "output_tokens:", "input_usd:", "output_usd:", "total_usd:"} {
		if !strings.Contains(out, want) {
			t.Errorf("verbose output missing %q; got:\n%s", want, out)
		}
	}
}

func TestRunQuietLongFlag(t *testing.T) {
	out := captureStdout(t, func() {
		if err := run([]string{"-quiet", "-model", "gpt-4o", "-input-tokens", "1000000", "-output-tokens", "1000000"}); err != nil {
			t.Fatal(err)
		}
	})

	trimmed := strings.TrimSpace(out)
	if trimmed != "12.500000" {
		t.Errorf("quiet output = %q, want %q", trimmed, "12.500000")
	}
	if strings.Contains(out, "model:") {
		t.Error("quiet output should not contain verbose labels")
	}
}

func TestRunQuietShortFlag(t *testing.T) {
	out := captureStdout(t, func() {
		if err := run([]string{"-q", "-model", "gemini-2.5-flash", "-input-tokens", "0", "-output-tokens", "0"}); err != nil {
			t.Fatal(err)
		}
	})

	trimmed := strings.TrimSpace(out)
	if trimmed != "0.000000" {
		t.Errorf("quiet output = %q, want %q", trimmed, "0.000000")
	}
}

func TestRunQuietSingleLine(t *testing.T) {
	out := captureStdout(t, func() {
		if err := run([]string{"-q", "-model", "gpt-4o", "-input-tokens", "100", "-output-tokens", "100"}); err != nil {
			t.Fatal(err)
		}
	})

	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 1 {
		t.Errorf("quiet mode should output exactly 1 line, got %d: %v", len(lines), lines)
	}
}

func TestRunErrorStillReturned(t *testing.T) {
	err := run([]string{"-q", "-model", "not-a-model", "-input-tokens", "10", "-output-tokens", "10"})
	if err == nil {
		t.Fatal("expected error for unknown model, got nil")
	}
}
