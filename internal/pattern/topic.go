package pattern

import (
	"math"
	"net/url"
	"sort"
	"strings"
	"unicode"

	"github.com/s3nik/export-tab-urls/internal/model"
)

// inferTopics clusters tabs by inferred topic/intent using keyword analysis.
func inferTopics(tabs []model.Tab) []model.TopicCluster {
	if len(tabs) < 2 {
		return nil
	}

	// Step 1: Tokenize each tab into terms.
	tabTerms := make([]map[string]float64, len(tabs))
	df := make(map[string]int) // document frequency

	for i, t := range tabs {
		terms := tokenizeTab(t)
		tabTerms[i] = terms
		seen := make(map[string]bool)
		for term := range terms {
			if !seen[term] {
				df[term]++
				seen[term] = true
			}
		}
	}

	n := float64(len(tabs))

	// Step 2: Compute TF-IDF vectors.
	vectors := make([]map[string]float64, len(tabs))
	for i, terms := range tabTerms {
		vec := make(map[string]float64)
		for term, tf := range terms {
			idf := math.Log(n / float64(df[term]))
			vec[term] = tf * idf
		}
		vectors[i] = vec
	}

	// Step 3: Greedy clustering by cosine similarity.
	const similarityThreshold = 0.15
	var clusters []cluster

	for i, vec := range vectors {
		if len(vec) == 0 {
			continue
		}

		bestCluster := -1
		bestSim := 0.0

		for ci, c := range clusters {
			sim := cosineSimilarity(vec, c.centroid)
			if sim > bestSim {
				bestSim = sim
				bestCluster = ci
			}
		}

		if bestSim >= similarityThreshold && bestCluster >= 0 {
			clusters[bestCluster].tabIndices = append(clusters[bestCluster].tabIndices, i)
			updateCentroid(&clusters[bestCluster], vec)
		} else {
			clusters = append(clusters, cluster{
				tabIndices: []int{i},
				centroid:   copyVec(vec),
			})
		}
	}

	// Step 4: Label clusters and infer intent.
	var result []model.TopicCluster
	for _, c := range clusters {
		if len(c.tabIndices) < 2 {
			continue // skip single-tab clusters
		}

		// Top keywords by centroid weight.
		keywords := topKeywords(c.centroid, 5)

		// Collect tab IDs.
		tabIDs := make([]int, len(c.tabIndices))
		var clusterTabs []model.Tab
		for j, idx := range c.tabIndices {
			tabIDs[j] = tabs[idx].ID
			clusterTabs = append(clusterTabs, tabs[idx])
		}

		intent, confidence := classifyIntent(clusterTabs)

		result = append(result, model.TopicCluster{
			Topic:      keywords[0],
			Intent:     intent,
			Confidence: confidence,
			TabIDs:     tabIDs,
			Keywords:   keywords,
		})
	}

	// Sort by cluster size descending.
	sort.Slice(result, func(i, j int) bool {
		return len(result[i].TabIDs) > len(result[j].TabIDs)
	})

	return result
}

// tokenizeTab extracts weighted terms from a tab's URL and title.
func tokenizeTab(t model.Tab) map[string]float64 {
	terms := make(map[string]float64)

	// Title terms (2x weight).
	for _, word := range tokenizeText(t.Title) {
		if !isStopWord(word) && len(word) > 2 {
			terms[word] += 2.0
		}
	}

	// URL path segments (1x weight).
	if u, err := url.Parse(t.URL); err == nil {
		for _, seg := range strings.Split(u.Path, "/") {
			for _, word := range tokenizeText(seg) {
				if !isStopWord(word) && len(word) > 2 {
					terms[word] += 1.0
				}
			}
		}

		// Query parameter "q" (3x weight — search queries).
		if q := u.Query().Get("q"); q != "" {
			for _, word := range tokenizeText(q) {
				if !isStopWord(word) && len(word) > 2 {
					terms[word] += 3.0
				}
			}
		}
		if q := u.Query().Get("search_query"); q != "" {
			for _, word := range tokenizeText(q) {
				if !isStopWord(word) && len(word) > 2 {
					terms[word] += 3.0
				}
			}
		}

		// Domain as a term (0.5x weight).
		domain := u.Hostname()
		domain = strings.TrimPrefix(domain, "www.")
		parts := strings.Split(domain, ".")
		if len(parts) > 0 {
			terms[parts[0]] += 0.5
		}
	}

	return terms
}

// tokenizeText splits text into lowercase words, splitting on camelCase and kebab-case.
func tokenizeText(text string) []string {
	text = strings.ToLower(text)

	// Replace common separators with spaces.
	replacer := strings.NewReplacer(
		"-", " ", "_", " ", ".", " ", "/", " ",
		"|", " ", "—", " ", "–", " ", "·", " ",
		"(", " ", ")", " ", "[", " ", "]", " ",
		",", " ", ";", " ", ":", " ",
	)
	text = replacer.Replace(text)

	// Split on whitespace and non-letter characters.
	var words []string
	var current []rune
	for _, r := range text {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			current = append(current, r)
		} else {
			if len(current) > 0 {
				words = append(words, string(current))
				current = current[:0]
			}
		}
	}
	if len(current) > 0 {
		words = append(words, string(current))
	}

	return words
}

func cosineSimilarity(a, b map[string]float64) float64 {
	dot := 0.0
	normA := 0.0
	normB := 0.0

	for k, v := range a {
		normA += v * v
		if bv, ok := b[k]; ok {
			dot += v * bv
		}
	}
	for _, v := range b {
		normB += v * v
	}

	if normA == 0 || normB == 0 {
		return 0
	}

	return dot / (math.Sqrt(normA) * math.Sqrt(normB))
}

func updateCentroid(c *cluster, vec map[string]float64) {
	n := float64(len(c.tabIndices))
	for k, v := range c.centroid {
		c.centroid[k] = v * (n - 1) / n
	}
	for k, v := range vec {
		c.centroid[k] += v / n
	}
}

func copyVec(v map[string]float64) map[string]float64 {
	c := make(map[string]float64, len(v))
	for k, val := range v {
		c[k] = val
	}
	return c
}

func topKeywords(centroid map[string]float64, n int) []string {
	type kv struct {
		key   string
		value float64
	}
	var kvs []kv
	for k, v := range centroid {
		kvs = append(kvs, kv{k, v})
	}
	sort.Slice(kvs, func(i, j int) bool {
		return kvs[i].value > kvs[j].value
	})

	result := make([]string, 0, n)
	for i := 0; i < n && i < len(kvs); i++ {
		result = append(result, kvs[i].key)
	}
	return result
}

// classifyIntent uses rule-based pattern matching to infer the user's intent.
func classifyIntent(tabs []model.Tab) (string, float64) {
	rules := []struct {
		intent   string
		domains  []string
		keywords []string
	}{
		{"debugging", nil, []string{"error", "exception", "fix", "debug", "issue", "bug", "stack", "overflow", "trace"}},
		{"development", []string{"github.com", "gitlab.com", "bitbucket.org", "pkg.go.dev", "npmjs.com", "pypi.org"}, []string{"code", "pull", "commit", "merge", "branch", "repository", "npm", "api"}},
		{"learning", nil, []string{"docs", "documentation", "tutorial", "guide", "manual", "reference", "learn", "course", "wiki"}},
		{"comparing", nil, []string{"vs", "compare", "alternative", "best", "review", "rating", "benchmark"}},
		{"shopping", []string{"amazon.com", "ebay.com", "etsy.com"}, []string{"price", "buy", "cart", "deal", "shop", "product", "order"}},
		{"entertainment", []string{"youtube.com", "netflix.com", "spotify.com", "twitch.tv"}, []string{"video", "music", "game", "watch", "stream", "play"}},
		{"social", []string{"twitter.com", "x.com", "reddit.com", "facebook.com", "instagram.com", "linkedin.com", "mastodon.social"}, nil},
		{"communication", []string{"mail.google.com", "outlook.com", "slack.com", "discord.com"}, []string{"mail", "email", "chat", "message"}},
		{"research", []string{"scholar.google.com", "arxiv.org"}, []string{"paper", "journal", "study", "academic", "research"}},
	}

	bestIntent := "browsing"
	bestScore := 0.0

	for _, rule := range rules {
		matchCount := 0
		for _, t := range tabs {
			matched := false
			domain := t.RegisteredDomain
			titleLower := strings.ToLower(t.Title)
			urlLower := strings.ToLower(t.URL)

			for _, d := range rule.domains {
				if domain == d || strings.Contains(t.Domain, d) {
					matched = true
					break
				}
			}
			if !matched {
				for _, kw := range rule.keywords {
					if strings.Contains(titleLower, kw) || strings.Contains(urlLower, kw) {
						matched = true
						break
					}
				}
			}
			if matched {
				matchCount++
			}
		}

		confidence := float64(matchCount) / float64(len(tabs))
		if confidence > bestScore {
			bestScore = confidence
			bestIntent = rule.intent
		}
	}

	if bestScore < 0.2 {
		return "browsing", 0.1
	}

	return bestIntent, bestScore
}

// Common English stop words.
var stopWords = map[string]bool{
	"the": true, "be": true, "to": true, "of": true, "and": true,
	"a": true, "in": true, "that": true, "have": true, "i": true,
	"it": true, "for": true, "not": true, "on": true, "with": true,
	"he": true, "as": true, "you": true, "do": true, "at": true,
	"this": true, "but": true, "his": true, "by": true, "from": true,
	"they": true, "we": true, "her": true, "she": true, "or": true,
	"an": true, "will": true, "my": true, "one": true, "all": true,
	"would": true, "there": true, "their": true, "what": true, "so": true,
	"up": true, "out": true, "if": true, "about": true, "who": true,
	"get": true, "which": true, "go": true, "me": true, "when": true,
	"can": true, "no": true, "just": true, "than": true, "been": true,
	"how": true, "its": true, "was": true, "is": true, "are": true,
	"com": true, "www": true, "http": true, "https": true, "html": true,
	"org": true, "net": true, "php": true, "asp": true, "htm": true,
}

func isStopWord(word string) bool {
	return stopWords[word]
}

// cluster is used internally by the greedy clustering algorithm.
type cluster struct {
	tabIndices []int
	centroid   map[string]float64
}
