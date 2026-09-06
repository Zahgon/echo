package middleware

import (
	"github.com/labstack/echo/v5"
)

type MethodOverrideConfig struct {
	Skipper Skipper

	Getter MethodOverrideGetter
}

type MethodOverrideGetter func(c *echo.Context) string

var DefaultMethodOverrideConfig = MethodOverrideConfig{
	Skipper: DefaultSkipper,
	Getter:  MethodFromHeader(echo.HeaderXHTTPMethodOverride),
}

func MethodOverride() echo.MiddlewareFunc {
	_ = "STUB: not implemented"
	return *new(echo.MiddlewareFunc)
}

func MethodOverrideWithConfig(config MethodOverrideConfig) echo.MiddlewareFunc {
	_ = "STUB: not implemented"
	return *new(echo.MiddlewareFunc)
}

func (config MethodOverrideConfig) ToMiddleware() (echo.MiddlewareFunc, error) {
	_ = "STUB: not implemented"
	return *new(echo.MiddlewareFunc), nil
}

func MethodFromHeader(header string) MethodOverrideGetter {
	_ = "STUB: not implemented"
	return *new(MethodOverrideGetter)
}

func MethodFromForm(param string) MethodOverrideGetter {
	_ = "STUB: not implemented"
	return *new(MethodOverrideGetter)
}

func MethodFromQuery(param string) MethodOverrideGetter {
	_ = "STUB: not implemented"
	return *new(MethodOverrideGetter)
}
