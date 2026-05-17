package fetcher

import (
	"context"
	"fmt"
	"net"
	"net/url"
	"sync"
)

// isBlockedIP reports whether ip is loopback, private, link-local, multicast,
// or unspecified, the address ranges an SSRF attacker would target.
func isBlockedIP(ip net.IP) bool {
	return ip.IsLoopback() || ip.IsPrivate() ||
		ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() ||
		ip.IsInterfaceLocalMulticast() || ip.IsMulticast() ||
		ip.IsUnspecified()
}

// hostOf extracts the hostname from rawURL, erroring when absent.
func hostOf(rawURL string) (string, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return "", err
	}
	host := u.Hostname()
	if host == "" {
		return "", fmt.Errorf("no host in url %s", rawURL)
	}
	return host, nil
}

// screenHostname resolves host and returns an error when any resolved
// address is non-public.
func screenHostname(ctx context.Context, host string) error {
	if ip := net.ParseIP(host); ip != nil {
		if isBlockedIP(ip) {
			return fmt.Errorf("blocked non-public address %s", ip)
		}
		return nil
	}
	ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
	if err != nil {
		return err
	}
	if len(ips) == 0 {
		return fmt.Errorf("no addresses for host %s", host)
	}
	for _, ip := range ips {
		if isBlockedIP(ip.IP) {
			return fmt.Errorf("blocked non-public address %s for host %s", ip.IP, host)
		}
	}
	return nil
}

// screenHost resolves the host of rawURL and returns an error when any
// resolved address is non-public. It is the SSRF guard for fetchers that
// cannot intercept dialing (the CDP fetcher hands the URL to a remote
// browser). The HTTP fetcher uses dialContext instead, which also covers
// redirect hops.
//
// Note: the remote browser resolves DNS independently, so a sub-second DNS
// rebinding window between this check and the browser's own lookup is not
// closed here. The HTTP fetcher's dialContext does not have this gap.
func screenHost(ctx context.Context, rawURL string) error {
	host, err := hostOf(rawURL)
	if err != nil {
		return err
	}
	return screenHostname(ctx, host)
}

// hostScreener screens URLs against the SSRF rules while caching the result
// per hostname. A single browser page fetch fires many subresource requests,
// often to the same hosts; the cache collapses those into one DNS lookup.
type hostScreener struct {
	cache sync.Map // host -> error (nil interface means allowed)
}

func (h *hostScreener) screen(ctx context.Context, rawURL string) error {
	host, err := hostOf(rawURL)
	if err != nil {
		return err
	}
	if v, ok := h.cache.Load(host); ok {
		if v == nil {
			return nil
		}
		return v.(error)
	}
	res := screenHostname(ctx, host)
	h.cache.Store(host, res)
	return res
}
