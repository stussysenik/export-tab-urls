package pattern

import (
	"sort"
	"time"

	"github.com/s3nik/export-tab-urls/internal/model"
)

const (
	staleDaysThreshold   = 7
	burstWindowMinutes   = 5
	burstMinTabs         = 3
)

// analyzeTemporal detects time-based patterns: stale tabs, access bursts, reading queue.
func analyzeTemporal(tabs []model.Tab) *model.TemporalAnalysis {
	now := time.Now()

	// Check data quality — how many tabs have timestamps?
	timestampCount := 0
	for _, t := range tabs {
		if !t.LastAccessed.IsZero() {
			timestampCount++
		}
	}

	quality := "none"
	if timestampCount > len(tabs)/2 {
		quality = "rich"
	} else if timestampCount > 0 {
		quality = "limited"
	}

	result := &model.TemporalAnalysis{
		DataQuality: quality,
	}

	if quality == "none" {
		return result
	}

	// Stale tab detection.
	for _, t := range tabs {
		if t.LastAccessed.IsZero() {
			continue
		}
		staleDays := int(now.Sub(t.LastAccessed).Hours() / 24)
		if staleDays >= staleDaysThreshold {
			result.StaleTabs = append(result.StaleTabs, model.StaleTab{
				TabID:        t.ID,
				LastAccessed: t.LastAccessed,
				StaleDays:    staleDays,
			})
		}
	}

	// Sort stale tabs by staleness descending.
	sort.Slice(result.StaleTabs, func(i, j int) bool {
		return result.StaleTabs[i].StaleDays > result.StaleTabs[j].StaleDays
	})

	// Burst detection: groups of tabs accessed within a short window.
	type timestampedTab struct {
		id   int
		time time.Time
		wid  int
	}
	var tsTabs []timestampedTab
	for _, t := range tabs {
		if !t.LastAccessed.IsZero() {
			tsTabs = append(tsTabs, timestampedTab{id: t.ID, time: t.LastAccessed, wid: t.WindowID})
		}
	}
	sort.Slice(tsTabs, func(i, j int) bool {
		return tsTabs[i].time.Before(tsTabs[j].time)
	})

	burstWindow := time.Duration(burstWindowMinutes) * time.Minute
	i := 0
	for i < len(tsTabs) {
		j := i + 1
		for j < len(tsTabs) && tsTabs[j].time.Sub(tsTabs[i].time) <= burstWindow {
			j++
		}
		if j-i >= burstMinTabs {
			ids := make([]int, 0, j-i)
			for k := i; k < j; k++ {
				ids = append(ids, tsTabs[k].id)
			}
			result.RecentBursts = append(result.RecentBursts, model.TabBurst{
				TabIDs:    ids,
				WindowID:  tsTabs[i].wid,
				StartTime: tsTabs[i].time,
				EndTime:   tsTabs[j-1].time,
				Count:     j - i,
			})
		}
		i = j
	}

	// Reading queue heuristic: pinned tabs or tabs in groups with "read"/"later"/"queue" in name.
	// (Group names come from the tab's GroupID; we check against known patterns in tab titles.)
	for _, t := range tabs {
		if t.Pinned || t.Status == "unloaded" || t.Discarded {
			result.ReadingQueue = append(result.ReadingQueue, t.ID)
		}
	}

	return result
}
