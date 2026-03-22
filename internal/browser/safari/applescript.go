package safari

import (
	"encoding/json"
	"fmt"
	"os/exec"

	"github.com/s3nik/export-tab-urls/internal/model"
)

// readTabsViaAppleScript uses osascript to query Safari's live tab state.
// This requires Safari to be running and macOS Automation permissions.
func readTabsViaAppleScript() ([]model.Window, error) {
	// JXA (JavaScript for Automation) returns structured JSON — much easier to
	// parse than AppleScript's text output.
	script := `
		const safari = Application("Safari");
		const result = [];
		const wins = safari.windows();
		for (let i = 0; i < wins.length; i++) {
			const w = wins[i];
			const tabs = w.tabs();
			const tabList = [];
			for (let j = 0; j < tabs.length; j++) {
				const t = tabs[j];
				tabList.push({
					url: t.url(),
					title: t.name(),
					index: j
				});
			}
			result.push({
				id: i + 1,
				tabs: tabList
			});
		}
		JSON.stringify(result);
	`

	cmd := exec.Command("osascript", "-l", "JavaScript", "-e", script)
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("osascript failed: %w (is Safari running?)", err)
	}

	var rawWindows []struct {
		ID   int `json:"id"`
		Tabs []struct {
			URL   string `json:"url"`
			Title string `json:"title"`
			Index int    `json:"index"`
		} `json:"tabs"`
	}

	if err := json.Unmarshal(output, &rawWindows); err != nil {
		return nil, fmt.Errorf("parsing JXA output: %w", err)
	}

	var windows []model.Window
	for _, rw := range rawWindows {
		w := model.Window{ID: rw.ID}
		for _, rt := range rw.Tabs {
			if rt.URL == "" || rt.URL == "favorites://" {
				continue
			}
			tab := model.Tab{
				ID:       rt.Index + 1,
				URL:      rt.URL,
				Title:    rt.Title,
				WindowID: rw.ID,
				Index:    rt.Index,
				Status:   "complete",
			}
			w.Tabs = append(w.Tabs, tab)
		}
		if len(w.Tabs) > 0 {
			windows = append(windows, w)
		}
	}

	return windows, nil
}
