package architect

import (
	"context"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"
)

func Decompose(r ResearchRequest) []string {
	base := strings.TrimSpace(r.TopicOrComparison)
	queries := []string{base + " official documentation", base + " limits pricing reliability failure modes", base + " GitHub releases maintenance"}
	if strings.EqualFold(r.Depth, "deep") {
		queries = append(queries, base+" architecture scaling", base+" migration Python developer experience")
	}
	return queries
}

type Retriever struct {
	Client         *http.Client
	GitHubToken    string
	SearchEndpoint string
}

func NewRetriever() *Retriever {
	return &Retriever{Client: &http.Client{Timeout: 8 * time.Second}, GitHubToken: os.Getenv("GITHUB_TOKEN"), SearchEndpoint: os.Getenv("SEARCH_ENDPOINT")}
}

func (r *Retriever) Retrieve(ctx context.Context, req ResearchRequest) ([]Source, error) {
	queries := Decompose(req)
	limit := 1
	if strings.EqualFold(req.Depth, "deep") {
		limit = 2
	}
	var mu sync.Mutex
	var all []Source
	var wg sync.WaitGroup
	for _, q := range queries {
		q := q
		wg.Add(1)
		go func() {
			defer wg.Done()
			found, _ := r.search(ctx, q, limit)
			mu.Lock()
			all = append(all, found...)
			mu.Unlock()
		}()
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		found, _ := r.github(ctx, req.TopicOrComparison, limit)
		mu.Lock()
		all = append(all, found...)
		mu.Unlock()
	}()
	wg.Wait()
	seen := map[string]bool{}
	unique := make([]Source, 0, len(all))
	for _, s := range all {
		if s.URL != "" && !seen[s.URL] {
			seen[s.URL] = true
			unique = append(unique, s)
		}
	}
	return unique, nil
}

func (r *Retriever) search(ctx context.Context, query string, limit int) ([]Source, error) {
	endpoint := r.SearchEndpoint
	if endpoint == "" {
		endpoint = "https://html.duckduckgo.com/html/"
	}
	u, err := url.Parse(endpoint)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return nil, fmt.Errorf("invalid search endpoint: %w", err)
	}
	values := u.Query()
	values.Set("q", query)
	u.RawQuery = values.Encode()
	resp, err := r.request(ctx, u.String(), nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	// DuckDuckGo's result markup is deliberately parsed conservatively: URLs are only accepted from href attributes.
	re := regexp.MustCompile(`(?s)<a[^>]+class="[^"]*result__a[^"]*"[^>]+href="([^"]+)"[^>]*>(.*?)</a>`)
	var out []Source
	now := time.Now().UTC()
	for _, m := range re.FindAllStringSubmatch(string(body), limit) {
		href, title := html.UnescapeString(m[1]), stripTags(m[2])
		if parsed, e := url.Parse(href); e != nil || parsed.Scheme == "" {
			continue
		}
		out = append(out, Source{Title: title, URL: href, SourceType: "search", RetrievedAt: now})
	}
	return out, nil
}

func (r *Retriever) github(ctx context.Context, query string, limit int) ([]Source, error) {
	endpoint := "https://api.github.com/search/repositories?q=" + url.QueryEscape(query) + "&sort=stars&per_page=" + fmt.Sprint(limit)
	headers := map[string]string{"Accept": "application/vnd.github+json"}
	if r.GitHubToken != "" {
		headers["Authorization"] = "Bearer " + r.GitHubToken
	}
	resp, err := r.request(ctx, endpoint, headers)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var payload struct {
		Items []struct {
			FullName    string `json:"full_name"`
			HTMLURL     string `json:"html_url"`
			Description string `json:"description"`
			UpdatedAt   string `json:"updated_at"`
			Stars       int    `json:"stargazers_count"`
			OpenIssues  int    `json:"open_issues_count"`
		} `json:"items"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	out := make([]Source, 0, len(payload.Items))
	for _, item := range payload.Items {
		out = append(out, Source{Title: item.FullName, URL: item.HTMLURL, SourceType: "github", Snippet: item.Description, RetrievedAt: now, Metadata: map[string]interface{}{"stars": item.Stars, "open_issues": item.OpenIssues, "updated": item.UpdatedAt}})
	}
	return out, nil
}

func (r *Retriever) request(ctx context.Context, endpoint string, headers map[string]string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "specsight/1.0")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := r.Client.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 400 {
		resp.Body.Close()
		return nil, fmt.Errorf("upstream returned %s", resp.Status)
	}
	return resp, nil
}

func stripTags(s string) string {
	return strings.TrimSpace(regexp.MustCompile(`<[^>]*>`).ReplaceAllString(html.UnescapeString(s), ""))
}
