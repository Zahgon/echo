package middleware

import (
	"strings"

	"github.com/labstack/echo/v5"
)

type RedirectConfig struct {
	Skipper

	Code int

	redirect redirectLogic
}

type redirectLogic func(scheme, host, uri string) (ok bool, url string)

const www = "www."

var RedirectHTTPSConfig = RedirectConfig{redirect: redirectHTTPS}

var RedirectHTTPSWWWConfig = RedirectConfig{redirect: redirectHTTPSWWW}

var RedirectNonHTTPSWWWConfig = RedirectConfig{redirect: redirectNonHTTPSWWW}

var RedirectWWWConfig = RedirectConfig{redirect: redirectWWW}

var RedirectNonWWWConfig = RedirectConfig{redirect: redirectNonWWW}

func HTTPSRedirect() echo.MiddlewareFunc {
	_ = "STUB: not implemented"
	return *new(echo.MiddlewareFunc)
}

func HTTPSRedirectWithConfig(config RedirectConfig) echo.MiddlewareFunc {
	_ = "STUB: not implemented"
	return *new(echo.MiddlewareFunc)
}

func HTTPSWWWRedirect() echo.MiddlewareFunc {
	_ = "STUB: not implemented"
	return *new(echo.MiddlewareFunc)
}

func HTTPSWWWRedirectWithConfig(config RedirectConfig) echo.MiddlewareFunc {
	_ = "STUB: not implemented"
	return *new(echo.MiddlewareFunc)
}

func HTTPSNonWWWRedirect() echo.MiddlewareFunc {
	_ = "STUB: not implemented"
	return *new(echo.MiddlewareFunc)
}

func HTTPSNonWWWRedirectWithConfig(config RedirectConfig) echo.MiddlewareFunc {
	_ = "STUB: not implemented"
	return *new(echo.MiddlewareFunc)
}

func WWWRedirect() echo.MiddlewareFunc { _ = "STUB: not implemented"; return *new(echo.MiddlewareFunc) }

func WWWRedirectWithConfig(config RedirectConfig) echo.MiddlewareFunc {
	_ = "STUB: not implemented"
	return *new(echo.MiddlewareFunc)
}

func NonWWWRedirect() echo.MiddlewareFunc {
	_ = "STUB: not implemented"
	return *new(echo.MiddlewareFunc)
}

func NonWWWRedirectWithConfig(config RedirectConfig) echo.MiddlewareFunc {
	_ = "STUB: not implemented"
	return *new(echo.MiddlewareFunc)
}

func (config RedirectConfig) ToMiddleware() (echo.MiddlewareFunc, error) {
	_ = "STUB: not implemented"
	return *new(echo.MiddlewareFunc), nil
}

var redirectHTTPS = func(scheme, host, uri string) (bool, string) {
	if scheme != "https" {
		return true, "https://" + host + uri
	}
	return false, ""
}

var redirectHTTPSWWW = func(scheme, host, uri string) (bool, string) {

	if scheme != "https" || !strings.HasPrefix(host, www) {
		host = strings.TrimPrefix(host, www)
		return true, "https://www." + host + uri
	}
	return false, ""
}

var redirectNonHTTPSWWW = func(scheme, host, uri string) (ok bool, url string) {

	if scheme != "https" || strings.HasPrefix(host, www) {
		host = strings.TrimPrefix(host, www)
		return true, "https://" + host + uri
	}
	return false, ""
}

var redirectWWW = func(scheme, host, uri string) (bool, string) {
	if !strings.HasPrefix(host, www) {
		return true, scheme + "://www." + host + uri
	}
	return false, ""
}

var redirectNonWWW = func(scheme, host, uri string) (bool, string) {
	if strings.HasPrefix(host, www) {
		return true, scheme + "://" + host[4:] + uri
	}
	return false, ""
}
