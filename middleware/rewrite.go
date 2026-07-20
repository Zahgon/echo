package middleware

import (
	"regexp"

	"github.com/labstack/echo/v5"
)

type RewriteConfig struct {
	Skipper Skipper

	Rules map[string]string

	RegexRules map[*regexp.Regexp]string
}

func Rewrite(rules map[string]string) echo.MiddlewareFunc {
	_ = "STUB: not implemented"
	return *new(echo.MiddlewareFunc)
}

func RewriteWithConfig(config RewriteConfig) echo.MiddlewareFunc {
	_ = "STUB: not implemented"
	return *new(echo.MiddlewareFunc)
}

func (config RewriteConfig) ToMiddleware() (echo.MiddlewareFunc, error) {
	_ = "STUB: not implemented"
	return *new(echo.MiddlewareFunc), nil
}
