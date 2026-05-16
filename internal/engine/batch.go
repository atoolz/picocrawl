package engine

import (
	"context"
	"sync"
)

// BatchOptions configures RunBatch behaviour.
type BatchOptions struct {
	Concurrency int
	Cache       bool
	UseBrowser  string
}

// RunBatch fetches a slice of URLs concurrently using a worker pool and
// returns one Result per URL in the same order. The first non-nil error is
// returned; successful results are still populated.
func (e *Engine) RunBatch(ctx context.Context, urls []string, opts BatchOptions) ([]Result, error) {
	if opts.Concurrency <= 0 {
		opts.Concurrency = 4
	}
	sem := make(chan struct{}, opts.Concurrency)
	var wg sync.WaitGroup
	out := make([]Result, len(urls))
	errs := make([]error, len(urls))
	for i, u := range urls {
		wg.Add(1)
		sem <- struct{}{}
		go func(i int, u string) {
			defer wg.Done()
			defer func() { <-sem }()
			r, err := e.Run(ctx, Request{URL: u, Cache: opts.Cache, UseBrowser: opts.UseBrowser})
			if err != nil {
				r = Result{URL: u, Error: err.Error()}
			}
			out[i] = r
			errs[i] = err
		}(i, u)
	}
	wg.Wait()
	return out, joinErrs(errs)
}

func joinErrs(errs []error) error {
	var first error
	for _, e := range errs {
		if e != nil {
			if first == nil {
				first = e
			}
		}
	}
	return first
}
