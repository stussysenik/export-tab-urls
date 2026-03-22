package cmd

import (
	"fmt"
	"os"
	"time"

	"github.com/atotto/clipboard"
	"github.com/spf13/cobra"

	"github.com/s3nik/export-tab-urls/internal/browser"
	_ "github.com/s3nik/export-tab-urls/internal/browser/chrome"  // register Chrome reader
	_ "github.com/s3nik/export-tab-urls/internal/browser/firefox" // register Firefox reader
	_ "github.com/s3nik/export-tab-urls/internal/browser/safari"  // register Safari reader
	"github.com/s3nik/export-tab-urls/internal/format"
	"github.com/s3nik/export-tab-urls/internal/model"
	"github.com/s3nik/export-tab-urls/internal/pattern"
)

var (
	exportFormat     string
	exportBrowser    string
	exportClipboard  bool
	exportEnrich     bool
	exportOutput     string
	exportActiveOnly bool
	exportWindow     int
	exportGroup      string
)

var exportCmd = &cobra.Command{
	Use:   "export",
	Short: "Export browser tabs with metadata",
	Long:  "Read all open browser tabs and export them in the specified format with optional pattern enrichment.",
	RunE:  runExport,
}

func init() {
	exportCmd.Flags().StringVarP(&exportFormat, "format", "f", "text", "output format: text, json, markdown, csv")
	exportCmd.Flags().StringVarP(&exportBrowser, "browser", "b", "all", "browser to read: chrome, firefox, safari, all")
	exportCmd.Flags().BoolVarP(&exportClipboard, "clipboard", "c", false, "copy output to clipboard")
	exportCmd.Flags().BoolVar(&exportEnrich, "enrich", false, "run pattern detection (domain clustering, topic inference, etc.)")
	exportCmd.Flags().StringVarP(&exportOutput, "output", "o", "", "write output to file (default: stdout)")
	exportCmd.Flags().BoolVar(&exportActiveOnly, "active-only", false, "only export active tabs")
	exportCmd.Flags().IntVar(&exportWindow, "window", 0, "filter to specific window ID")
	exportCmd.Flags().StringVar(&exportGroup, "group", "", "filter to specific tab group name")

	rootCmd.AddCommand(exportCmd)
}

func runExport(cmd *cobra.Command, args []string) error {
	// Determine which browsers to read.
	var browsers []browser.Browser
	if exportBrowser == "all" {
		browsers = browser.All()
	} else {
		b := browser.Get(exportBrowser)
		if b == nil {
			return fmt.Errorf("unknown browser: %s", exportBrowser)
		}
		browsers = []browser.Browser{b}
	}

	// Read tabs from all selected browsers.
	var allWindows []model.Window
	var browserName string

	for _, b := range browsers {
		if !b.Available() {
			if !quiet {
				fmt.Fprintf(os.Stderr, "skipping %s: not available\n", b.Name())
			}
			continue
		}

		windows, err := b.ReadTabs()
		if err != nil {
			if !quiet {
				fmt.Fprintf(os.Stderr, "warning: %s: %v\n", b.Name(), err)
			}
			continue
		}

		allWindows = append(allWindows, windows...)
		if browserName == "" {
			browserName = b.Name()
		} else {
			browserName = "multiple"
		}
	}

	if len(allWindows) == 0 {
		return fmt.Errorf("no tabs found from any browser")
	}

	// Apply filters.
	allWindows = filterWindows(allWindows)

	// Build the export payload.
	payload := &model.ExportPayload{
		ExportedAt: time.Now(),
		Browser:    browserName,
		Source:     "standalone",
		Windows:    allWindows,
	}

	if exportEnrich {
		payload.Analysis = pattern.Analyze(allWindows)
	}

	// Format output.
	formatter, err := format.Get(exportFormat)
	if err != nil {
		return err
	}

	output, err := formatter.Format(payload)
	if err != nil {
		return fmt.Errorf("formatting: %w", err)
	}

	// Write output.
	if exportClipboard {
		if err := clipboard.WriteAll(string(output)); err != nil {
			return fmt.Errorf("writing to clipboard: %w", err)
		}
		if !quiet {
			fmt.Fprintf(os.Stderr, "copied to clipboard (%d bytes)\n", len(output))
		}
		return nil
	}

	if exportOutput != "" {
		if err := os.WriteFile(exportOutput, output, 0644); err != nil {
			return fmt.Errorf("writing to file: %w", err)
		}
		if !quiet {
			fmt.Fprintf(os.Stderr, "written to %s (%d bytes)\n", exportOutput, len(output))
		}
		return nil
	}

	// Default: stdout.
	_, err = os.Stdout.Write(output)
	return err
}

func filterWindows(windows []model.Window) []model.Window {
	var result []model.Window

	for _, w := range windows {
		// Filter by window ID.
		if exportWindow != 0 && w.ID != exportWindow {
			continue
		}

		// Filter tabs within the window.
		var filteredTabs []model.Tab
		for _, tab := range w.Tabs {
			if exportActiveOnly && !tab.Active {
				continue
			}
			if exportGroup != "" {
				// Check if tab belongs to the named group.
				matched := false
				for _, g := range w.Groups {
					if g.ID == tab.GroupID && g.Title == exportGroup {
						matched = true
						break
					}
				}
				if !matched {
					continue
				}
			}
			filteredTabs = append(filteredTabs, tab)
		}

		if len(filteredTabs) > 0 {
			filtered := w
			filtered.Tabs = filteredTabs
			result = append(result, filtered)
		}
	}

	return result
}
