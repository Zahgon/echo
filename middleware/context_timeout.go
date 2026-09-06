package middleware

import (
	"time"

	"github.com/labstack/echo/v5"
)

type ContextTimeoutConfig struct {
	Skipper Skipper

	ErrorHandler func(c *echo.Context, err error) error

	Timeout time.Duration
}

func ContextTimeout(timeout time.Duration) echo.MiddlewareFunc {
	_ = "STUB: not implemented"
	return *new(echo.MiddlewareFunc)
}

func ContextTimeoutWithConfig(config ContextTimeoutConfig) echo.MiddlewareFunc {
	_ = "STUB: not implemented"
	return *new(echo.MiddlewareFunc)
}

func (config ContextTimeoutConfig) ToMiddleware() (echo.MiddlewareFunc, error) {
	_ = "STUB: not implemented"
	return *new(echo.MiddlewareFunc), nil
}
