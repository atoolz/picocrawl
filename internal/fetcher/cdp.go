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

	"github.com/andreahlert/picocrawl/internal/engine"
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
	// One screener per fetch: a page fires many subresource requests, often
	// to the same hosts, and the screener collapses those into one DNS
	// lookup per host.
	screener := &hostScreener{}
	if !c.opts.AllowPrivateHosts {
		if err := screener.screen(ctx, url); err != nil {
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
				if err := screener.screen(tCtx, paused.Request.URL); err != nil {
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
	if !c.opts.AllowPrivateHosts {
		actions = append(actions, fetch.Disable())
	}

	// A blocked subresource (image, script, tracker) is failed in the
	// interceptor but does not abort the page render, so `blocked` is only
	// consulted when chromedp.Run itself errors, i.e. when the blocked
	// request was the navigation itself or a redirect hop of it.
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
