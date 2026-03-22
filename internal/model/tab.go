package model

import "time"

// Tab represents a single browser tab with all available metadata.
type Tab struct {
	// Core identity
	ID         int    `json:"id"`
	URL        string `json:"url"`
	Title      string `json:"title"`
	FavIconURL string `json:"favIconUrl,omitempty"`

	// Position within its window
	WindowID int `json:"windowId"`
	Index    int `json:"index"`

	// State
	Active    bool   `json:"active"`
	Pinned    bool   `json:"pinned"`
	Status    string `json:"status,omitempty"` // "loading", "complete", "unloaded"
	Discarded bool   `json:"discarded,omitempty"`
	Incognito bool   `json:"incognito,omitempty"`

	// Relationships
	GroupID     int `json:"groupId,omitempty"`     // -1 = ungrouped (Chrome convention)
	OpenerTabID int `json:"openerTabId,omitempty"` // ID of tab that opened this one

	// Temporal (populated by extension or inferred from session files)
	LastAccessed time.Time `json:"lastAccessed,omitempty"`

	// Enrichment (populated by pattern/ package after initial read)
	Domain           string   `json:"domain,omitempty"`           // eTLD+1 extracted from URL
	RegisteredDomain string   `json:"registeredDomain,omitempty"` // same as Domain for most cases
	Subdomain        string   `json:"subdomain,omitempty"`        // e.g. "docs" from docs.github.com
	Topics           []string `json:"topics,omitempty"`           // inferred topic labels
}

// TabGroup represents a named tab group (Chrome 89+, Firefox 139+).
type TabGroup struct {
	ID        int    `json:"id"`
	Title     string `json:"title,omitempty"`
	Color     string `json:"color,omitempty"` // grey|blue|red|yellow|green|pink|purple|cyan|orange
	Collapsed bool   `json:"collapsed"`
	WindowID  int    `json:"windowId"`
}

// Window represents a browser window containing tabs and optional tab groups.
type Window struct {
	ID        int        `json:"id"`
	Focused   bool       `json:"focused"`
	Incognito bool       `json:"incognito,omitempty"`
	Tabs      []Tab      `json:"tabs"`
	Groups    []TabGroup `json:"groups,omitempty"`
}
