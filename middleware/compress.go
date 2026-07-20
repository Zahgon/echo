package middleware

import (
	"bufio"
	"bytes"
	"io"
	"net"
	"net/http"
	"sync"

	"github.com/labstack/echo/v5"
)

const (
	gzipScheme = "gzip"
)

type GzipConfig struct {
	Skipper Skipper

	Level int

	MinLength int
}

type gzipResponseWriter struct {
	io.Writer
	http.ResponseWriter
	wroteHeader       bool
	wroteBody         bool
	minLength         int
	minLengthExceeded bool
	buffer            *bytes.Buffer
	code              int
}

func Gzip() echo.MiddlewareFunc { _ = "STUB: not implemented"; return *new(echo.MiddlewareFunc) }

func GzipWithConfig(config GzipConfig) echo.MiddlewareFunc {
	_ = "STUB: not implemented"
	return *new(echo.MiddlewareFunc)
}

func (config GzipConfig) ToMiddleware() (echo.MiddlewareFunc, error) {
	_ = "STUB: not implemented"
	return *new(echo.MiddlewareFunc), nil
}

func (w *gzipResponseWriter) WriteHeader(code int) { _ = "STUB: not implemented"; return }

func (w *gzipResponseWriter) Write(b []byte) (int, error) { _ = "STUB: not implemented"; return 0, nil }

func (w *gzipResponseWriter) Flush() { _ = "STUB: not implemented"; return }

func (w *gzipResponseWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	_ = "STUB: not implemented"
	return *new(net.Conn), nil, nil
}

func (w *gzipResponseWriter) Unwrap() http.ResponseWriter {
	_ = "STUB: not implemented"
	return *new(http.ResponseWriter)
}

func (w *gzipResponseWriter) Push(target string, opts *http.PushOptions) error {
	_ = "STUB: not implemented"
	return nil
}

func gzipCompressPool(config GzipConfig) sync.Pool {
	_ = "STUB: not implemented"
	return *new(sync.Pool)
}

func bufferPool() sync.Pool { _ = "STUB: not implemented"; return *new(sync.Pool) }
