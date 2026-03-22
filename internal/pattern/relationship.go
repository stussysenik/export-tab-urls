package pattern

import (
	"net/url"
	"sort"
	"strings"

	"github.com/s3nik/export-tab-urls/internal/model"
)

// analyzeRelationships detects opener chains, search-to-results patterns, and same-origin groups.
func analyzeRelationships(tabs []model.Tab) *model.RelationshipGraph {
	graph := &model.RelationshipGraph{}

	graph.OpenerChains = buildOpenerChains(tabs)
	graph.NavigationPaths = detectSearchToResults(tabs)
	graph.SameOriginGroups = groupBySameOrigin(tabs)

	return graph
}

// buildOpenerChains traces tab opener relationships into chains.
func buildOpenerChains(tabs []model.Tab) []model.OpenerChain {
	// Build parent -> children adjacency list.
	children := make(map[int][]int) // opener_id -> []tab_id
	hasOpener := make(map[int]bool) // tabs that have an opener
	tabExists := make(map[int]bool) // all known tab IDs

	for _, t := range tabs {
		tabExists[t.ID] = true
		if t.OpenerTabID != 0 {
			children[t.OpenerTabID] = append(children[t.OpenerTabID], t.ID)
			hasOpener[t.ID] = true
		}
	}

	// Find roots: tabs that are openers but don't have an opener themselves,
	// or whose opener isn't in our tab set.
	var roots []int
	for opener := range children {
		if !hasOpener[opener] || !tabExists[opener] {
			roots = append(roots, opener)
		}
	}
	sort.Ints(roots)

	// DFS from each root to build chains.
	var chains []model.OpenerChain
	for _, root := range roots {
		if !tabExists[root] {
			continue
		}
		var chain []int
		visited := make(map[int]bool)
		buildChain(root, children, visited, &chain)
		if len(chain) >= 2 {
			chains = append(chains, model.OpenerChain{
				RootTabID: root,
				Chain:     chain,
				Depth:     len(chain),
			})
		}
	}

	return chains
}

func buildChain(node int, children map[int][]int, visited map[int]bool, chain *[]int) {
	if visited[node] {
		return // cycle protection
	}
	visited[node] = true
	*chain = append(*chain, node)

	kids := children[node]
	sort.Ints(kids)
	for _, child := range kids {
		buildChain(child, children, visited, chain)
	}
}

// detectSearchToResults finds search engine tabs and their opened result tabs.
func detectSearchToResults(tabs []model.Tab) []model.NavigationPath {
	searchDomains := map[string]string{
		"google.com":     "q",
		"bing.com":       "q",
		"duckduckgo.com": "q",
		"search.yahoo.com": "p",
	}

	tabByID := make(map[int]model.Tab)
	for _, t := range tabs {
		tabByID[t.ID] = t
	}

	var paths []model.NavigationPath

	for _, t := range tabs {
		u, err := url.Parse(t.URL)
		if err != nil {
			continue
		}

		// Check if this is a search engine results page.
		domain := t.RegisteredDomain
		queryParam, isSearch := searchDomains[domain]
		if !isSearch {
			continue
		}
		if !strings.Contains(u.Path, "search") && domain != "duckduckgo.com" {
			continue
		}

		query := u.Query().Get(queryParam)
		if query == "" {
			continue
		}

		// Find tabs opened from this search tab (via openerTabID or adjacent index).
		var resultTabs []int
		for _, other := range tabs {
			if other.ID == t.ID {
				continue
			}
			if other.OpenerTabID == t.ID {
				resultTabs = append(resultTabs, other.ID)
			}
		}

		if len(resultTabs) > 0 {
			paths = append(paths, model.NavigationPath{
				Pattern:     "search_to_results",
				SearchTabID: t.ID,
				ResultTabs:  resultTabs,
				SearchQuery: query,
			})
		}
	}

	return paths
}

// groupBySameOrigin clusters tabs that share the same origin (scheme + host).
func groupBySameOrigin(tabs []model.Tab) []model.SameOriginGroup {
	groups := make(map[string][]int)

	for _, t := range tabs {
		u, err := url.Parse(t.URL)
		if err != nil || u.Host == "" {
			continue
		}
		origin := u.Scheme + "://" + u.Host
		groups[origin] = append(groups[origin], t.ID)
	}

	var result []model.SameOriginGroup
	for origin, tabIDs := range groups {
		if len(tabIDs) < 2 {
			continue
		}
		result = append(result, model.SameOriginGroup{
			Origin: origin,
			TabIDs: tabIDs,
			Count:  len(tabIDs),
		})
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].Count > result[j].Count
	})

	return result
}
