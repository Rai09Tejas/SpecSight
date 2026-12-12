package main

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/tejasrai/merry-shipmas-architect/architect"
	"log"
	"net/http"
	"os"
	"strings"
)

func main() {
	pipeline := architect.NewPipeline(func(s string) { log.Println(s) })
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"status":"ok"}`)
	})
	mux.HandleFunc("/research", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", 405)
			return
		}
		var req architect.ResearchRequest
		if json.NewDecoder(r.Body).Decode(&req) != nil || len(strings.TrimSpace(req.TopicOrComparison)) < 3 {
			http.Error(w, "topic_or_comparison must be at least 3 characters", 400)
			return
		}
		brief, err := pipeline.Run(r.Context(), req)
		if err != nil {
			http.Error(w, err.Error(), 502)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(brief)
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "not found", 404)
			return
		}
		topic := r.URL.Query().Get("topic")
		if topic == "" {
			fmt.Fprintln(w, "Merry Shipmas Architect — POST /research with topic_or_comparison")
			return
		}
		brief, err := pipeline.Run(context.Background(), architect.ResearchRequest{TopicOrComparison: topic, Depth: r.URL.Query().Get("depth"), Constraints: r.URL.Query().Get("constraints")})
		if err != nil {
			http.Error(w, err.Error(), 502)
			return
		}
		w.Header().Set("Content-Type", "text/markdown")
		fmt.Fprint(w, brief.Markdown)
	})
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
