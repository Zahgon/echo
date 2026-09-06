package middleware

import (
	"net/http"

	"github.com/labstack/echo/v5"
)

type CORSConfig struct {
	Skipper Skipper

	AllowOrigins []string

	UnsafeAllowOriginFunc func(c *echo.Context, origin string) (allowedOrigin string, allowed bool, err error)

	AllowMethods []string

	AllowHeaders []string

	AllowCredentials bool

	ExposeHeaders []string

	MaxAge int
}

func CORS(allowOrigins ...string) echo.MiddlewareFunc {
	_ = "STUB: not implemented"
	return *new(echo.MiddlewareFunc)
}

func CORSWithConfig(config CORSConfig) echo.MiddlewareFunc {
	_ = "STUB: not implemented"
	return *new(echo.MiddlewareFunc)
}

func (config CORSConfig) ToMiddleware() (echo.MiddlewareFunc, error) {
	_ = "STUB: not implemented"
	return *new(echo.MiddlewareFunc), nil
}

func isCORSPreflight(r *http.Request) bool { _ = "STUB: not implemented"; return false }

func (config CORSConfig) starAllowOriginFunc(c *echo.Context, origin string) (string, bool, error) {
	_ = "STUB: not implemented"
	return "", false, nil
}

func (config CORSConfig) defaultAllowOriginFunc(c *echo.Context, origin string) (string, bool, error) {
	_ = "STUB: not implemented"
	return "", false, nil
}
