package architect

import "time"

type ResearchRequest struct {
	TopicOrComparison string `json:"topic_or_comparison"`
	Constraints       string `json:"constraints,omitempty"`
	Depth             string `json:"depth,omitempty"`
}

type Source struct {
	Title       string                 `json:"title"`
	URL         string                 `json:"url"`
	SourceType  string                 `json:"source_type"`
	Snippet     string                 `json:"snippet,omitempty"`
	RetrievedAt time.Time              `json:"retrieved_at"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
}

type ComparisonRow struct {
	Dimension string `json:"dimension"`
	OptionA   string `json:"option_a"`
	OptionB   string `json:"option_b"`
}

type ResearchBrief struct {
	Request          ResearchRequest `json:"request"`
	ExecutiveVerdict string          `json:"executive_verdict"`
	ComparisonMatrix []ComparisonRow `json:"comparison_matrix"`
	KeyTradeoffs     []string        `json:"key_tradeoffs"`
	DecisionRules    []string        `json:"decision_rules"`
	VerifiedSources  []Source        `json:"verified_sources"`
	Markdown         string          `json:"markdown"`
	UsedLiveModel    bool            `json:"used_live_model"`
}
