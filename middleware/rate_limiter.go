package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/labstack/echo/v5"
	"golang.org/x/time/rate"
)

const (
	HeaderXRateLimitLimit     = "X-RateLimit-Limit"
	HeaderXRateLimitRemaining = "X-RateLimit-Remaining"
)

type RateLimiterStore interface {
	Allow(identifier string) (bool, error)
}

type RateLimiterStoreContext interface {
	AllowContext(c *echo.Context, identifier string) (bool, error)
}

type RateLimiterConfig struct {
	Skipper    Skipper
	BeforeFunc BeforeFunc

	IdentifierExtractor Extractor

	Store RateLimiterStore

	ErrorHandler func(c *echo.Context, err error) error

	DenyHandler func(c *echo.Context, identifier string, err error) error
}

type Extractor func(c *echo.Context) (string, error)

var ErrRateLimitExceeded = echo.NewHTTPError(http.StatusTooManyRequests, "rate limit exceeded")

var ErrExtractorError = echo.NewHTTPError(http.StatusForbidden, "error while extracting identifier")

var DefaultRateLimiterConfig = RateLimiterConfig{
	Skipper: DefaultSkipper,
	IdentifierExtractor: func(ctx *echo.Context) (string, error) {
		id := ctx.RealIP()
		return id, nil
	},
	ErrorHandler: func(c *echo.Context, err error) error {
		return ErrExtractorError.Wrap(err)
	},
	DenyHandler: func(c *echo.Context, identifier string, err error) error {
		return ErrRateLimitExceeded.Wrap(err)
	},
}

func RateLimiter(store RateLimiterStore) echo.MiddlewareFunc {
	_ = "STUB: not implemented"
	return *new(echo.MiddlewareFunc)
}

func RateLimiterWithConfig(config RateLimiterConfig) echo.MiddlewareFunc {
	_ = "STUB: not implemented"
	return *new(echo.MiddlewareFunc)
}

func (config RateLimiterConfig) ToMiddleware() (echo.MiddlewareFunc, error) {
	_ = "STUB: not implemented"
	return *new(echo.MiddlewareFunc), nil
}

type RateLimiterMemoryStore struct {
	visitors    map[string]*Visitor
	mutex       sync.Mutex
	rate        float64
	burst       int
	expiresIn   time.Duration
	lastCleanup time.Time

	timeNow func() time.Time
}

type Visitor struct {
	*rate.Limiter
	lastSeen time.Time
}

func NewRateLimiterMemoryStore(rateLimit float64) (store *RateLimiterMemoryStore) {
	_ = "STUB: not implemented"
	return nil
}

func NewRateLimiterMemoryStoreWithConfig(config RateLimiterMemoryStoreConfig) (store *RateLimiterMemoryStore) {
	_ = "STUB: not implemented"
	return nil
}

type RateLimiterMemoryStoreConfig struct {
	Rate      float64
	Burst     int
	ExpiresIn time.Duration
}

var DefaultRateLimiterMemoryStoreConfig = RateLimiterMemoryStoreConfig{
	ExpiresIn: 3 * time.Minute,
}

func (store *RateLimiterMemoryStore) Allow(identifier string) (bool, error) {
	_ = "STUB: not implemented"
	return false, nil
}

func (store *RateLimiterMemoryStore) AllowContext(c *echo.Context, identifier string) (bool, error) {
	_ = "STUB: not implemented"
	return false, nil
}

func (store *RateLimiterMemoryStore) allow(identifier string) (*rate.Limiter, bool) {
	_ = "STUB: not implemented"
	return nil, false
}

func (store *RateLimiterMemoryStore) setRateLimitHeaders(c *echo.Context, limiter *rate.Limiter, allowed bool) {
	_ = "STUB: not implemented"
	return
}

func (store *RateLimiterMemoryStore) cleanupStaleVisitors(now time.Time) {
	_ = "STUB: not implemented"
	return
}
