package server

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/picocrawl/picocrawl/internal/engine"
)

// RESTOptions configures the REST server.
type RESTOptions struct {
	AuthToken string
}

// NewREST builds and returns a chi router with /healthz and /v1/* routes.
func NewREST(eng *engine.Engine, opts RESTOptions) http.Handler {
	r := chi.NewRouter()
	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(200)
	})
	r.Route("/v1", func(r chi.Router) {
		r.Use(bearerAuth(opts.AuthToken))
		r.Post("/crawl", crawlHandler(eng))
		r.Post("/crawl/batch", batchHandler(eng))
	})
	return r
}

func crawlHandler(eng *engine.Engine) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			URL        string `json:"url"`
			Browser    string `json:"browser"`
			Depth      int    `json:"depth"`
			SameDomain bool   `json:"same_domain"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		res, err := eng.Run(r.Context(), engine.Request{
			URL: req.URL, UseBrowser: req.Browser, MaxDepth: req.Depth, SameDomain: req.SameDomain, Cache: true,
		})
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(res)
	}
}

func batchHandler(eng *engine.Engine) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			URLs        []string `json:"urls"`
			Concurrency int      `json:"concurrency"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		w.Header().Set("Content-Type", "application/x-ndjson")
		flusher, _ := w.(http.Flusher)
		results, err := eng.RunBatch(r.Context(), req.URLs, engine.BatchOptions{Concurrency: req.Concurrency, Cache: true})
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		enc := json.NewEncoder(w)
		for _, res := range results {
			_ = enc.Encode(res)
			if flusher != nil {
				flusher.Flush()
			}
		}
	}
}
