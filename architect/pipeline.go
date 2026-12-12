package architect

import (
	"context"
	"fmt"
)

type Progress func(string)
type Pipeline struct {
	Retriever   *Retriever
	Synthesizer *Synthesizer
	Progress    Progress
}

func NewPipeline(progress Progress) *Pipeline {
	return &Pipeline{Retriever: NewRetriever(), Synthesizer: NewSynthesizer(), Progress: progress}
}
func (p *Pipeline) Run(ctx context.Context, req ResearchRequest) (ResearchBrief, error) {
	if len(req.TopicOrComparison) < 3 {
		return ResearchBrief{}, fmt.Errorf("topic_or_comparison must be at least 3 characters")
	}
	if req.Depth == "" {
		req.Depth = "standard"
	}
	if p.Progress != nil {
		p.Progress("1/4 Decomposing research questions")
	}
	if p.Progress != nil {
		p.Progress("2/4 Querying docs and GitHub")
	}
	sources, err := p.Retriever.Retrieve(ctx, req)
	if err != nil {
		return ResearchBrief{}, err
	}
	if p.Progress != nil {
		p.Progress("3/4 Cross-verifying claims on Nebius")
	}
	brief := p.Synthesizer.Build(ctx, req, sources)
	if p.Progress != nil {
		p.Progress("4/4 Compiling citation-verified brief")
	}
	return brief, nil
}
