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
