package middleware

import (
	"net/http"

	"github.com/labstack/echo/v5"
)

type KeyAuthConfig struct {
	Skipper Skipper

	KeyLookup string

	AllowedCheckLimit uint

	Validator KeyAuthValidator

	ErrorHandler KeyAuthErrorHandler

	ContinueOnIgnoredError bool
}

type KeyAuthValidator func(c *echo.Context, key string, source ExtractorSource) (bool, error)

type KeyAuthErrorHandler func(c *echo.Context, err error) error

var ErrKeyMissing = echo.NewHTTPError(http.StatusUnauthorized, "missing key")

var ErrInvalidKey = echo.NewHTTPError(http.StatusUnauthorized, "invalid key")

var DefaultKeyAuthConfig = KeyAuthConfig{
	Skipper:   DefaultSkipper,
	KeyLookup: "header:" + echo.HeaderAuthorization + ":Bearer ",
}

func KeyAuth(fn KeyAuthValidator) echo.MiddlewareFunc {
	_ = "STUB: not implemented"
	return *new(echo.MiddlewareFunc)
}

func KeyAuthWithConfig(config KeyAuthConfig) echo.MiddlewareFunc {
	_ = "STUB: not implemented"
	return *new(echo.MiddlewareFunc)
}

func (config KeyAuthConfig) ToMiddleware() (echo.MiddlewareFunc, error) {
	_ = "STUB: not implemented"
	return *new(echo.MiddlewareFunc), nil
}
