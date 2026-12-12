package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/tejasrai/merry-shipmas-architect/architect"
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
		r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
		var req architect.ResearchRequest
		decoder := json.NewDecoder(r.Body)
		if decoder.Decode(&req) != nil || len(strings.TrimSpace(req.TopicOrComparison)) < 3 {
			http.Error(w, "topic_or_comparison must be at least 3 characters", 400)
			return
		}
		var extra interface{}
		if decoder.Decode(&extra) != io.EOF {
			http.Error(w, "request body must contain one JSON object", 400)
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
			fmt.Fprintln(w, "SpecSight — POST /research with topic_or_comparison")
			return
		}
		brief, err := pipeline.Run(r.Context(), architect.ResearchRequest{TopicOrComparison: topic, Depth: r.URL.Query().Get("depth"), Constraints: r.URL.Query().Get("constraints")})
		if err != nil {
			http.Error(w, err.Error(), 502)
			return
		}
		w.Header().Set("Content-Type", "text/markdown")
		fmt.Fprint(w, brief.Markdown)
	})
	frontendOrigin := os.Getenv("FRONTEND_ORIGIN")
	if frontendOrigin == "" {
		frontendOrigin = "*"
	}
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", frontendOrigin)
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		mux.ServeHTTP(w, r)
	})
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, handler))
}
