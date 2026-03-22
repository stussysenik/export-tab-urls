package pattern

import (
	"sort"

	"github.com/s3nik/export-tab-urls/internal/model"
)

const researchSessionThreshold = 5

// clusterByDomain groups tabs by their registered domain (eTLD+1).
func clusterByDomain(tabs []model.Tab) []model.DomainCluster {
	type cluster struct {
		domain     string
		subdomains map[string]bool
		tabIDs     []int
		windows    map[int]bool
	}

	byDomain := make(map[string]*cluster)

	for _, t := range tabs {
		domain := t.RegisteredDomain
		if domain == "" {
			domain = t.Domain
		}
		if domain == "" {
			continue
		}

		c, ok := byDomain[domain]
		if !ok {
			c = &cluster{
				domain:     domain,
				subdomains: make(map[string]bool),
				windows:    make(map[int]bool),
			}
			byDomain[domain] = c
		}

		c.tabIDs = append(c.tabIDs, t.ID)
		c.windows[t.WindowID] = true
		if t.Subdomain != "" {
			c.subdomains[t.Subdomain] = true
		}
	}

	// Convert to model type and sort by count descending.
	result := make([]model.DomainCluster, 0, len(byDomain))
	for _, c := range byDomain {
		subdomains := make([]string, 0, len(c.subdomains))
		for s := range c.subdomains {
			subdomains = append(subdomains, s)
		}
		sort.Strings(subdomains)

		windows := make([]int, 0, len(c.windows))
		for w := range c.windows {
			windows = append(windows, w)
		}
		sort.Ints(windows)

		result = append(result, model.DomainCluster{
			Domain:            c.domain,
			Subdomains:        subdomains,
			TabIDs:            c.tabIDs,
			Count:             len(c.tabIDs),
			IsResearchSession: len(c.tabIDs) >= researchSessionThreshold,
			Windows:           windows,
		})
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].Count > result[j].Count
	})

	return result
}
