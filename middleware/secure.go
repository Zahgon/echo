package middleware

import (
	"github.com/labstack/echo/v5"
)

type SecureConfig struct {
	Skipper Skipper

	XSSProtection string

	ContentTypeNosniff string

	XFrameOptions string

	HSTSMaxAge int

	HSTSExcludeSubdomains bool

	ContentSecurityPolicy string

	CSPReportOnly bool

	HSTSPreloadEnabled bool

	ReferrerPolicy string
}

var DefaultSecureConfig = SecureConfig{
	Skipper:            DefaultSkipper,
	XSSProtection:      "1; mode=block",
	ContentTypeNosniff: "nosniff",
	XFrameOptions:      "SAMEORIGIN",
	HSTSPreloadEnabled: false,
}

func Secure() echo.MiddlewareFunc { _ = "STUB: not implemented"; return *new(echo.MiddlewareFunc) }

func SecureWithConfig(config SecureConfig) echo.MiddlewareFunc {
	_ = "STUB: not implemented"
	return *new(echo.MiddlewareFunc)
}

func (config SecureConfig) ToMiddleware() (echo.MiddlewareFunc, error) {
	_ = "STUB: not implemented"
	return *new(echo.MiddlewareFunc), nil
}
