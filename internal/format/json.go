package format

import (
	"encoding/json"

	"github.com/s3nik/export-tab-urls/internal/model"
)

// JSONFormatter outputs the full ExportPayload as indented JSON.
type JSONFormatter struct{}

func (f *JSONFormatter) Format(payload *model.ExportPayload) ([]byte, error) {
	return json.MarshalIndent(payload, "", "  ")
}
