package echo

import (
	"errors"
	"net/http"
)

var (
	ErrBadRequest                  = &httpError{http.StatusBadRequest}
	ErrUnauthorized                = &httpError{http.StatusUnauthorized}
	ErrForbidden                   = &httpError{http.StatusForbidden}
	ErrNotFound                    = &httpError{http.StatusNotFound}
	ErrMethodNotAllowed            = &httpError{http.StatusMethodNotAllowed}
	ErrRequestTimeout              = &httpError{http.StatusRequestTimeout}
	ErrStatusRequestEntityTooLarge = &httpError{http.StatusRequestEntityTooLarge}
	ErrUnsupportedMediaType        = &httpError{http.StatusUnsupportedMediaType}
	ErrTooManyRequests             = &httpError{http.StatusTooManyRequests}
	ErrInternalServerError         = &httpError{http.StatusInternalServerError}
	ErrBadGateway                  = &httpError{http.StatusBadGateway}
	ErrServiceUnavailable          = &httpError{http.StatusServiceUnavailable}
)

var (
	ErrValidatorNotRegistered = errors.New("validator not registered")
	ErrRendererNotRegistered  = errors.New("renderer not registered")
	ErrInvalidRedirectCode    = errors.New("invalid redirect status code")
	ErrCookieNotFound         = errors.New("cookie not found")
	ErrInvalidCertOrKeyType   = errors.New("invalid cert or key type, must be string or []byte")
	ErrInvalidListenerNetwork = errors.New("invalid listener network")
)

type HTTPStatusCoder interface {
	StatusCode() int
}

func StatusCode(err error) int { _ = "STUB: not implemented"; return 0 }

func ResolveResponseStatus(rw http.ResponseWriter, err error) (resp *Response, status int) {
	_ = "STUB: not implemented"
	return nil, 0
}

func NewHTTPError(code int, message string) *HTTPError { _ = "STUB: not implemented"; return nil }

type HTTPError struct {
	Code    int    `json:"-"`
	Message string `json:"message"`
	err     error
}

func (he *HTTPError) StatusCode() int { _ = "STUB: not implemented"; return 0 }

func (he *HTTPError) Error() string { _ = "STUB: not implemented"; return "" }

func (he HTTPError) Wrap(err error) error { _ = "STUB: not implemented"; return nil }

func (he *HTTPError) Unwrap() error { _ = "STUB: not implemented"; return nil }

type httpError struct {
	code int
}

func (he httpError) StatusCode() int { _ = "STUB: not implemented"; return 0 }

func (he httpError) Error() string { _ = "STUB: not implemented"; return "" }

func (he httpError) Wrap(err error) error { _ = "STUB: not implemented"; return nil }
