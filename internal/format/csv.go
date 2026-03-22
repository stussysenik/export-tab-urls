package format

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"strings"

	"github.com/s3nik/export-tab-urls/internal/model"
)

// CSVFormatter outputs tabs as CSV rows with headers.
type CSVFormatter struct{}

func (f *CSVFormatter) Format(payload *model.ExportPayload) ([]byte, error) {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)

	// Header row.
	header := []string{
		"window_id", "index", "title", "url",
		"pinned", "active", "group_name", "group_color",
		"domain", "topics",
	}
	if err := w.Write(header); err != nil {
		return nil, err
	}

	// Build group lookup.
	for _, win := range payload.Windows {
		groupMap := make(map[int]model.TabGroup)
		for _, g := range win.Groups {
			groupMap[g.ID] = g
		}

		for _, tab := range win.Tabs {
			groupName := ""
			groupColor := ""
			if g, ok := groupMap[tab.GroupID]; ok {
				groupName = g.Title
				groupColor = g.Color
			}

			row := []string{
				fmt.Sprintf("%d", tab.WindowID),
				fmt.Sprintf("%d", tab.Index),
				tab.Title,
				tab.URL,
				fmt.Sprintf("%t", tab.Pinned),
				fmt.Sprintf("%t", tab.Active),
				groupName,
				groupColor,
				tab.Domain,
				strings.Join(tab.Topics, ";"),
			}
			if err := w.Write(row); err != nil {
				return nil, err
			}
		}
	}

	w.Flush()
	return buf.Bytes(), w.Error()
}
