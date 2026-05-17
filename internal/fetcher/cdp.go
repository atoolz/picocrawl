package fetcher

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/fetch"
	"github.com/chromedp/cdproto/network"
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

	// The remote browser resolves DNS and follows redirects on its own, so
	// screening only the initial URL leaves an SSRF hole. Enabling the Fetch
	// domain pauses every request the page makes (including each redirect
	// hop and subresource); each is re-screened before being allowed.
	var (
		mu      sync.Mutex
		blocked error
	)
	if !c.opts.AllowPrivateHosts {
		chromedp.ListenTarget(tCtx, func(ev any) {
			paused, ok := ev.(*fetch.EventRequestPaused)
			if !ok {
				return
			}
			go func() {
				exec := cdp.WithExecutor(tCtx, chromedp.FromContext(tCtx).Target)
				if err := screenHost(tCtx, paused.Request.URL); err != nil {
					mu.Lock()
					if blocked == nil {
						blocked = err
					}
					mu.Unlock()
					_ = fetch.FailRequest(paused.RequestID, network.ErrorReasonBlockedByClient).Do(exec)
					return
				}
				_ = fetch.ContinueRequest(paused.RequestID).Do(exec)
			}()
		})
	}

	var actions []chromedp.Action
	if !c.opts.AllowPrivateHosts {
		actions = append(actions, fetch.Enable())
	}
	var html string
	actions = append(actions,
		chromedp.Navigate(url),
		chromedp.WaitReady("body", chromedp.ByQuery),
		chromedp.OuterHTML("html", &html),
	)

	if err := chromedp.Run(tCtx, actions...); err != nil {
		mu.Lock()
		b := blocked
		mu.Unlock()
		if b != nil {
			return engine.FetchedPage{}, b
		}
		return engine.FetchedPage{}, err
	}
	return engine.FetchedPage{
		URL:         url,
		Status:      200,
		ContentType: "text/html",
		Body:        []byte(html),
	}, nil
}
