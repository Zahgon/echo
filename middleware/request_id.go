package middleware

import (
	"github.com/labstack/echo/v5"
)

type RequestIDConfig struct {
	Skipper Skipper

	Generator func() string

	RequestIDHandler func(c *echo.Context, requestID string)

	TargetHeader string
}

func RequestID() echo.MiddlewareFunc { _ = "STUB: not implemented"; return *new(echo.MiddlewareFunc) }

func RequestIDWithConfig(config RequestIDConfig) echo.MiddlewareFunc {
	_ = "STUB: not implemented"
	return *new(echo.MiddlewareFunc)
}

func (config RequestIDConfig) ToMiddleware() (echo.MiddlewareFunc, error) {
	_ = "STUB: not implemented"
	return *new(echo.MiddlewareFunc), nil
}
