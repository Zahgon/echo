package middleware

import (
	"math/rand"
	"net/http"
	"net/url"
	"regexp"
	"sync"

	"github.com/labstack/echo/v5"
)

type ProxyConfig struct {
	Skipper Skipper

	Balancer ProxyBalancer

	RetryCount int

	RetryFilter func(c *echo.Context, e error) bool

	ErrorHandler func(c *echo.Context, err error) error

	Rewrite map[string]string

	RegexRewrite map[*regexp.Regexp]string

	ContextKey string

	Transport http.RoundTripper

	ModifyResponse func(*http.Response) error
}

type ProxyTarget struct {
	Name string
	URL  *url.URL
	Meta map[string]any
}

type ProxyBalancer interface {
	AddTarget(target *ProxyTarget) bool
	RemoveTarget(targetName string) bool
	Next(c *echo.Context) (*ProxyTarget, error)
}

type commonBalancer struct {
	targets []*ProxyTarget
	mutex   sync.Mutex
}

type randomBalancer struct {
	commonBalancer
	random *rand.Rand
}

type roundRobinBalancer struct {
	commonBalancer

	i int
}

var DefaultProxyConfig = ProxyConfig{
	Skipper:    DefaultSkipper,
	ContextKey: "target",
}

func proxyRaw(c *echo.Context, t *ProxyTarget, config ProxyConfig) http.Handler {
	_ = "STUB: not implemented"
	return *new(http.Handler)
}

func NewRandomBalancer(targets []*ProxyTarget) ProxyBalancer {
	_ = "STUB: not implemented"
	return *new(ProxyBalancer)
}

func NewRoundRobinBalancer(targets []*ProxyTarget) ProxyBalancer {
	_ = "STUB: not implemented"
	return *new(ProxyBalancer)
}

func (b *commonBalancer) AddTarget(target *ProxyTarget) bool {
	_ = "STUB: not implemented"
	return false
}

func (b *commonBalancer) RemoveTarget(name string) bool { _ = "STUB: not implemented"; return false }

func (b *randomBalancer) Next(c *echo.Context) (*ProxyTarget, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (b *roundRobinBalancer) Next(c *echo.Context) (*ProxyTarget, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func Proxy(balancer ProxyBalancer) echo.MiddlewareFunc {
	_ = "STUB: not implemented"
	return *new(echo.MiddlewareFunc)
}

func ProxyWithConfig(config ProxyConfig) echo.MiddlewareFunc {
	_ = "STUB: not implemented"
	return *new(echo.MiddlewareFunc)
}

func (config ProxyConfig) ToMiddleware() (echo.MiddlewareFunc, error) {
	_ = "STUB: not implemented"
	return *new(echo.MiddlewareFunc), nil
}

const StatusCodeContextCanceled = 499

func proxyHTTP(c *echo.Context, tgt *ProxyTarget, config ProxyConfig) http.Handler {
	_ = "STUB: not implemented"
	return *new(http.Handler)
}
