package engine

import (
	"context"
	"net/url"
)

// defaultMaxPages bounds a deep crawl when Request.MaxPages is unset, so a
// cross-domain crawl cannot run away enqueueing the whole web.
const defaultMaxPages = 200

func pageCap(n int) int {
	if n <= 0 {
		return defaultMaxPages
	}
	return n
}

func (e *Engine) RunDeepTracked(ctx context.Context, runID string, root Request) error {
	if err := e.deps.Storage.AddRunURLs(ctx, runID, []string{root.URL}, 0); err != nil {
		return err
	}
	base, _ := url.Parse(root.URL)
	limit := pageCap(root.MaxPages)
	crawled := 0
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		pending, err := e.deps.Storage.PendingRunURLs(ctx, runID)
		if err != nil || len(pending) == 0 {
			return err
		}
		cur := pending[0]
		res, err := e.Run(ctx, Request{URL: cur.URL, Cache: root.Cache, UseBrowser: root.UseBrowser})
		if err != nil {
			// Detach the status write from ctx: if ctx is what failed,
			// the URL must still leave "pending" or the loop never ends.
			_ = e.deps.Storage.UpdateRunURL(context.WithoutCancel(ctx), runID, cur.URL, "failed", err.Error())
			continue
		}
		_ = e.deps.Storage.UpdateRunURL(ctx, runID, cur.URL, "done", "")
		crawled++
		if crawled >= limit {
			return nil
		}
		if cur.Depth >= root.MaxDepth {
			continue
		}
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
			_ = e.deps.Storage.AddRunURLs(ctx, runID, add, cur.Depth+1)
		}
	}
}
