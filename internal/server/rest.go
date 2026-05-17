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
		r.Get("/runs", listRunsHandler(eng))
		r.Get("/runs/{id}", getRunHandler(eng))
		r.Post("/runs/{id}/resume", resumeRunHandler(eng))
	})
	return r
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func listRunsHandler(eng *engine.Engine) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		runs, err := eng.ListRuns(r.Context())
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		writeJSON(w, runs)
	}
}

func getRunHandler(eng *engine.Engine) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		run, err := eng.GetRun(r.Context(), chi.URLParam(r, "id"))
		if err != nil {
			http.Error(w, err.Error(), 404)
			return
		}
		writeJSON(w, run)
	}
}

func resumeRunHandler(eng *engine.Engine) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		results, err := eng.ResumeRun(r.Context(), chi.URLParam(r, "id"))
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		writeJSON(w, results)
	}
}

func crawlHandler(eng *engine.Engine) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			URL        string `json:"url"`
			Browser    string `json:"browser"`
			Depth      int    `json:"depth"`
			SameDomain bool   `json:"same_domain"`
			MaxPages   int    `json:"max_pages"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		res, err := eng.Run(r.Context(), engine.Request{
			URL: req.URL, UseBrowser: req.Browser, MaxDepth: req.Depth, SameDomain: req.SameDomain, MaxPages: req.MaxPages, Cache: true,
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
		results, _ := eng.RunBatch(r.Context(), req.URLs, engine.BatchOptions{Concurrency: req.Concurrency, Cache: true})
		enc := json.NewEncoder(w)
		for _, res := range results {
			_ = enc.Encode(res)
			if flusher != nil {
				flusher.Flush()
			}
		}
	}
}
