package engine

import (
	"context"
	"encoding/json"
)

// RunInfo summarizes a tracked crawl run.
type RunInfo struct {
	ID         string `json:"id"`
	Status     string `json:"status"`
	StartedAt  int64  `json:"started_at"`
	FinishedAt int64  `json:"finished_at"`
	Done       int    `json:"done"`
	Total      int    `json:"total"`
}

type deepRunConfig struct {
	URL        string `json:"url"`
	MaxDepth   int    `json:"max_depth"`
	SameDomain bool   `json:"same_domain"`
	MaxPages   int    `json:"max_pages"`
	UseBrowser string `json:"use_browser"`
	Cache      bool   `json:"cache"`
}

// StartDeepRun creates a tracked run, crawls breadth-first to root.MaxDepth,
// and returns the run id together with the resulting pages.
func (e *Engine) StartDeepRun(ctx context.Context, root Request) (string, []Result, error) {
	cfgJSON, _ := json.Marshal(deepRunConfig{
		URL: root.URL, MaxDepth: root.MaxDepth, SameDomain: root.SameDomain,
		MaxPages: root.MaxPages, UseBrowser: root.UseBrowser, Cache: root.Cache,
	})
	runID, err := e.deps.Storage.CreateRun(ctx, string(cfgJSON))
	if err != nil {
		return "", nil, err
	}
	results, err := e.runTracked(ctx, runID, root)
	return runID, results, err
}

// ResumeRun continues a previously created run from its pending URLs.
func (e *Engine) ResumeRun(ctx context.Context, runID string) ([]Result, error) {
	raw, err := e.deps.Storage.RunConfigJSON(ctx, runID)
	if err != nil {
		return nil, err
	}
	var cfg deepRunConfig
	if err := json.Unmarshal([]byte(raw), &cfg); err != nil {
		return nil, err
	}
	return e.runTracked(ctx, runID, Request{
		URL: cfg.URL, MaxDepth: cfg.MaxDepth, SameDomain: cfg.SameDomain,
		MaxPages: cfg.MaxPages, UseBrowser: cfg.UseBrowser, Cache: cfg.Cache,
	})
}

func (e *Engine) runTracked(ctx context.Context, runID string, root Request) ([]Result, error) {
	if err := e.RunDeepTracked(ctx, runID, root); err != nil {
		_ = e.deps.Storage.FinishRun(ctx, runID, "failed")
		return nil, err
	}
	_ = e.deps.Storage.FinishRun(ctx, runID, "done")
	done, err := e.deps.Storage.RunURLsByStatus(ctx, runID, "done")
	if err != nil {
		return nil, err
	}
	var out []Result
	for _, u := range done {
		if r, err := e.GetCached(ctx, u); err == nil && r != nil {
			out = append(out, *r)
		}
	}
	return out, nil
}

// ListRuns returns recent tracked runs, newest first.
func (e *Engine) ListRuns(ctx context.Context) ([]RunInfo, error) {
	return e.deps.Storage.ListRuns(ctx)
}

// GetRun returns a single run by id.
func (e *Engine) GetRun(ctx context.Context, runID string) (*RunInfo, error) {
	return e.deps.Storage.GetRun(ctx, runID)
}
