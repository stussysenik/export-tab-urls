package main

import (
	"os"

	"github.com/s3nik/export-tab-urls/cmd"
)

// Set at build time via -ldflags.
var version = "dev"

func main() {
	cmd.SetVersion(version)
	if err := cmd.Execute(); err != nil {
		os.Exit(1)
	}
}
