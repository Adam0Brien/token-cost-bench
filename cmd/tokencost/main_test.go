package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunStdout(t *testing.T) {
	// Capture stdout by redirecting os.Stdout.
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	err := run([]string{"--model", "gpt-4o", "--input-tokens", "1000", "--output-tokens", "500"})

	w.Close()
	os.Stdout = old

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	buf := make([]byte, 4096)
	n, _ := r.Read(buf)
	out := string(buf[:n])

	if !strings.Contains(out, "model: gpt-4o") {
		t.Errorf("expected model line, got: %s", out)
	}
	if !strings.Contains(out, "total_usd:") {
		t.Errorf("expected total_usd line, got: %s", out)
	}
}

func TestRunOutputLongFlag(t *testing.T) {
	dir := t.TempDir()
	outFile := filepath.Join(dir, "result.txt")

	err := run([]string{"--model", "gpt-4o", "--input-tokens", "1000", "--output-tokens", "500", "--output", outFile})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	data, err := os.ReadFile(outFile)
	if err != nil {
		t.Fatalf("failed to read output file: %v", err)
	}

	out := string(data)
	if !strings.Contains(out, "model: gpt-4o") {
		t.Errorf("expected model line in file, got: %s", out)
	}
	if !strings.Contains(out, "total_usd:") {
		t.Errorf("expected total_usd line in file, got: %s", out)
	}
}

func TestRunOutputShortFlag(t *testing.T) {
	dir := t.TempDir()
	outFile := filepath.Join(dir, "result.txt")

	err := run([]string{"--model", "gpt-4o", "--input-tokens", "1000", "--output-tokens", "500", "-o", outFile})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	data, err := os.ReadFile(outFile)
	if err != nil {
		t.Fatalf("failed to read output file: %v", err)
	}

	if !strings.Contains(string(data), "model: gpt-4o") {
		t.Errorf("expected model line in file, got: %s", data)
	}
}

func TestRunOutputBadPath(t *testing.T) {
	err := run([]string{"--model", "gpt-4o", "--input-tokens", "1000", "--output-tokens", "500", "--output", "/nonexistent/dir/file.txt"})
	if err == nil {
		t.Fatal("expected error for bad output path, got nil")
	}
}

func TestRunUnknownModel(t *testing.T) {
	err := run([]string{"--model", "not-a-model", "--input-tokens", "1000", "--output-tokens", "500"})
	if err == nil {
		t.Fatal("expected error for unknown model, got nil")
	}
}
