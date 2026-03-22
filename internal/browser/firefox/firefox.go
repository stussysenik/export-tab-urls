package firefox

import (
	"fmt"
	"os"
	"time"

	"github.com/s3nik/export-tab-urls/internal/browser"
	"github.com/s3nik/export-tab-urls/internal/model"
)

func init() {
	browser.RegisterFirefox(&Reader{})
}

// Reader implements browser.Browser for Mozilla Firefox.
type Reader struct{}

func (r *Reader) Name() string { return "firefox" }

func (r *Reader) Available() bool {
	file, err := findSessionFile()
	if err != nil {
		return false
	}
	return file != ""
}

func (r *Reader) ReadTabs() ([]model.Window, error) {
	file, err := findSessionFile()
	if err != nil {
		return nil, fmt.Errorf("finding firefox session file: %w", err)
	}
	if file == "" {
		return nil, fmt.Errorf("no firefox session file found")
	}

	data, err := os.ReadFile(file)
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", file, err)
	}

	jsonData, err := decompressMozlz4(data)
	if err != nil {
		return nil, fmt.Errorf("decompressing %s: %w", file, err)
	}

	return parseSessionJSON(jsonData)
}

func millisToTime(ms int64) time.Time {
	return time.UnixMilli(ms)
}
