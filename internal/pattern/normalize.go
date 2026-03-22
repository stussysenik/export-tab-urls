package pattern

import (
	"net/url"
	"strings"

	"golang.org/x/net/publicsuffix"

	"github.com/s3nik/export-tab-urls/internal/model"
)

// NormalizeTabs enriches each tab with parsed URL metadata.
func NormalizeTabs(windows []model.Window) {
	for i := range windows {
		for j := range windows[i].Tabs {
			normalizeTab(&windows[i].Tabs[j])
		}
	}
}

func normalizeTab(t *model.Tab) {
	u, err := url.Parse(t.URL)
	if err != nil || u.Host == "" {
		return
	}

	hostname := u.Hostname()
	t.Domain = hostname

	// Extract eTLD+1 (registered domain).
	registered, err := publicsuffix.EffectiveTLDPlusOne(hostname)
	if err != nil {
		t.RegisteredDomain = hostname
	} else {
		t.RegisteredDomain = registered
	}

	// Extract subdomain.
	if strings.HasSuffix(hostname, t.RegisteredDomain) {
		sub := strings.TrimSuffix(hostname, t.RegisteredDomain)
		sub = strings.TrimSuffix(sub, ".")
		if sub != "" && sub != "www" {
			t.Subdomain = sub
		}
	}
}

// flattenTabs collects all tabs from all windows into a single slice.
func flattenTabs(windows []model.Window) []model.Tab {
	var tabs []model.Tab
	for _, w := range windows {
		tabs = append(tabs, w.Tabs...)
	}
	return tabs
}
