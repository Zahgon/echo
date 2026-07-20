package middleware

import (
	"time"

	"github.com/labstack/echo/v5"
)

type RequestLoggerConfig struct {
	Skipper Skipper

	BeforeNextFunc func(c *echo.Context)

	LogValuesFunc func(c *echo.Context, v RequestLoggerValues) error

	HandleError bool

	LogLatency bool

	LogProtocol bool

	LogRemoteIP bool

	LogHost bool

	LogMethod bool

	LogURI bool

	LogURIPath bool

	LogRoutePath bool

	LogRequestID bool

	LogReferer bool

	LogUserAgent bool

	LogStatus bool

	LogContentLength bool

	LogResponseSize bool

	LogHeaders []string

	LogQueryParams []string

	LogFormValues []string

	timeNow func() time.Time
}

type RequestLoggerValues struct {
	StartTime time.Time

	Latency time.Duration

	Protocol string

	RemoteIP string

	Host string

	Method string

	URI string

	URIPath string

	RoutePath string

	RequestID string

	Referer string

	UserAgent string

	Status int

	Error error

	ContentLength string

	ResponseSize int64

	Headers map[string][]string

	QueryParams map[string][]string

	FormValues map[string][]string
}

func RequestLoggerWithConfig(config RequestLoggerConfig) echo.MiddlewareFunc {
	_ = "STUB: not implemented"
	return *new(echo.MiddlewareFunc)
}

func (config RequestLoggerConfig) ToMiddleware() (echo.MiddlewareFunc, error) {
	_ = "STUB: not implemented"
	return *new(echo.MiddlewareFunc), nil
}

func RequestLogger() echo.MiddlewareFunc {
	_ = "STUB: not implemented"
	return *new(echo.MiddlewareFunc)
}
