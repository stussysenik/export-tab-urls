package format

import (
	"fmt"
	"strings"

	"github.com/s3nik/export-tab-urls/internal/model"
)

// TextFormatter outputs tabs as human-readable plain text.
type TextFormatter struct{}

func (f *TextFormatter) Format(payload *model.ExportPayload) ([]byte, error) {
	var sb strings.Builder

	for i, w := range payload.Windows {
		if i > 0 {
			sb.WriteString("\n")
		}

		label := fmt.Sprintf("Window %d", w.ID)
		if w.Focused {
			label += " (focused)"
		}
		sb.WriteString(label)
		sb.WriteString("\n")

		// Group tabs by their tab group.
		grouped := groupTabsByGroup(w)

		for _, g := range grouped {
			if g.groupName != "" {
				sb.WriteString(fmt.Sprintf("  [%s]", g.groupName))
				if g.groupColor != "" {
					sb.WriteString(fmt.Sprintf(" (%s)", g.groupColor))
				}
				sb.WriteString("\n")
			}

			for _, tab := range g.tabs {
				sb.WriteString("  ")
				if g.groupName != "" {
					sb.WriteString("  ") // extra indent for grouped tabs
				}

				title := tab.Title
				if title == "" {
					title = tab.URL
				}
				sb.WriteString(title)
				sb.WriteString(" — ")
				sb.WriteString(tab.URL)

				var flags []string
				if tab.Pinned {
					flags = append(flags, "pinned")
				}
				if tab.Active {
					flags = append(flags, "active")
				}
				if len(flags) > 0 {
					sb.WriteString(fmt.Sprintf(" (%s)", strings.Join(flags, ", ")))
				}
				sb.WriteString("\n")
			}
		}
	}

	return []byte(sb.String()), nil
}

type tabGrouping struct {
	groupName  string
	groupColor string
	tabs       []model.Tab
}

func groupTabsByGroup(w model.Window) []tabGrouping {
	// Build group ID -> TabGroup lookup.
	groupMap := make(map[int]model.TabGroup)
	for _, g := range w.Groups {
		groupMap[g.ID] = g
	}

	// Group tabs.
	orderMap := make(map[int]*tabGrouping) // groupID -> grouping
	var order []int                         // preserve order of first appearance
	ungrouped := &tabGrouping{}

	for _, tab := range w.Tabs {
		if tab.GroupID > 0 {
			if _, seen := orderMap[tab.GroupID]; !seen {
				g := groupMap[tab.GroupID]
				tg := &tabGrouping{
					groupName:  g.Title,
					groupColor: g.Color,
				}
				orderMap[tab.GroupID] = tg
				order = append(order, tab.GroupID)
			}
			orderMap[tab.GroupID].tabs = append(orderMap[tab.GroupID].tabs, tab)
		} else {
			ungrouped.tabs = append(ungrouped.tabs, tab)
		}
	}

	var result []tabGrouping

	// Ungrouped tabs first.
	if len(ungrouped.tabs) > 0 {
		result = append(result, *ungrouped)
	}

	// Then grouped tabs in order of first appearance.
	for _, gid := range order {
		result = append(result, *orderMap[gid])
	}

	return result
}
