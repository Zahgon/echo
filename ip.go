package echo

import (
	"net"
	"net/http"
)

type ipChecker struct {
	trustExtraRanges []*net.IPNet
	trustLoopback    bool
	trustLinkLocal   bool
	trustPrivateNet  bool
}

type TrustOption func(*ipChecker)

func TrustLoopback(v bool) TrustOption { _ = "STUB: not implemented"; return *new(TrustOption) }

func TrustLinkLocal(v bool) TrustOption { _ = "STUB: not implemented"; return *new(TrustOption) }

func TrustPrivateNet(v bool) TrustOption { _ = "STUB: not implemented"; return *new(TrustOption) }

func TrustIPRange(ipRange *net.IPNet) TrustOption {
	_ = "STUB: not implemented"
	return *new(TrustOption)
}

func newIPChecker(configs []TrustOption) *ipChecker { _ = "STUB: not implemented"; return nil }

func (c *ipChecker) trust(ip net.IP) bool { _ = "STUB: not implemented"; return false }

type IPExtractor func(*http.Request) string

func ExtractIPDirect() IPExtractor { _ = "STUB: not implemented"; return *new(IPExtractor) }

func extractIP(req *http.Request) string { _ = "STUB: not implemented"; return "" }

func ExtractIPFromRealIPHeader(options ...TrustOption) IPExtractor {
	_ = "STUB: not implemented"
	return *new(IPExtractor)
}

func ExtractIPFromXFFHeader(options ...TrustOption) IPExtractor {
	_ = "STUB: not implemented"
	return *new(IPExtractor)
}

func LegacyIPExtractor() IPExtractor { _ = "STUB: not implemented"; return *new(IPExtractor) }

func legacyIPExtractor(req *http.Request) string { _ = "STUB: not implemented"; return "" }
