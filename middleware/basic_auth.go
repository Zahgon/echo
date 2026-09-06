package middleware

import (
	"github.com/labstack/echo/v5"
)

type BasicAuthConfig struct {
	Skipper Skipper

	Validator BasicAuthValidator

	Realm string

	AllowedCheckLimit uint
}

type BasicAuthValidator func(c *echo.Context, user string, password string) (bool, error)

const (
	basic        = "basic"
	defaultRealm = "Restricted"
)

func BasicAuth(fn BasicAuthValidator) echo.MiddlewareFunc {
	_ = "STUB: not implemented"
	return *new(echo.MiddlewareFunc)
}

func BasicAuthWithConfig(config BasicAuthConfig) echo.MiddlewareFunc {
	_ = "STUB: not implemented"
	return *new(echo.MiddlewareFunc)
}

func (config BasicAuthConfig) ToMiddleware() (echo.MiddlewareFunc, error) {
	_ = "STUB: not implemented"
	return *new(echo.MiddlewareFunc), nil
}
