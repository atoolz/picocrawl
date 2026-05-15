package engine

import (
	"context"
	"net/url"
)

func (e *Engine) RunDeep(ctx context.Context, root Request) ([]Result, error) {
	base, err := url.Parse(root.URL)
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{root.URL: true}
	queue := []struct {
		URL   string
		Depth int
	}{{root.URL, 0}}
	var out []Result
	for len(queue) > 0 {
		head := queue[0]
		queue = queue[1:]
		res, err := e.Run(ctx, Request{URL: head.URL, Cache: root.Cache, UseBrowser: root.UseBrowser})
		if err != nil {
			continue
		}
		out = append(out, res)
		if head.Depth >= root.MaxDepth {
			continue
		}
		for _, link := range res.Meta.Links {
			if seen[link] {
				continue
			}
			if root.SameDomain {
				u, err := url.Parse(link)
				if err != nil || u.Host != base.Host {
					continue
				}
			}
			seen[link] = true
			queue = append(queue, struct {
				URL   string
				Depth int
			}{link, head.Depth + 1})
		}
	}
	return out, nil
}

func (e *Engine) RunDeepTracked(ctx context.Context, runID string, root Request) error {
	if err := e.deps.Storage.AddRunURLs(ctx, runID, []string{root.URL}); err != nil {
		return err
	}
	base, _ := url.Parse(root.URL)
	for {
		pending, err := e.deps.Storage.PendingRunURLs(ctx, runID)
		if err != nil || len(pending) == 0 {
			return err
		}
		u := pending[0]
		res, err := e.Run(ctx, Request{URL: u, Cache: root.Cache, UseBrowser: root.UseBrowser})
		if err != nil {
			_ = e.deps.Storage.UpdateRunURL(ctx, runID, u, "failed", err.Error())
			continue
		}
		_ = e.deps.Storage.UpdateRunURL(ctx, runID, u, "done", "")
		if root.MaxDepth > 0 {
			var add []string
			for _, link := range res.Meta.Links {
				if root.SameDomain {
					lu, err := url.Parse(link)
					if err != nil || lu.Host != base.Host {
						continue
					}
				}
				add = append(add, link)
			}
			if len(add) > 0 {
				_ = e.deps.Storage.AddRunURLs(ctx, runID, add)
			}
		}
	}
}
