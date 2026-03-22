package firefox

import (
	"encoding/binary"
	"encoding/json"
	"fmt"

	"github.com/pierrec/lz4/v4"

	"github.com/s3nik/export-tab-urls/internal/model"
)

// Mozilla's mozlz4 format:
//   - 8 bytes magic: "mozLz40\0"
//   - 4 bytes: uncompressed size (little-endian uint32)
//   - remaining: LZ4 block-compressed data (NOT frame format)

const mozlz4Magic = "mozLz40\x00"

// decompressMozlz4 decompresses a mozlz4 file to its JSON content.
func decompressMozlz4(data []byte) ([]byte, error) {
	if len(data) < 12 {
		return nil, fmt.Errorf("file too small for mozlz4")
	}

	if string(data[:8]) != mozlz4Magic {
		return nil, fmt.Errorf("not a mozlz4 file (bad magic)")
	}

	uncompressedSize := binary.LittleEndian.Uint32(data[8:12])
	compressed := data[12:]

	out := make([]byte, uncompressedSize)
	n, err := lz4.UncompressBlock(compressed, out)
	if err != nil {
		return nil, fmt.Errorf("lz4 decompress: %w", err)
	}

	return out[:n], nil
}

// Firefox sessionstore.jsonlz4 JSON structure (simplified):
//
//	{
//	  "windows": [
//	    {
//	      "tabs": [
//	        {
//	          "entries": [
//	            { "url": "...", "title": "..." }
//	          ],
//	          "index": 2,          // 1-based index into entries (current page)
//	          "pinned": false,
//	          "hidden": false,
//	          "lastAccessed": 1711123200000
//	        }
//	      ]
//	    }
//	  ]
//	}

type sessionData struct {
	Windows []sessionWindow `json:"windows"`
}

type sessionWindow struct {
	Tabs []sessionTab `json:"tabs"`
}

type sessionTab struct {
	Entries      []sessionEntry `json:"entries"`
	Index        int            `json:"index"` // 1-based
	Pinned       bool           `json:"pinned"`
	Hidden       bool           `json:"hidden"`
	LastAccessed int64          `json:"lastAccessed"` // milliseconds since epoch
	GroupID      int            `json:"groupId"`
}

type sessionEntry struct {
	URL   string `json:"url"`
	Title string `json:"title"`
}

// parseSessionJSON parses the decompressed sessionstore JSON into model.Window slices.
func parseSessionJSON(jsonData []byte) ([]model.Window, error) {
	var session sessionData
	if err := json.Unmarshal(jsonData, &session); err != nil {
		return nil, fmt.Errorf("parsing session JSON: %w", err)
	}

	var windows []model.Window
	for winIdx, sWin := range session.Windows {
		w := model.Window{
			ID: winIdx + 1,
		}

		for tabIdx, sTab := range sWin.Tabs {
			if sTab.Hidden {
				continue
			}
			if len(sTab.Entries) == 0 {
				continue
			}

			// Firefox's index is 1-based; get the current navigation entry.
			entryIdx := sTab.Index - 1
			if entryIdx < 0 || entryIdx >= len(sTab.Entries) {
				entryIdx = len(sTab.Entries) - 1
			}
			entry := sTab.Entries[entryIdx]

			if entry.URL == "" || entry.URL == "about:blank" || entry.URL == "about:newtab" ||
				entry.URL == "about:home" || entry.URL == "about:privatebrowsing" {
				continue
			}

			tab := model.Tab{
				ID:       tabIdx + 1,
				URL:      entry.URL,
				Title:    entry.Title,
				WindowID: winIdx + 1,
				Index:    tabIdx,
				Pinned:   sTab.Pinned,
				Active:   sTab.Index == tabIdx+1 && tabIdx == 0, // rough heuristic
				Status:   "complete",
				GroupID:  sTab.GroupID,
			}

			if sTab.LastAccessed > 0 {
				tab.LastAccessed = millisToTime(sTab.LastAccessed)
			}

			w.Tabs = append(w.Tabs, tab)
		}

		if len(w.Tabs) > 0 {
			windows = append(windows, w)
		}
	}

	return windows, nil
}
