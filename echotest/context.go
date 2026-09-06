package echotest

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/labstack/echo/v5"
)

type ContextConfig struct {
	Request *http.Request

	Response *httptest.ResponseRecorder

	QueryValues url.Values

	Headers http.Header

	PathValues echo.PathValues

	RouteInfo *echo.RouteInfo

	FormValues url.Values

	MultipartForm *MultipartForm

	JSONBody []byte
}

type MultipartForm struct {
	Fields map[string]string
	Files  []MultipartFormFile
}

type MultipartFormFile struct {
	Fieldname string
	Filename  string
	Content   []byte
}

func (conf ContextConfig) ToContext(t *testing.T) *echo.Context {
	_ = "STUB: not implemented"
	return nil
}

func (conf ContextConfig) ToContextRecorder(t *testing.T) (*echo.Context, *httptest.ResponseRecorder) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (conf ContextConfig) ServeWithHandler(t *testing.T, handler echo.HandlerFunc, opts ...any) *httptest.ResponseRecorder {
	_ = "STUB: not implemented"
	return nil
}
