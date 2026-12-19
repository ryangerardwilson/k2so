package main

import (
	"os"

	"github.com/ryangerardwilson/k2so/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args, os.Stdout, os.Stderr))
}
