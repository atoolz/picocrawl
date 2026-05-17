package fetcher

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"sync"
	"sync/atomic"
	"time"

	"github.com/picocrawl/picocrawl/internal/engine"
	"github.com/temoto/robotstxt"
	"golang.org/x/time/rate"
)

type HTTPOptions struct {
	UserAgent string
	// UserAgents, when non-empty, are rotated per request.
	UserAgents  []string
	Timeout     time.Duration
	RatePerHost float64
	// RespectRobots enables robots.txt checks before fetching.
	RespectRobots bool
	MaxBodyBytes  int64
	// AllowPrivateHosts disables the SSRF guard that blocks loopback,
	// private, and link-local addresses. Leave false on network surfaces.
	AllowPrivateHosts bool
}

const defaultMaxBodyBytes = 10 << 20 // 10 MiB

type HTTP struct {
	opts   HTTPOptions
	cli    *http.Client
	rng    uint32
	mu     sync.Mutex
	rates  map[string]*rate.Limiter
	robots map[string]*robotstxt.RobotsData
}

func NewHTTP(opts HTTPOptions) *HTTP {
	if opts.Timeout == 0 {
		opts.Timeout = 30 * time.Second
	}
	if opts.UserAgent == "" {
		opts.UserAgent = "picocrawl/0"
	}
	if opts.MaxBodyBytes <= 0 {
		opts.MaxBodyBytes = defaultMaxBodyBytes
	}
	h := &HTTP{opts: opts}
	h.cli = &http.Client{
		Timeout: opts.Timeout,
		Transport: &http.Transport{
			Proxy:                 http.ProxyFromEnvironment,
			DialContext:           h.dialContext,
			ForceAttemptHTTP2:     true,
			MaxIdleConns:          100,
			IdleConnTimeout:       90 * time.Second,
			TLSHandshakeTimeout:   10 * time.Second,
			ExpectContinueTimeout: time.Second,
		},
	}
	return h
}

// dialContext resolves the target host and refuses to connect to loopback,
// private, or link-local addresses unless AllowPrivateHosts is set. It dials
// the validated IP directly, so the guard also covers redirect hops and DNS
// rebinding. This is the SSRF defense for the REST and MCP surfaces.
func (h *HTTP) dialContext(ctx context.Context, network, addr string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return nil, err
	}
	ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
	if err != nil {
		return nil, err
	}
	if len(ips) == 0 {
		return nil, fmt.Errorf("no addresses for host %s", host)
	}
	if !h.opts.AllowPrivateHosts {
		for _, ip := range ips {
			if isBlockedIP(ip.IP) {
				return nil, fmt.Errorf("blocked non-public address %s for host %s", ip.IP, host)
			}
		}
	}
	d := &net.Dialer{Timeout: 10 * time.Second, KeepAlive: 30 * time.Second}
	var lastErr error
	for _, ip := range ips {
		conn, err := d.DialContext(ctx, network, net.JoinHostPort(ip.IP.String(), port))
		if err == nil {
			return conn, nil
		}
		lastErr = err
	}
	return nil, lastErr
}

// isBlockedIP reports whether ip is loopback, private, link-local, multicast,
// or unspecified, the address ranges an SSRF attacker would target.
func isBlockedIP(ip net.IP) bool {
	return ip.IsLoopback() || ip.IsPrivate() ||
		ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() ||
		ip.IsInterfaceLocalMulticast() || ip.IsMulticast() ||
		ip.IsUnspecified()
}

func (h *HTTP) pickUA() string {
	if len(h.opts.UserAgents) > 0 {
		idx := atomic.AddUint32(&h.rng, 1) % uint32(len(h.opts.UserAgents))
		return h.opts.UserAgents[idx]
	}
	return h.opts.UserAgent
}

func (h *HTTP) limiter(host string) *rate.Limiter {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.rates == nil {
		h.rates = map[string]*rate.Limiter{}
	}
	lim, ok := h.rates[host]
	if !ok {
		per := h.opts.RatePerHost
		if per <= 0 {
			per = 2 // 2 req/sec default
		}
		lim = rate.NewLimiter(rate.Limit(per), 1)
		h.rates[host] = lim
	}
	return lim
}

// allowed checks the per-host robots.txt for the target URL. When
// RespectRobots is disabled it returns true without any network access.
func (h *HTTP) allowed(ctx context.Context, target string) bool {
	if !h.opts.RespectRobots {
		return true
	}
	u, err := url.Parse(target)
	if err != nil || u.Host == "" {
		return true
	}

	h.mu.Lock()
	if h.robots == nil {
		h.robots = map[string]*robotstxt.RobotsData{}
	}
	data, cached := h.robots[u.Host]
	h.mu.Unlock()

	if !cached {
		data = h.fetchRobots(ctx, u.Scheme, u.Host)
		h.mu.Lock()
		h.robots[u.Host] = data
		h.mu.Unlock()
	}
	if data == nil {
		return true
	}

	path := u.Path
	if path == "" {
		path = "/"
	}
	group := data.FindGroup(h.pickUA())
	if group == nil {
		return true
	}
	return group.Test(path)
}

// fetchRobots retrieves and parses a host's robots.txt exactly once.
// Any error or non-200 response fails open (allow all).
func (h *HTTP) fetchRobots(ctx context.Context, scheme, host string) *robotstxt.RobotsData {
	if scheme == "" {
		scheme = "https"
	}
	robotsURL := scheme + "://" + host + "/robots.txt"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, robotsURL, nil)
	if err != nil {
		return allowAll()
	}
	req.Header.Set("User-Agent", h.pickUA())
	resp, err := h.cli.Do(req)
	if err != nil {
		return allowAll()
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return allowAll()
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return allowAll()
	}
	data, err := robotstxt.FromBytes(body)
	if err != nil {
		return allowAll()
	}
	return data
}

// allowAll returns an empty RobotsData that permits every path.
func allowAll() *robotstxt.RobotsData {
	data, _ := robotstxt.FromBytes(nil)
	return data
}

func (h *HTTP) Fetch(ctx context.Context, rawURL string, headers map[string]string) (engine.FetchedPage, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return engine.FetchedPage{}, err
	}

	if !h.allowed(ctx, rawURL) {
		return engine.FetchedPage{}, fmt.Errorf("blocked by robots.txt: %s", rawURL)
	}

	if err := h.limiter(u.Host).Wait(ctx); err != nil {
		return engine.FetchedPage{}, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return engine.FetchedPage{}, err
	}
	req.Header.Set("User-Agent", h.pickUA())
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := h.cli.Do(req)
	if err != nil {
		return engine.FetchedPage{}, err
	}
	defer resp.Body.Close()
	limit := h.opts.MaxBodyBytes
	body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return engine.FetchedPage{}, err
	}
	if int64(len(body)) > limit {
		return engine.FetchedPage{}, fmt.Errorf("response body exceeds %d bytes: %s", limit, rawURL)
	}
	return engine.FetchedPage{
		URL:         rawURL,
		Status:      resp.StatusCode,
		ContentType: resp.Header.Get("Content-Type"),
		Body:        body,
	}, nil
}
