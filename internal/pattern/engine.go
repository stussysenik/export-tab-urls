package pattern

import (
	"time"

	"github.com/s3nik/export-tab-urls/internal/model"
)

// Analyze runs all pattern detectors and returns a complete analysis report.
func Analyze(windows []model.Window) *model.AnalysisReport {
	start := time.Now()

	// Normalize tabs first (extract domains, registered domains, subdomains).
	NormalizeTabs(windows)

	tabs := flattenTabs(windows)

	// Run all four detectors sequentially (fast enough for <1000 tabs).
	domainClusters := clusterByDomain(tabs)
	temporal := analyzeTemporal(tabs)
	topics := inferTopics(tabs)
	relationships := analyzeRelationships(tabs)
	summary := buildSummary(tabs, windows, domainClusters, temporal, topics)

	return &model.AnalysisReport{
		DomainClusters:     domainClusters,
		TemporalPatterns:   temporal,
		TopicClusters:      topics,
		Relationships:      relationships,
		Summary:            summary,
		AnalyzedAt:         time.Now(),
		AnalysisDurationMs: time.Since(start).Milliseconds(),
	}
}

func buildSummary(tabs []model.Tab, windows []model.Window, domains []model.DomainCluster, temporal *model.TemporalAnalysis, topics []model.TopicCluster) *model.AnalysisSummary {
	uniqueDomains := make(map[string]bool)
	pinnedCount := 0
	for _, t := range tabs {
		if t.RegisteredDomain != "" {
			uniqueDomains[t.RegisteredDomain] = true
		}
		if t.Pinned {
			pinnedCount++
		}
	}

	// Top domains (up to 10).
	topN := 10
	if len(domains) < topN {
		topN = len(domains)
	}
	topDomains := make([]model.DomainCount, topN)
	for i := 0; i < topN; i++ {
		topDomains[i] = model.DomainCount{
			Domain: domains[i].Domain,
			Count:  domains[i].Count,
		}
	}

	// Topic breakdown.
	topicBreakdown := make(map[string]int)
	for _, tc := range topics {
		topicBreakdown[tc.Intent] += len(tc.TabIDs)
	}

	// Longest opener chain.
	longestChain := 0
	if rel := analyzeRelationships(tabs); rel != nil {
		for _, chain := range rel.OpenerChains {
			if chain.Depth > longestChain {
				longestChain = chain.Depth
			}
		}
	}

	staleCount := 0
	if temporal != nil {
		staleCount = len(temporal.StaleTabs)
	}

	return &model.AnalysisSummary{
		TotalTabs:               len(tabs),
		TotalWindows:            len(windows),
		UniqueRegisteredDomains: len(uniqueDomains),
		TopDomains:              topDomains,
		TopicBreakdown:          topicBreakdown,
		LongestOpenerChain:      longestChain,
		StaleTabCount:           staleCount,
		PinnedTabCount:          pinnedCount,
	}
}
