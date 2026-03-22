package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/s3nik/export-tab-urls/internal/browser"
	_ "github.com/s3nik/export-tab-urls/internal/browser/chrome"
	_ "github.com/s3nik/export-tab-urls/internal/browser/firefox"
	_ "github.com/s3nik/export-tab-urls/internal/browser/safari"
)

var listBrowser string

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List windows and tab groups (quick inventory)",
	RunE:  runList,
}

func init() {
	listCmd.Flags().StringVarP(&listBrowser, "browser", "b", "all", "chrome, firefox, safari, or all")
	rootCmd.AddCommand(listCmd)
}

func runList(cmd *cobra.Command, args []string) error {
	var browsers []browser.Browser
	if listBrowser == "all" {
		browsers = browser.All()
	} else {
		b := browser.Get(listBrowser)
		if b == nil {
			return fmt.Errorf("unknown browser: %s", listBrowser)
		}
		browsers = []browser.Browser{b}
	}

	for _, b := range browsers {
		if !b.Available() {
			continue
		}

		windows, err := b.ReadTabs()
		if err != nil {
			fmt.Fprintf(os.Stderr, "warning: %s: %v\n", b.Name(), err)
			continue
		}

		totalTabs := 0
		for _, w := range windows {
			totalTabs += len(w.Tabs)
		}

		fmt.Printf("%s: %d windows, %d tabs\n", b.Name(), len(windows), totalTabs)

		for _, w := range windows {
			label := fmt.Sprintf("  Window %d", w.ID)
			if w.Focused {
				label += " (focused)"
			}
			label += fmt.Sprintf(": %d tabs", len(w.Tabs))
			fmt.Println(label)

			if len(w.Groups) > 0 {
				for _, g := range w.Groups {
					fmt.Printf("    Group: %s (%s)\n", g.Title, g.Color)
				}
			}
		}
	}

	return nil
}
