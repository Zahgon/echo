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

type BodyDumpConfig struct {
	Skipper Skipper

	Handler BodyDumpHandler

	MaxRequestBytes int64

	MaxResponseBytes int64
}

type BodyDumpHandler func(c *echo.Context, reqBody []byte, resBody []byte, err error)

type bodyDumpResponseWriter struct {
	io.Writer
	http.ResponseWriter
}

func BodyDump(handler BodyDumpHandler) echo.MiddlewareFunc {
	_ = "STUB: not implemented"
	return *new(echo.MiddlewareFunc)
}

func BodyDumpWithConfig(config BodyDumpConfig) echo.MiddlewareFunc {
	_ = "STUB: not implemented"
	return *new(echo.MiddlewareFunc)
}

func (config BodyDumpConfig) ToMiddleware() (echo.MiddlewareFunc, error) {
	_ = "STUB: not implemented"
	return *new(echo.MiddlewareFunc), nil
}

func (w *bodyDumpResponseWriter) WriteHeader(code int) { _ = "STUB: not implemented"; return }

func (w *bodyDumpResponseWriter) Write(b []byte) (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (w *bodyDumpResponseWriter) Flush() { _ = "STUB: not implemented"; return }

func (w *bodyDumpResponseWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	_ = "STUB: not implemented"
	return *new(net.Conn), nil, nil
}

func (w *bodyDumpResponseWriter) Unwrap() http.ResponseWriter {
	_ = "STUB: not implemented"
	return *new(http.ResponseWriter)
}

var bodyDumpBufferPool = sync.Pool{
	New: func() any {
		return new(bytes.Buffer)
	},
}

type limitedWriter struct {
	response http.ResponseWriter
	dumpBuf  *bytes.Buffer
	dumped   int64
	limit    int64
}

func (w *limitedWriter) Write(b []byte) (n int, err error) {
	_ = "STUB: not implemented"
	return 0, nil
}
