package format

import (
	"fmt"
	"strings"

	"github.com/s3nik/export-tab-urls/internal/model"
)

// MarkdownFormatter outputs tabs as structured Markdown.
type MarkdownFormatter struct{}

func (f *MarkdownFormatter) Format(payload *model.ExportPayload) ([]byte, error) {
	var sb strings.Builder

	sb.WriteString("# Browser Tabs Export\n")
	sb.WriteString(fmt.Sprintf("> Exported at %s from %s (%s)\n\n",
		payload.ExportedAt.Format("2006-01-02 15:04:05"),
		payload.Browser,
		payload.Source))

	for _, w := range payload.Windows {
		label := fmt.Sprintf("## Window %d", w.ID)
		if w.Focused {
			label += " (focused)"
		}
		sb.WriteString(label)
		sb.WriteString("\n\n")

		grouped := groupTabsByGroup(w)

		for _, g := range grouped {
			if g.groupName != "" {
				color := ""
				if g.groupColor != "" {
					color = fmt.Sprintf(" (%s)", g.groupColor)
				}
				sb.WriteString(fmt.Sprintf("### %s%s\n", g.groupName, color))
			}

			for i, tab := range g.tabs {
				title := tab.Title
				if title == "" {
					title = tab.URL
				}

				var flags []string
				if tab.Pinned {
					flags = append(flags, "*pinned*")
				}
				if tab.Active {
					flags = append(flags, "**active**")
				}

				suffix := ""
				if len(flags) > 0 {
					suffix = " " + strings.Join(flags, " ")
				}

				sb.WriteString(fmt.Sprintf("%d. [%s](%s)%s\n", i+1, title, tab.URL, suffix))
			}
			sb.WriteString("\n")
		}
	}

	// Include analysis summary if present.
	if payload.Analysis != nil && payload.Analysis.Summary != nil {
		sb.WriteString("---\n\n")
		s := payload.Analysis.Summary
		sb.WriteString(fmt.Sprintf("**Summary**: %d tabs across %d windows, %d unique domains\n\n",
			s.TotalTabs, s.TotalWindows, s.UniqueRegisteredDomains))

		if len(s.TopDomains) > 0 {
			sb.WriteString("### Top Domains\n")
			for _, d := range s.TopDomains {
				sb.WriteString(fmt.Sprintf("- **%s** (%d tabs)\n", d.Domain, d.Count))
			}
			sb.WriteString("\n")
		}
	}

	return []byte(sb.String()), nil
}
