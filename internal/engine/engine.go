package engine

import (
	"context"
	"time"
)

// Deps holds the dependencies wired into an Engine.
type Deps struct {
	HTTP     Fetcher
	CDP      Fetcher
	Parser   Parser
	Markdown MarkdownConverter
	Storage  Storage
}

// Engine orchestrates fetch -> parse -> markdown -> store.
type Engine struct {
	deps Deps
}

// New constructs an Engine with the given dependencies.
func New(d Deps) *Engine { return &Engine{deps: d} }

// Run fetches, parses, and converts a URL to markdown, optionally caching the result.
func (e *Engine) Run(ctx context.Context, req Request) (Result, error) {
	if req.Cache && e.deps.Storage != nil {
		if cached, err := e.deps.Storage.GetPage(ctx, req.URL); err == nil && cached != nil {
			return *cached, nil
		}
	}

	f := e.deps.HTTP
	if req.UseBrowser != "" && e.deps.CDP != nil {
		f = e.deps.CDP
	}

	page, err := f.Fetch(ctx, req.URL, req.Headers)
	if err != nil {
		return Result{}, err
	}

	parsed, err := e.deps.Parser.Parse(page.Body, req.URL)
	if err != nil {
		return Result{}, err
	}

	md, err := e.deps.Markdown.Convert(parsed.Cleaned)
	if err != nil {
		return Result{}, err
	}

	res := Result{
		URL:       req.URL,
		Markdown:  md,
		Meta:      parsed.Meta,
		Status:    page.Status,
		FetchedAt: time.Now(),
	}

	if req.Cache && e.deps.Storage != nil {
		_ = e.deps.Storage.SavePage(ctx, &res, page.Body)
	}

	return res, nil
}

// GetCached returns a cached page without crawling. It returns (nil, nil)
// when the URL is not present in storage.
func (e *Engine) GetCached(ctx context.Context, url string) (*Result, error) {
	if e.deps.Storage == nil {
		return nil, nil
	}
	return e.deps.Storage.GetPage(ctx, url)
}
