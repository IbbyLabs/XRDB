package server

import (
	"net"
	"net/http"
	"net/netip"
	"strings"
)

// proxyTrust decides whether the forwarded headers on a request may be
// believed. Anything derived from X-Forwarded-* or CF-Connecting-IP is client
// input: a peer that is not a known proxy can put whatever it likes there.
type proxyTrust struct {
	// all trusts every peer. It is what the deployment needs when the proxy
	// address is not predictable, and it is opt-in for exactly that reason.
	all  bool
	nets []netip.Prefix
}

// defaultTrustedProxyCIDRs is the trust set when nothing is configured:
// loopback plus the private ranges. It covers the ordinary topology, where a
// reverse proxy shares a Docker network or the host with XRDB, while a request
// arriving straight off the internet still cannot claim to be someone else.
var defaultTrustedProxyCIDRs = []string{
	"127.0.0.0/8",
	"::1/128",
	"10.0.0.0/8",
	"172.16.0.0/12",
	"192.168.0.0/16",
	"fc00::/7",
}

// newProxyTrust builds the trust set.
//
// trustAll comes from XRDB_TRUST_PROXY_HEADERS and wins outright. Otherwise
// list is XRDB_TRUSTED_PROXIES: a comma-separated set of CIDRs or bare
// addresses replacing the defaults. Unparseable entries are skipped rather
// than fatal, so one typo cannot take the service down; if every entry is bad
// the result trusts nothing, which fails closed.
func newProxyTrust(list string, trustAll bool) proxyTrust {
	if trustAll {
		return proxyTrust{all: true}
	}
	entries := splitList(list)
	explicit := len(entries) > 0
	if !explicit {
		entries = defaultTrustedProxyCIDRs
	}
	t := proxyTrust{}
	for _, e := range entries {
		if p, err := netip.ParsePrefix(e); err == nil {
			t.nets = append(t.nets, p)
			continue
		}
		if addr, err := netip.ParseAddr(e); err == nil {
			t.nets = append(t.nets, netip.PrefixFrom(addr, addr.BitLen()))
		}
	}
	return t
}

func splitList(v string) []string {
	var out []string
	for _, part := range strings.Split(v, ",") {
		if p := strings.TrimSpace(part); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// trusts reports whether headers from this peer may be believed.
func (t proxyTrust) trusts(remoteAddr string) bool {
	if t.all {
		return true
	}
	addr, ok := parseHostAddr(remoteAddr)
	if !ok {
		return false
	}
	for _, n := range t.nets {
		if n.Contains(addr) {
			return true
		}
	}
	return false
}

// parseHostAddr pulls the IP out of a RemoteAddr, which normally carries a
// port. An IPv4-mapped IPv6 address is unmapped so it matches an IPv4 prefix.
func parseHostAddr(remoteAddr string) (netip.Addr, bool) {
	host := remoteAddr
	if h, _, err := net.SplitHostPort(remoteAddr); err == nil {
		host = h
	}
	// A zone suffix (fe80::1%eth0) is not part of the address for matching.
	if i := strings.IndexByte(host, '%'); i >= 0 {
		host = host[:i]
	}
	addr, err := netip.ParseAddr(host)
	if err != nil {
		return netip.Addr{}, false
	}
	return addr.Unmap(), true
}

// bareHost strips the port a peer address carries. The port changes with every
// TCP connection, so an address keyed with one identifies a connection rather
// than a caller.
func bareHost(remoteAddr string) string {
	if addr, ok := parseHostAddr(remoteAddr); ok {
		return addr.String()
	}
	if h, _, err := net.SplitHostPort(remoteAddr); err == nil {
		return h
	}
	return remoteAddr
}

// clientIP returns the originating client address. Forwarded headers are only
// consulted when the immediate peer is a trusted proxy; otherwise the peer
// address is the truth, because anything else is caller-supplied.
//
// CF-Connecting-Ip is honoured only when the hop that reached our proxy (or
// XRDB itself) is a Cloudflare address, because only Cloudflare overwrites it;
// any other client can set it to whatever it likes.
func clientIP(r *http.Request, trust proxyTrust) string {
	if !trust.trusts(r.RemoteAddr) {
		if cf, ok := cloudflareClient(r, bareHost(r.RemoteAddr), false); ok {
			return cf
		}
		return bareHost(r.RemoteAddr)
	}
	hop := bareHost(r.RemoteAddr)
	if fwd := r.Header.Get("X-Forwarded-For"); fwd != "" {
		hop = forwardedClient(fwd, trust)
	}
	if cf, ok := cloudflareClient(r, hop, trust.all); ok {
		return cf
	}
	return hop
}

// cloudflareClient returns CF-Connecting-Ip when hop is a Cloudflare edge
// address (or every header is trusted) and the header holds a valid IP.
func cloudflareClient(r *http.Request, hop string, trustsEveryHeader bool) (string, bool) {
	cf := strings.TrimSpace(r.Header.Get("CF-Connecting-Ip"))
	if cf == "" || (!trustsEveryHeader && !isCloudflareAddr(hop)) {
		return "", false
	}
	addr, err := netip.ParseAddr(cf)
	if err != nil {
		return "", false
	}
	return addr.Unmap().String(), true
}

// cloudflareRangesFetched is when cloudflareRanges was copied from cloudflare.com/ips;
// a test fails once it is a year old so the list gets refreshed.
const cloudflareRangesFetched = "2026-11-27"

// cloudflareRanges is Cloudflare's published edge list.
var cloudflareRanges = mustPrefixes(
	"173.245.48.0/20", "103.21.244.0/22", "103.22.200.0/22", "103.31.4.0/22", "141.101.64.0/18",
	"108.162.192.0/18", "190.93.240.0/20", "188.114.96.0/20", "197.234.240.0/22", "198.41.128.0/17",
	"162.158.0.0/15", "104.16.0.0/13", "104.24.0.0/14", "172.64.0.0/13", "131.0.72.0/22",
	"2400:cb00::/32", "2606:4700::/32", "2803:f800::/32", "2405:b500::/32", "2405:8100::/32",
	"2a06:98c0::/29", "2c0f:f248::/32",
)

func mustPrefixes(cidrs ...string) []netip.Prefix {
	out := make([]netip.Prefix, 0, len(cidrs))
	for _, c := range cidrs {
		out = append(out, netip.MustParsePrefix(c))
	}
	return out
}

func isCloudflareAddr(host string) bool {
	addr, ok := parseHostAddr(host)
	if !ok {
		return false
	}
	for _, p := range cloudflareRanges {
		if p.Contains(addr) {
			return true
		}
	}
	return false
}

// forwardedClient picks the client from an X-Forwarded-For chain. Each proxy
// appends the address it saw, so entries a client wrote sit on the left; the
// right-most entry that is not a trusted proxy is the last one a trusted hop
// vouches for. A chain made only of trusted addresses yields its left-most.
func forwardedClient(fwd string, trust proxyTrust) string {
	parts := strings.Split(fwd, ",")
	for i := len(parts) - 1; i >= 0; i-- {
		entry := strings.TrimSpace(parts[i])
		if entry == "" {
			continue
		}
		if !trust.trusts(entry) {
			return entry
		}
	}
	return strings.TrimSpace(parts[0])
}

// forwardedScheme returns the scheme the client actually used, falling back to
// the connection's own when the hint cannot be trusted.
func forwardedScheme(r *http.Request, trust proxyTrust) string {
	if trust.trusts(r.RemoteAddr) {
		if proto := r.Header.Get("X-Forwarded-Proto"); proto != "" {
			if i := strings.IndexByte(proto, ','); i >= 0 {
				proto = proto[:i]
			}
			if proto = strings.TrimSpace(proto); proto == "https" || proto == "http" {
				return proto
			}
		}
	}
	if r.TLS != nil {
		return "https"
	}
	return "http"
}

// forwardedHost returns the host the client addressed, falling back to the
// request's own Host header.
func forwardedHost(r *http.Request, trust proxyTrust) string {
	if trust.trusts(r.RemoteAddr) {
		if h := r.Header.Get("X-Forwarded-Host"); h != "" {
			if i := strings.IndexByte(h, ','); i >= 0 {
				h = h[:i]
			}
			if h = strings.TrimSpace(h); h != "" {
				return h
			}
		}
	}
	return r.Host
}

// callingWorker returns CF-Worker when the request came through a proxy whose headers are trusted or a Cloudflare edge.
func callingWorker(r *http.Request, trust proxyTrust) string {
	if !trust.trusts(r.RemoteAddr) && !isCloudflareAddr(bareHost(r.RemoteAddr)) {
		return ""
	}
	return r.Header.Get("CF-Worker")
}
