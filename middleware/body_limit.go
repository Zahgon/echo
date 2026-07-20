package middleware

import (
	"io"

	"github.com/labstack/echo/v5"
)

type BodyLimitConfig struct {
	Skipper Skipper

	LimitBytes int64
}

type limitedReader struct {
	BodyLimitConfig
	reader io.ReadCloser
	read   int64
}

func BodyLimit(limitBytes int64) echo.MiddlewareFunc {
	_ = "STUB: not implemented"
	return *new(echo.MiddlewareFunc)
}

func BodyLimitWithConfig(config BodyLimitConfig) echo.MiddlewareFunc {
	_ = "STUB: not implemented"
	return *new(echo.MiddlewareFunc)
}

func (config BodyLimitConfig) ToMiddleware() (echo.MiddlewareFunc, error) {
	_ = "STUB: not implemented"
	return *new(echo.MiddlewareFunc), nil
}

func (r *limitedReader) Read(b []byte) (n int, err error) { _ = "STUB: not implemented"; return 0, nil }

func (r *limitedReader) Close() error { _ = "STUB: not implemented"; return nil }

func (r *limitedReader) Reset(reader io.ReadCloser) { _ = "STUB: not implemented"; return }
