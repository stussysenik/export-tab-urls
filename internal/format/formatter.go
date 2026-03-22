package format

import (
	"fmt"

	"github.com/s3nik/export-tab-urls/internal/model"
)

// Formatter formats an ExportPayload into a byte representation.
type Formatter interface {
	Format(payload *model.ExportPayload) ([]byte, error)
}

// Get returns a Formatter by name.
func Get(name string) (Formatter, error) {
	switch name {
	case "text":
		return &TextFormatter{}, nil
	case "json":
		return &JSONFormatter{}, nil
	case "markdown":
		return &MarkdownFormatter{}, nil
	case "csv":
		return &CSVFormatter{}, nil
	default:
		return nil, fmt.Errorf("unsupported format: %s (available: text, json, markdown, csv)", name)
	}
}
