package browser

import "github.com/s3nik/export-tab-urls/internal/model"

// Browser defines the interface for reading tabs from a specific browser.
type Browser interface {
	// Name returns the browser identifier ("chrome", "firefox", "safari").
	Name() string

	// Available reports whether session data can be found for this browser.
	Available() bool

	// ReadTabs reads all open tabs organized by window.
	ReadTabs() ([]model.Window, error)
}

// All returns all registered browser readers.
func All() []Browser {
	return []Browser{
		&chromeReader{},
		&firefoxReader{},
		&safariReader{},
	}
}

// Get returns a specific browser reader by name, or nil if not found.
func Get(name string) Browser {
	for _, b := range All() {
		if b.Name() == name {
			return b
		}
	}
	return nil
}

// placeholder types — implemented in their respective packages.
// These forward to the actual implementations.

type chromeReader struct{}

func (c *chromeReader) Name() string             { return "chrome" }
func (c *chromeReader) Available() bool           { return chromeImpl.Available() }
func (c *chromeReader) ReadTabs() ([]model.Window, error) { return chromeImpl.ReadTabs() }

type firefoxReader struct{}

func (f *firefoxReader) Name() string             { return "firefox" }
func (f *firefoxReader) Available() bool           { return firefoxImpl.Available() }
func (f *firefoxReader) ReadTabs() ([]model.Window, error) { return firefoxImpl.ReadTabs() }

type safariReader struct{}

func (s *safariReader) Name() string             { return "safari" }
func (s *safariReader) Available() bool           { return safariImpl.Available() }
func (s *safariReader) ReadTabs() ([]model.Window, error) { return safariImpl.ReadTabs() }

// Registration points for implementations.
var (
	chromeImpl  Browser = &stubBrowser{name: "chrome"}
	firefoxImpl Browser = &stubBrowser{name: "firefox"}
	safariImpl  Browser = &stubBrowser{name: "safari"}
)

// RegisterChrome sets the Chrome implementation.
func RegisterChrome(b Browser) { chromeImpl = b }

// RegisterFirefox sets the Firefox implementation.
func RegisterFirefox(b Browser) { firefoxImpl = b }

// RegisterSafari sets the Safari implementation.
func RegisterSafari(b Browser) { safariImpl = b }

// stubBrowser is used when a browser implementation isn't registered yet.
type stubBrowser struct{ name string }

func (s *stubBrowser) Name() string   { return s.name }
func (s *stubBrowser) Available() bool { return false }
func (s *stubBrowser) ReadTabs() ([]model.Window, error) {
	return nil, nil
}
