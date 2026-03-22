package native

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/s3nik/export-tab-urls/internal/format"
	"github.com/s3nik/export-tab-urls/internal/model"
)

// Handle processes a native messaging request and returns a response.
func Handle(raw json.RawMessage) Response {
	var req Request
	if err := json.Unmarshal(raw, &req); err != nil {
		return Response{Status: "error", Error: fmt.Sprintf("invalid request: %v", err)}
	}

	switch req.Action {
	case "ping":
		return Response{Status: "ok", Action: "pong"}

	case "export":
		return handleExport(req.Payload)

	default:
		return Response{Status: "error", Error: fmt.Sprintf("unknown action: %s", req.Action)}
	}
}

func handleExport(payload json.RawMessage) Response {
	var req ExportPayloadRequest
	if err := json.Unmarshal(payload, &req); err != nil {
		return Response{Status: "error", Action: "export", Error: fmt.Sprintf("invalid export payload: %v", err)}
	}

	// Parse the windows data from the extension.
	var windows []model.Window
	if err := json.Unmarshal(req.Windows, &windows); err != nil {
		return Response{Status: "error", Action: "export", Error: fmt.Sprintf("invalid windows data: %v", err)}
	}

	exportPayload := &model.ExportPayload{
		ExportedAt: time.Now(),
		Browser:    "extension",
		Source:     "extension",
		Windows:    windows,
	}

	// TODO: if req.Enrich { run pattern.Analyze() }

	formatName := req.Format
	if formatName == "" {
		formatName = "text"
	}

	formatter, err := format.Get(formatName)
	if err != nil {
		return Response{Status: "error", Action: "export", Error: err.Error()}
	}

	output, err := formatter.Format(exportPayload)
	if err != nil {
		return Response{Status: "error", Action: "export", Error: fmt.Sprintf("formatting: %v", err)}
	}

	return Response{
		Status: "ok",
		Action: "export",
		Data:   ExportResponseData{Formatted: string(output)},
	}
}
