package model

import "time"

// ExportPayload is the top-level envelope for all exported data.
type ExportPayload struct {
	ExportedAt time.Time `json:"exportedAt"`
	Browser    string    `json:"browser"`          // "chrome", "firefox", "safari", "all"
	Source     string    `json:"source"`            // "extension" or "standalone"
	Windows    []Window  `json:"windows"`
	Analysis   *AnalysisReport `json:"analysis,omitempty"` // populated when --enrich is true
}
