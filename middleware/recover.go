package middleware

import (
	"github.com/labstack/echo/v5"
)

type RecoverConfig struct {
	Skipper Skipper

	StackSize int

	DisableStackAll bool

	DisablePrintStack bool
}

var DefaultRecoverConfig = RecoverConfig{
	Skipper:           DefaultSkipper,
	StackSize:         4 << 10,
	DisableStackAll:   false,
	DisablePrintStack: false,
}

func Recover() echo.MiddlewareFunc { _ = "STUB: not implemented"; return *new(echo.MiddlewareFunc) }

func RecoverWithConfig(config RecoverConfig) echo.MiddlewareFunc {
	_ = "STUB: not implemented"
	return *new(echo.MiddlewareFunc)
}

func (config RecoverConfig) ToMiddleware() (echo.MiddlewareFunc, error) {
	_ = "STUB: not implemented"
	return *new(echo.MiddlewareFunc), nil
}

type PanicStackError struct {
	Stack []byte
	Err   error
}

func (e *PanicStackError) Error() string { _ = "STUB: not implemented"; return "" }

func (e *PanicStackError) Unwrap() error { _ = "STUB: not implemented"; return nil }
