package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/ALutz273/hmc-cli/cmd"
)

// version is set at build time via -ldflags "-X main.version=..." (see Makefile).
var version = "dev"

func main() {
	cmd.SetVersion(version)

	if err := cmd.Execute(); err != nil {
		// Some errors already start with "error: "; print the prefix exactly once
		fmt.Fprintln(os.Stderr, "error: "+strings.TrimPrefix(err.Error(), "error: "))
		os.Exit(1)
	}
}
