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

func (e *Engine) RunDeep(ctx context.Context, root Request) ([]Result, error) {
	base, err := url.Parse(root.URL)
	if err != nil {
		return nil, err
	}
	limit := pageCap(root.MaxPages)
	seen := map[string]bool{root.URL: true}
	queue := []struct {
		URL   string
		Depth int
	}{{root.URL, 0}}
	var out []Result
	for len(queue) > 0 {
		if err := ctx.Err(); err != nil {
			return out, err
		}
		if len(out) >= limit {
			break
		}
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
			// Stop enqueueing once the queue plus crawled pages can reach
			// the cap, so a hub page cannot balloon the queue in memory.
			if len(out)+len(queue) >= limit {
				break
			}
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
