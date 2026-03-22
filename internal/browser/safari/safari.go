package safari

import (
	"fmt"

	"github.com/s3nik/export-tab-urls/internal/browser"
	"github.com/s3nik/export-tab-urls/internal/model"
)

func init() {
	browser.RegisterSafari(&Reader{})
}

// Reader implements browser.Browser for Safari.
type Reader struct{}

func (r *Reader) Name() string { return "safari" }

func (r *Reader) Available() bool {
	if !isMacOS() {
		return false
	}
	// Safari is always installed on macOS, but may not be running.
	// We'll try AppleScript and handle the error gracefully.
	return true
}

func (r *Reader) ReadTabs() ([]model.Window, error) {
	if !isMacOS() {
		return nil, fmt.Errorf("safari is only available on macOS")
	}

	return readTabsViaAppleScript()
}
