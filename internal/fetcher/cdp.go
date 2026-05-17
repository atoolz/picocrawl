package fetcher

import (
	"context"
	"errors"
	"time"

	"github.com/chromedp/chromedp"

	"github.com/picocrawl/picocrawl/internal/engine"
)

type CDPOptions struct {
	Endpoint string
	Timeout  time.Duration
	// AllowPrivateHosts disables the SSRF guard that blocks loopback,
	// private, and link-local targets. Leave false on network surfaces.
	AllowPrivateHosts bool
}

type CDP struct {
	opts CDPOptions
}

func NewCDP(opts CDPOptions) (*CDP, error) {
	if opts.Endpoint == "" {
		return nil, errors.New("cdp endpoint required")
	}
	if opts.Timeout == 0 {
		opts.Timeout = 30 * time.Second
	}
	return &CDP{opts: opts}, nil
}

func (c *CDP) Fetch(ctx context.Context, url string, headers map[string]string) (engine.FetchedPage, error) {
	if !c.opts.AllowPrivateHosts {
		if err := screenHost(ctx, url); err != nil {
			return engine.FetchedPage{}, err
		}
	}
	allocCtx, cancelAlloc := chromedp.NewRemoteAllocator(ctx, c.opts.Endpoint)
	defer cancelAlloc()
	tCtx, cancel := chromedp.NewContext(allocCtx)
	defer cancel()
	tCtx, cancelTo := context.WithTimeout(tCtx, c.opts.Timeout)
	defer cancelTo()

	var html string
	err := chromedp.Run(tCtx,
		chromedp.Navigate(url),
		chromedp.WaitReady("body", chromedp.ByQuery),
		chromedp.OuterHTML("html", &html),
	)
	if err != nil {
		return engine.FetchedPage{}, err
	}
	return engine.FetchedPage{
		URL:         url,
		Status:      200,
		ContentType: "text/html",
		Body:        []byte(html),
	}, nil
}
