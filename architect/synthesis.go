package architect

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"
)

type Synthesizer struct {
	Client                 *http.Client
	APIKey, BaseURL, Model string
}

func NewSynthesizer() *Synthesizer {
	base := os.Getenv("NEBIUS_BASE_URL")
	if base == "" {
		base = "https://api.studio.nebius.com/v1"
	}
	model := os.Getenv("NEBIUS_MODEL")
	if model == "" {
		model = "Qwen/Qwen3-30B-A3B"
	}
	return &Synthesizer{Client: &http.Client{Timeout: 20 * time.Second}, APIKey: os.Getenv("NEBIUS_API_KEY"), BaseURL: strings.TrimRight(base, "/"), Model: model}
}

type synthesisData struct {
	ExecutiveVerdict string          `json:"executive_verdict"`
	ComparisonMatrix []ComparisonRow `json:"comparison_matrix"`
	KeyTradeoffs     []string        `json:"key_tradeoffs"`
	DecisionRules    []string        `json:"decision_rules"`
}

func (s *Synthesizer) Build(ctx context.Context, req ResearchRequest, sources []Source) ResearchBrief {
	data, live := s.live(ctx, req, sources)
	if data.ExecutiveVerdict == "" {
		data = fallback(req, sources)
		live = false
	}
	data = audit(data, len(sources))
	b := ResearchBrief{Request: req, ExecutiveVerdict: data.ExecutiveVerdict, ComparisonMatrix: data.ComparisonMatrix, KeyTradeoffs: data.KeyTradeoffs, DecisionRules: data.DecisionRules, VerifiedSources: sources, UsedLiveModel: live}
	b.Markdown = render(b)
	return b
}
func (s *Synthesizer) live(ctx context.Context, req ResearchRequest, sources []Source) (synthesisData, bool) {
	if s.APIKey == "" || len(sources) == 0 {
		return synthesisData{}, false
	}
	evidence := ""
	for i, v := range sources {
		evidence += fmt.Sprintf("[%d] %s | %s | %s\n", i+1, v.Title, v.URL, v.Snippet)
	}
	prompt := fmt.Sprintf("Question: %s\nConstraints: %s\nEvidence:\n%s\nReturn JSON only. Every factual sentence must include source markers like [1]. Do not invent URLs or claims.", req.TopicOrComparison, req.Constraints, evidence)
	body := map[string]interface{}{"model": s.Model, "temperature": 0.1, "messages": []map[string]string{{"role": "system", "content": "You are a principal solutions architect. Ground every answer in supplied evidence."}, {"role": "user", "content": prompt}}}
	raw, _ := json.Marshal(body)
	r, err := http.NewRequestWithContext(ctx, http.MethodPost, s.BaseURL+"/chat/completions", bytes.NewReader(raw))
	if err != nil {
		return synthesisData{}, false
	}
	r.Header.Set("Authorization", "Bearer "+s.APIKey)
	r.Header.Set("Content-Type", "application/json")
	resp, err := s.Client.Do(r)
	if err != nil {
		return synthesisData{}, false
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return synthesisData{}, false
	}
	var result struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if json.NewDecoder(resp.Body).Decode(&result) != nil || len(result.Choices) == 0 {
		return synthesisData{}, false
	}
	var d synthesisData
	rawJSON := regexp.MustCompile(`(?s)\{.*\}`).FindString(result.Choices[0].Message.Content)
	if json.Unmarshal([]byte(rawJSON), &d) != nil {
		return synthesisData{}, false
	}
	return d, true
}
func fallback(req ResearchRequest, sources []Source) synthesisData {
	a, b := "Option A", "Option B"
	parts := regexp.MustCompile(`(?i)\s+(?:vs\.?|versus)\s+`).Split(req.TopicOrComparison, 2)
	if len(parts) == 2 {
		a, b = strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1])
	}
	r := refs(len(sources))
	return synthesisData{ExecutiveVerdict: fmt.Sprintf("Choose %s when its documented operating model fits the constraints; evaluate %s when flexibility or ecosystem fit is more important. Evidence coverage: %s.", a, b, r), ComparisonMatrix: []ComparisonRow{{"Architecture", a + " — verify official architecture evidence " + r, b + " — verify official architecture evidence " + r}, {"Setup complexity", "Assess onboarding and migration steps " + r, "Assess onboarding and migration steps " + r}, {"Scaling / limits", "Validate documented limits against workload " + r, "Validate documented limits against workload " + r}, {"Maintenance health", "Use repository activity signals " + r, "Use repository activity signals " + r}, {"Cost model", "Confirm current pricing and quotas " + r, "Confirm current pricing and quotas " + r}}, KeyTradeoffs: []string{"Failure modes and operational limits must be validated against cited documentation " + r + ".", "Repository activity is a signal, not a guarantee; run a workload-specific proof of concept " + r + "."}, DecisionRules: []string{"Choose " + a + " if its architecture and limits satisfy the stated constraints " + r + ".", "Choose " + b + " if developer experience and maintenance signals outweigh migration cost " + r + "."}}
}
func refs(n int) string {
	if n == 0 {
		return "[UNVERIFIED]"
	}
	r := make([]string, n)
	for i := range r {
		r[i] = fmt.Sprintf("[%d]", i+1)
	}
	return strings.Join(r, ", ")
}
func audit(d synthesisData, count int) synthesisData {
	valid := regexp.MustCompile(`\[(\d+)\]`)
	clean := func(v string) string {
		return valid.ReplaceAllStringFunc(v, func(x string) string {
			var n int
			fmt.Sscanf(x, "[%d]", &n)
			if n < 1 || n > count {
				return "[UNVERIFIED]"
			}
			return x
		})
	}
	d.ExecutiveVerdict = clean(d.ExecutiveVerdict)
	for i := range d.KeyTradeoffs {
		d.KeyTradeoffs[i] = clean(d.KeyTradeoffs[i])
	}
	for i := range d.DecisionRules {
		d.DecisionRules[i] = clean(d.DecisionRules[i])
	}
	for i := range d.ComparisonMatrix {
		d.ComparisonMatrix[i].OptionA = clean(d.ComparisonMatrix[i].OptionA)
		d.ComparisonMatrix[i].OptionB = clean(d.ComparisonMatrix[i].OptionB)
	}
	return d
}
func render(b ResearchBrief) string {
	var o strings.Builder
	o.WriteString("# Architectural Trade-Off Brief\n\n## Executive Verdict\n" + b.ExecutiveVerdict + "\n\n## Comparison Matrix\n| Dimension | Option A | Option B |\n|---|---|---|\n")
	for _, r := range b.ComparisonMatrix {
		fmt.Fprintf(&o, "| %s | %s | %s |\n", r.Dimension, r.OptionA, r.OptionB)
	}
	o.WriteString("\n## Key Trade-Offs & Hidden Gotchas\n")
	for _, v := range b.KeyTradeoffs {
		o.WriteString("- " + v + "\n")
	}
	o.WriteString("\n## When to Choose What\n")
	for _, v := range b.DecisionRules {
		o.WriteString("- " + v + "\n")
	}
	o.WriteString("\n## Verified Sources Index\n")
	if len(b.VerifiedSources) == 0 {
		o.WriteString("No live sources retrieved; claims are [UNVERIFIED].\n")
	}
	for i, s := range b.VerifiedSources {
		fmt.Fprintf(&o, "%d. [%s](%s) — %s; retrieved %s\n", i+1, s.Title, s.URL, s.SourceType, s.RetrievedAt.UTC().Format("2006-01-02T15:04:05Z"))
	}
	return o.String()
}
