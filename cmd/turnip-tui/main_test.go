package main

import (
	"bytes"
	"errors"
	"os"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestRunReturnsConfigError(t *testing.T) {
	var stderr bytes.Buffer
	code := run([]string{"--min-price=-1"}, &stderr)
	if code != 1 {
		t.Fatalf("expected exit code 1, got %d", code)
	}
	if !strings.Contains(stderr.String(), "config error:") {
		t.Fatalf("expected config error output, got %q", stderr.String())
	}
}

func TestRunReturnsRuntimeError(t *testing.T) {
	orig := runProgram
	t.Cleanup(func() { runProgram = orig })

	runProgram = func(_ tea.Model) error {
		return errors.New("boom")
	}

	var stderr bytes.Buffer
	code := run([]string{"--sound-file=does-not-exist.mp3"}, &stderr)
	if code != 1 {
		t.Fatalf("expected exit code 1, got %d", code)
	}
	if !strings.Contains(stderr.String(), "runtime error: boom") {
		t.Fatalf("expected runtime error output, got %q", stderr.String())
	}
}

func TestRunSuccess(t *testing.T) {
	orig := runProgram
	t.Cleanup(func() { runProgram = orig })

	runProgram = func(_ tea.Model) error {
		return nil
	}

	var stderr bytes.Buffer
	code := run([]string{"--sound-file=does-not-exist.mp3"}, &stderr)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}
	if stderr.Len() != 0 {
		t.Fatalf("expected no stderr output, got %q", stderr.String())
	}
}

func TestMainInvokesExitWithRunCode(t *testing.T) {
	origProgram := runProgram
	origExit := exitProcess
	origArgs := os.Args
	t.Cleanup(func() {
		runProgram = origProgram
		exitProcess = origExit
		os.Args = origArgs
	})

	runProgram = func(_ tea.Model) error { return nil }
	var gotCode int
	exitProcess = func(code int) { gotCode = code }
	os.Args = []string{"turnip-tui", "--sound-file=does-not-exist.mp3"}

	main()
	if gotCode != 0 {
		t.Fatalf("expected main to exit with 0, got %d", gotCode)
	}
}
