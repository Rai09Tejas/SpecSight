package architect

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestFallbackBriefIsGrounded(t *testing.T) {
	sources := []Source{{Title: "Temporal docs", URL: "https://docs.temporal.io", SourceType: "docs", RetrievedAt: time.Unix(0, 0).UTC()}}
	brief := NewSynthesizer().Build(context.Background(), ResearchRequest{TopicOrComparison: "Temporal vs Prefect", Depth: "quick"}, sources)
	if !strings.HasPrefix(brief.Markdown, "# Architectural Trade-Off Brief") {
		t.Fatal("missing brief heading")
	}
	if !strings.Contains(brief.Markdown, "https://docs.temporal.io") {
		t.Fatal("source URL missing")
	}
	if strings.Contains(brief.ExecutiveVerdict, "[2]") {
		t.Fatal("invalid citation leaked")
	}
}

func TestInvalidRequest(t *testing.T) {
	if _, err := NewPipeline(nil).Run(context.Background(), ResearchRequest{TopicOrComparison: "x"}); err == nil {
		t.Fatal("expected validation error")
	}
}
