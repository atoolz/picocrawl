package fetcher

import (
	"context"
	"io"
	"net/http"
	"time"

	"github.com/picocrawl/picocrawl/internal/engine"
)

type HTTPOptions struct {
	UserAgent string
	Timeout   time.Duration
}

type HTTP struct {
	opts HTTPOptions
	cli  *http.Client
}

func NewHTTP(opts HTTPOptions) *HTTP {
	if opts.Timeout == 0 {
		opts.Timeout = 30 * time.Second
	}
	if opts.UserAgent == "" {
		opts.UserAgent = "picocrawl/0"
	}
	return &HTTP{opts: opts, cli: &http.Client{Timeout: opts.Timeout}}
}

func (h *HTTP) Fetch(ctx context.Context, url string, headers map[string]string) (engine.FetchedPage, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return engine.FetchedPage{}, err
	}
	req.Header.Set("User-Agent", h.opts.UserAgent)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := h.cli.Do(req)
	if err != nil {
		return engine.FetchedPage{}, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return engine.FetchedPage{}, err
	}
	return engine.FetchedPage{
		URL:         url,
		Status:      resp.StatusCode,
		ContentType: resp.Header.Get("Content-Type"),
		Body:        body,
	}, nil
}
