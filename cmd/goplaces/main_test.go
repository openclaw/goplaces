package main

import (
	"os"
	"testing"
)

func TestMainExitCode(t *testing.T) {
	prevExit := exit
	prevArgs := os.Args
	defer func() {
		exit = prevExit
		os.Args = prevArgs
	}()

	gotCode := -1
	exit = func(code int) { gotCode = code }
	os.Args = []string{"goplaces", "--version"}

	main()
	if gotCode != 0 {
		t.Fatalf("expected exit code 0, got %d", gotCode)
	}
}
