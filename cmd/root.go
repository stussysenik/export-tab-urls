package cmd

import (
	"github.com/spf13/cobra"
)

var (
	verbose bool
	quiet   bool
)

var rootCmd = &cobra.Command{
	Use:   "export-tab-urls",
	Short: "Export browser tabs with rich metadata",
	Long:  "A cross-platform, multi-browser tool to batch-export all browser tab URLs with rich metadata including window grouping, tab groups, domain clustering, temporal patterns, and topic inference.",
}

func Execute() error {
	return rootCmd.Execute()
}

func SetVersion(v string) {
	rootCmd.Version = v
}

func init() {
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "verbose output")
	rootCmd.PersistentFlags().BoolVarP(&quiet, "quiet", "q", false, "suppress non-essential output")
}
