package native

import "encoding/json"

// Request is the message sent from the browser extension to the native host.
type Request struct {
	Action  string          `json:"action"`
	Payload json.RawMessage `json:"payload,omitempty"`
}

// ExportPayloadRequest is the payload for an "export" action.
type ExportPayloadRequest struct {
	Format  string          `json:"format"`
	Enrich  bool            `json:"enrich"`
	Windows json.RawMessage `json:"windows"`
}

// Response is the message sent from the native host back to the extension.
type Response struct {
	Status string      `json:"status"` // "ok" or "error"
	Action string      `json:"action"`
	Data   interface{} `json:"data,omitempty"`
	Error  string      `json:"error,omitempty"`
}

// ExportResponseData is returned for a successful export.
type ExportResponseData struct {
	Formatted string `json:"formatted"`
}
