// Package main implements the goplaces CLI entrypoint.
package main

import (
	"os"

	"github.com/steipete/goplaces/internal/cli"
)

var exit = os.Exit

func main() {
	exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))
}
