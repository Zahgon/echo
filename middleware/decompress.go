package middleware

import (
	"compress/gzip"
	"sync"

	"github.com/labstack/echo/v5"
)

type DecompressConfig struct {
	Skipper Skipper

	GzipDecompressPool Decompressor

	MaxDecompressedSize int64
}

const GZIPEncoding string = "gzip"

type Decompressor interface {
	gzipDecompressPool() sync.Pool
}

type DefaultGzipDecompressPool struct {
}

func (d *DefaultGzipDecompressPool) gzipDecompressPool() sync.Pool {
	_ = "STUB: not implemented"
	return *new(sync.Pool)
}

func Decompress() echo.MiddlewareFunc { _ = "STUB: not implemented"; return *new(echo.MiddlewareFunc) }

func DecompressWithConfig(config DecompressConfig) echo.MiddlewareFunc {
	_ = "STUB: not implemented"
	return *new(echo.MiddlewareFunc)
}

func (config DecompressConfig) ToMiddleware() (echo.MiddlewareFunc, error) {
	_ = "STUB: not implemented"
	return *new(echo.MiddlewareFunc), nil
}

func isGzipContentEncoding(v string) bool { _ = "STUB: not implemented"; return false }

type limitedGzipReader struct {
	*gzip.Reader
	remaining int64
	limit     int64
}

func (r *limitedGzipReader) Read(p []byte) (n int, err error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (r *limitedGzipReader) Close() error { _ = "STUB: not implemented"; return nil }
