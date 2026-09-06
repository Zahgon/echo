package middleware

import (
	"net/http"
	"regexp"
	"strings"

	"github.com/labstack/echo/v5"
)

type Skipper func(c *echo.Context) bool

type BeforeFunc func(c *echo.Context)

func captureTokens(pattern *regexp.Regexp, input string) *strings.Replacer {
	_ = "STUB: not implemented"
	return nil
}

func rewriteRulesRegex(rewrite map[string]string) map[*regexp.Regexp]string {
	_ = "STUB: not implemented"
	return nil
}

func rewriteURL(rewriteRegex map[*regexp.Regexp]string, req *http.Request) error {
	_ = "STUB: not implemented"
	return nil
}

func DefaultSkipper(c *echo.Context) bool { _ = "STUB: not implemented"; return false }

func toMiddlewareOrPanic(config echo.MiddlewareConfigurator) echo.MiddlewareFunc {
	_ = "STUB: not implemented"
	return *new(echo.MiddlewareFunc)
}
