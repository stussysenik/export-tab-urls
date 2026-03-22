package chrome

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"strings"
	"unicode/utf16"

	"github.com/s3nik/export-tab-urls/internal/model"
)

// SNSS v3 file format:
//
// Header: "SNSS" (4 bytes) + version (4 bytes LE int32, value=3)
//
// Then a series of commands:
//   - size (2 bytes LE uint16; if 0, followed by 4 bytes LE uint32)
//   - type (1 byte)
//   - payload (size-1 bytes)
//
// Command types in SNSS v3:
//   Type 1: UpdateTabNavigation — contains Pickle-serialized navigation entry:
//       [pickle_size(4)] [tab_id(4)] [nav_index(4)] [url_len(4)] [url(utf8)]
//       [pad to 4] [title_len(4, in utf16 units)] [title(utf16le)] [pad] [more data...]
//   Type 4: CreateTab — registers a tab:
//       [tab_id(4)] [nav_index(4)] [timestamp(8)]
//       The tab belongs to the most recently created window.
//   Type 6: SetExtensionAppID — extension data:
//       [pickle_size(4)] [tab_id(4)] [ext_id_len(4)] [ext_id(utf8)]
//   Type 9: CreateWindow — creates a window:
//       [pickle_size(4)] [first_tab_id(4)] [?(4)] [window_id(4)] [timestamp(8)] [more data...]
//   Type 255: EndOfSession marker

const snssSignature = "SNSS"

// snssTab accumulates data across multiple commands for a single tab.
type snssTab struct {
	id         int
	windowID   int
	tabIndex   int // order of creation within its window
	url        string
	title      string
	navEntries map[int]navEntry
}

type navEntry struct {
	url   string
	title string
}

// parseSessionFile reads an SNSS v3 file and returns tabs organized by window.
func parseSessionFile(data []byte) ([]model.Window, error) {
	r := bytes.NewReader(data)

	sig := make([]byte, 4)
	if _, err := io.ReadFull(r, sig); err != nil {
		return nil, fmt.Errorf("reading signature: %w", err)
	}
	if string(sig) != snssSignature {
		return nil, fmt.Errorf("not an SNSS file (got %q)", string(sig))
	}

	var version int32
	if err := binary.Read(r, binary.LittleEndian, &version); err != nil {
		return nil, fmt.Errorf("reading version: %w", err)
	}

	tabs := make(map[int]*snssTab)
	currentWindowID := 0
	tabCountInWindow := make(map[int]int) // window_id -> next tab index

	for {
		cmdType, payload, err := readCommand(r)
		if err != nil {
			break
		}

		switch cmdType {
		case 1: // UpdateTabNavigation
			parseNavEntry(payload, tabs)

		case 4: // CreateTab
			if len(payload) >= 4 {
				tabID := int(binary.LittleEndian.Uint32(payload[0:4]))
				t := getOrCreateTab(tabs, tabID)
				t.windowID = currentWindowID
				t.tabIndex = tabCountInWindow[currentWindowID]
				tabCountInWindow[currentWindowID]++
			}

		case 9: // CreateWindow
			if len(payload) >= 16 {
				// First tab in the window is at payload[4:8].
				firstTabID := int(binary.LittleEndian.Uint32(payload[4:8]))
				windowID := int(binary.LittleEndian.Uint32(payload[12:16]))
				currentWindowID = windowID

				// Assign the first tab to this window.
				t := getOrCreateTab(tabs, firstTabID)
				t.windowID = windowID
				t.tabIndex = tabCountInWindow[windowID]
				tabCountInWindow[windowID]++
			}
		}
	}

	return buildWindows(tabs), nil
}

func readCommand(r *bytes.Reader) (cmdType byte, payload []byte, err error) {
	var sizeField uint16
	if err := binary.Read(r, binary.LittleEndian, &sizeField); err != nil {
		return 0, nil, err
	}

	var size int
	if sizeField == 0 {
		var largeSize uint32
		if err := binary.Read(r, binary.LittleEndian, &largeSize); err != nil {
			return 0, nil, err
		}
		size = int(largeSize)
	} else {
		size = int(sizeField)
	}

	if size < 1 {
		return 0, nil, fmt.Errorf("invalid command size: %d", size)
	}

	cmdByte, err := r.ReadByte()
	if err != nil {
		return 0, nil, err
	}

	payloadSize := size - 1
	if payloadSize <= 0 {
		return cmdByte, nil, nil
	}

	payload = make([]byte, payloadSize)
	if _, err := io.ReadFull(r, payload); err != nil {
		return 0, nil, err
	}

	return cmdByte, payload, nil
}

func getOrCreateTab(tabs map[int]*snssTab, id int) *snssTab {
	if t, ok := tabs[id]; ok {
		return t
	}
	t := &snssTab{
		id:         id,
		navEntries: make(map[int]navEntry),
	}
	tabs[id] = t
	return t
}

// parseNavEntry extracts URL and title from a Type 1 (UpdateTabNavigation) command.
//
// Payload layout:
//   [0:4]  pickle_size (uint32 LE)
//   [4:8]  tab_id (uint32 LE)
//   [8:12] nav_index (uint32 LE)
//   [12:16] url_length (uint32 LE)
//   [16:16+url_len] url (UTF-8)
//   align to 4 bytes
//   [next 4 bytes] title_length in UTF-16 code units
//   [next title_len*2 bytes] title (UTF-16LE)
func parseNavEntry(payload []byte, tabs map[int]*snssTab) {
	if len(payload) < 16 {
		return
	}

	tabID := int(binary.LittleEndian.Uint32(payload[4:8]))
	navIdx := int(binary.LittleEndian.Uint32(payload[8:12]))
	urlLen := int(binary.LittleEndian.Uint32(payload[12:16]))

	if urlLen < 0 || 16+urlLen > len(payload) {
		return
	}

	url := string(payload[16 : 16+urlLen])

	// Advance past URL and align to 4 bytes.
	offset := alignTo4(16 + urlLen)

	// Read title (UTF-16LE, length-prefixed).
	title := ""
	if offset+4 <= len(payload) {
		titleLen := int(binary.LittleEndian.Uint32(payload[offset : offset+4]))
		offset += 4
		byteLen := titleLen * 2
		if titleLen > 0 && offset+byteLen <= len(payload) {
			units := make([]uint16, titleLen)
			for i := 0; i < titleLen; i++ {
				units[i] = binary.LittleEndian.Uint16(payload[offset+i*2 : offset+i*2+2])
			}
			title = string(utf16.Decode(units))
		}
	}

	t := getOrCreateTab(tabs, tabID)
	t.navEntries[navIdx] = navEntry{url: url, title: title}
}

func alignTo4(n int) int {
	return (n + 3) &^ 3
}

// buildWindows organizes parsed tabs into Window structs.
func buildWindows(tabs map[int]*snssTab) []model.Window {
	windowMap := make(map[int]*model.Window)

	for _, st := range tabs {
		url, title := resolveNavEntry(st)
		if url == "" {
			continue
		}

		// Skip internal browser pages.
		if strings.HasPrefix(url, "chrome://") || strings.HasPrefix(url, "chrome-extension://") {
			continue
		}

		w, ok := windowMap[st.windowID]
		if !ok {
			w = &model.Window{ID: st.windowID}
			windowMap[st.windowID] = w
		}

		tab := model.Tab{
			ID:       st.id,
			URL:      url,
			Title:    title,
			WindowID: st.windowID,
			Index:    st.tabIndex,
			Status:   "complete",
		}
		w.Tabs = append(w.Tabs, tab)
	}

	windows := make([]model.Window, 0, len(windowMap))
	for _, w := range windowMap {
		sortTabsByIndex(w.Tabs)
		windows = append(windows, *w)
	}

	return windows
}

func resolveNavEntry(st *snssTab) (string, string) {
	// Use the highest navigation index (most recent page).
	maxIdx := -1
	for idx := range st.navEntries {
		if idx > maxIdx {
			maxIdx = idx
		}
	}
	if maxIdx >= 0 {
		entry := st.navEntries[maxIdx]
		return entry.url, entry.title
	}
	return "", ""
}

func sortTabsByIndex(tabs []model.Tab) {
	for i := 1; i < len(tabs); i++ {
		for j := i; j > 0 && tabs[j].Index < tabs[j-1].Index; j-- {
			tabs[j], tabs[j-1] = tabs[j-1], tabs[j]
		}
	}
}
