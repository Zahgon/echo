package middleware

import (
	"net/http"

	"github.com/labstack/echo/v5"
)

const CSRFUsingSecFetchSite = "_echo_csrf_using_sec_fetch_site_"

type CSRFConfig struct {
	Skipper Skipper

	TrustedOrigins []string

	AllowSecFetchSiteFunc func(c *echo.Context) (bool, error)

	TokenLength uint8

	TokenLookup string `yaml:"token_lookup"`

	Generator func() string

	ContextKey string

	CookieName string

	CookieDomain string

	CookiePath string

	CookieMaxAge int

	CookieSecure bool

	CookieHTTPOnly bool

	CookieSameSite http.SameSite

	ErrorHandler func(c *echo.Context, err error) error
}

var ErrCSRFInvalid = &echo.HTTPError{Code: http.StatusForbidden, Message: "invalid csrf token"}

var DefaultCSRFConfig = CSRFConfig{
	Skipper:        DefaultSkipper,
	TokenLength:    32,
	TokenLookup:    "header:" + echo.HeaderXCSRFToken,
	ContextKey:     "csrf",
	CookieName:     "_csrf",
	CookieMaxAge:   86400,
	CookieSameSite: http.SameSiteDefaultMode,
}

func CSRF() echo.MiddlewareFunc { _ = "STUB: not implemented"; return *new(echo.MiddlewareFunc) }

func CSRFWithConfig(config CSRFConfig) echo.MiddlewareFunc {
	_ = "STUB: not implemented"
	return *new(echo.MiddlewareFunc)
}

func (config CSRFConfig) ToMiddleware() (echo.MiddlewareFunc, error) {
	_ = "STUB: not implemented"
	return *new(echo.MiddlewareFunc), nil
}

func validateCSRFToken(token, clientToken string) bool { _ = "STUB: not implemented"; return false }

var safeMethods = []string{http.MethodGet, http.MethodHead, http.MethodOptions, http.MethodTrace}

func (config CSRFConfig) checkSecFetchSiteRequest(c *echo.Context) (bool, error) {
	_ = "STUB: not implemented"
	return false, nil
}
