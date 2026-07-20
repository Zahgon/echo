package echo

import (
	"bufio"
	"log/slog"
	"net"
	"net/http"
)

type Response struct {
	http.ResponseWriter
	logger *slog.Logger

	beforeFuncs []func()

	afterFuncs []func()
	Status     int
	Size       int64
	Committed  bool
}

func NewResponse(w http.ResponseWriter, logger *slog.Logger) (r *Response) {
	_ = "STUB: not implemented"
	return nil
}

func (r *Response) Before(fn func()) { _ = "STUB: not implemented"; return }

func (r *Response) After(fn func()) { _ = "STUB: not implemented"; return }

func (r *Response) WriteHeader(code int) { _ = "STUB: not implemented"; return }

func (r *Response) Write(b []byte) (n int, err error) { _ = "STUB: not implemented"; return 0, nil }

func (r *Response) Flush() { _ = "STUB: not implemented"; return }

func (r *Response) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	_ = "STUB: not implemented"
	return *new(net.Conn), nil, nil
}

func (r *Response) Unwrap() http.ResponseWriter {
	_ = "STUB: not implemented"
	return *new(http.ResponseWriter)
}

func (r *Response) reset(w http.ResponseWriter) { _ = "STUB: not implemented"; return }

func UnwrapResponse(rw http.ResponseWriter) (*Response, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

type delayedStatusWriter struct {
	http.ResponseWriter
	committed bool
	status    int
}

func (w *delayedStatusWriter) WriteHeader(statusCode int) { _ = "STUB: not implemented"; return }

func (w *delayedStatusWriter) Write(data []byte) (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (w *delayedStatusWriter) Flush() { _ = "STUB: not implemented"; return }

func (w *delayedStatusWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	_ = "STUB: not implemented"
	return *new(net.Conn), nil, nil
}

func (w *delayedStatusWriter) Unwrap() http.ResponseWriter {
	_ = "STUB: not implemented"
	return *new(http.ResponseWriter)
}

type headResponseWriter struct {
	rw          http.ResponseWriter
	status      int
	wroteStatus bool
	bodyBytes   int64
}

func (w *headResponseWriter) Header() http.Header {
	_ = "STUB: not implemented"
	return *new(http.Header)
}

func (w *headResponseWriter) WriteHeader(code int) { _ = "STUB: not implemented"; return }

func (w *headResponseWriter) Write(b []byte) (int, error) { _ = "STUB: not implemented"; return 0, nil }

func (w *headResponseWriter) Flush() { _ = "STUB: not implemented"; return }

func (w *headResponseWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	_ = "STUB: not implemented"
	return *new(net.Conn), nil, nil
}

func (w *headResponseWriter) Unwrap() http.ResponseWriter {
	_ = "STUB: not implemented"
	return *new(http.ResponseWriter)
}

func (w *headResponseWriter) commit() { _ = "STUB: not implemented"; return }

func statusMustNotHaveBody(code int) bool { _ = "STUB: not implemented"; return false }

func wrapHeadHandler(handler HandlerFunc) HandlerFunc {
	_ = "STUB: not implemented"
	return *new(HandlerFunc)
}
