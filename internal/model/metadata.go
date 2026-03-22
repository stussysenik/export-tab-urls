package model

import "time"

// DomainCluster groups tabs that share the same registered domain (eTLD+1).
type DomainCluster struct {
	Domain            string   `json:"domain"`
	Subdomains        []string `json:"subdomains,omitempty"`
	TabIDs            []int    `json:"tabIds"`
	Count             int      `json:"count"`
	IsResearchSession bool     `json:"isResearchSession"` // true if count >= threshold
	Windows           []int    `json:"windows"`           // window IDs containing these tabs
}

// TemporalAnalysis captures time-based patterns across tabs.
type TemporalAnalysis struct {
	StaleTabs    []StaleTab `json:"staleTabs,omitempty"`
	RecentBursts []TabBurst `json:"recentBursts,omitempty"`
	ReadingQueue []int      `json:"readingQueueTabIds,omitempty"`
	DataQuality  string     `json:"dataQuality"` // "rich", "limited", "none"
}

// StaleTab is a tab that hasn't been accessed recently.
type StaleTab struct {
	TabID        int       `json:"tabId"`
	LastAccessed time.Time `json:"lastAccessed"`
	StaleDays    int       `json:"staleDays"`
}

// TabBurst is a cluster of tabs opened in quick succession.
type TabBurst struct {
	TabIDs    []int     `json:"tabIds"`
	WindowID  int       `json:"windowId"`
	StartTime time.Time `json:"startTime"`
	EndTime   time.Time `json:"endTime"`
	Count     int       `json:"count"`
}

// TopicCluster groups tabs by inferred topic/intent.
type TopicCluster struct {
	Topic      string   `json:"topic"`
	Intent     string   `json:"intent"` // "research", "debugging", "shopping", etc.
	Confidence float64  `json:"confidence"`
	TabIDs     []int    `json:"tabIds"`
	Keywords   []string `json:"keywords"`
}

// OpenerChain represents a chain of tabs opened from a root tab.
type OpenerChain struct {
	RootTabID int   `json:"rootTabId"`
	Chain     []int `json:"chainTabIds"` // ordered root -> leaf
	Depth     int   `json:"depth"`
}

// NavigationPath represents a detected search-to-results pattern.
type NavigationPath struct {
	Pattern     string `json:"pattern"` // e.g. "search_to_results"
	SearchTabID int    `json:"searchTabId,omitempty"`
	ResultTabs  []int  `json:"resultTabIds"`
	SearchQuery string `json:"inferredQuery,omitempty"`
}

// SameOriginGroup clusters tabs that share the same origin (scheme + host).
type SameOriginGroup struct {
	Origin string `json:"origin"`
	TabIDs []int  `json:"tabIds"`
	Count  int    `json:"count"`
}

// RelationshipGraph captures structural relationships between tabs.
type RelationshipGraph struct {
	OpenerChains     []OpenerChain    `json:"openerChains,omitempty"`
	NavigationPaths  []NavigationPath `json:"navigationPaths,omitempty"`
	SameOriginGroups []SameOriginGroup `json:"sameOriginGroups,omitempty"`
}

// AnalysisSummary provides a high-level overview of all detected patterns.
type AnalysisSummary struct {
	TotalTabs               int            `json:"totalTabs"`
	TotalWindows            int            `json:"totalWindows"`
	UniqueRegisteredDomains int            `json:"uniqueRegisteredDomains"`
	TopDomains              []DomainCount  `json:"topDomains"`
	TopicBreakdown          map[string]int `json:"topicBreakdown,omitempty"`
	LongestOpenerChain      int            `json:"longestOpenerChain"`
	StaleTabCount           int            `json:"staleTabCount"`
	PinnedTabCount          int            `json:"pinnedTabCount"`
}

// DomainCount pairs a domain name with a tab count, used for top-N lists.
type DomainCount struct {
	Domain string `json:"domain"`
	Count  int    `json:"count"`
}

// AnalysisReport is the top-level container for all detected patterns.
type AnalysisReport struct {
	DomainClusters   []DomainCluster    `json:"domainClusters,omitempty"`
	TemporalPatterns *TemporalAnalysis  `json:"temporalPatterns,omitempty"`
	TopicClusters    []TopicCluster     `json:"topicClusters,omitempty"`
	Relationships    *RelationshipGraph `json:"relationships,omitempty"`
	Summary          *AnalysisSummary   `json:"summary,omitempty"`
	AnalyzedAt       time.Time          `json:"analyzedAt"`
	AnalysisDurationMs int64            `json:"analysisDurationMs"`
}
