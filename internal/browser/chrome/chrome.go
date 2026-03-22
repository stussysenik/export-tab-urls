package chrome

import (
	"fmt"
	"os"
	"sort"

	"github.com/s3nik/export-tab-urls/internal/browser"
	"github.com/s3nik/export-tab-urls/internal/model"
)

func init() {
	browser.RegisterChrome(&Reader{})
}

// Reader implements browser.Browser for Google Chrome.
type Reader struct{}

func (r *Reader) Name() string { return "chrome" }

func (r *Reader) Available() bool {
	files, err := findSessionFiles()
	if err != nil {
		return false
	}
	return len(files) > 0
}

func (r *Reader) ReadTabs() ([]model.Window, error) {
	files, err := findSessionFiles()
	if err != nil {
		return nil, fmt.Errorf("finding chrome session files: %w", err)
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("no chrome session files found in %s", sessionsDir())
	}

	// Sort by modification time descending — most recent first.
	sort.Slice(files, func(i, j int) bool {
		si, _ := os.Stat(files[i])
		sj, _ := os.Stat(files[j])
		if si == nil || sj == nil {
			return false
		}
		return si.ModTime().After(sj.ModTime())
	})

	// Try the most recent session file first.
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			continue
		}

		windows, err := parseSessionFile(data)
		if err != nil {
			continue
		}

		if len(windows) > 0 {
			return windows, nil
		}
	}

	return nil, fmt.Errorf("could not parse any chrome session files")
}
