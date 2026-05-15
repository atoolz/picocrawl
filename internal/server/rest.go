package server

import (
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
	return func(w http.ResponseWriter, _ *http.Request) {
		_ = eng
		http.Error(w, "not implemented", http.StatusNotImplemented)
	}
}

func batchHandler(eng *engine.Engine) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		_ = eng
		http.Error(w, "not implemented", http.StatusNotImplemented)
	}
}
