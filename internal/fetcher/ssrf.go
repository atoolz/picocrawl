package fetcher

import (
	"context"
	"fmt"
	"net"
	"net/url"
)

// isBlockedIP reports whether ip is loopback, private, link-local, multicast,
// or unspecified, the address ranges an SSRF attacker would target.
func isBlockedIP(ip net.IP) bool {
	return ip.IsLoopback() || ip.IsPrivate() ||
		ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() ||
		ip.IsInterfaceLocalMulticast() || ip.IsMulticast() ||
		ip.IsUnspecified()
}

// screenHost resolves the host of rawURL and returns an error when any
// resolved address is non-public. It is the SSRF guard for fetchers that
// cannot intercept dialing (the CDP fetcher hands the URL to a remote
// browser). The HTTP fetcher uses dialContext instead, which also covers
// redirect hops.
func screenHost(ctx context.Context, rawURL string) error {
	u, err := url.Parse(rawURL)
	if err != nil {
		return err
	}
	host := u.Hostname()
	if host == "" {
		return fmt.Errorf("no host in url %s", rawURL)
	}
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
