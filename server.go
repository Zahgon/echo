package echo

import (
	stdContext "context"
	"crypto/tls"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"time"
)

const (
	banner = "Echo (v%s). High performance, minimalist Go web framework https://echo.labstack.com"
)

type StartConfig struct {
	Address string

	HideBanner bool

	HidePort bool

	CertFilesystem fs.FS

	TLSConfig *tls.Config

	Listener net.Listener

	ListenerNetwork string

	ListenerAddrFunc func(addr net.Addr)

	GracefulTimeout time.Duration

	OnShutdownError func(err error)

	BeforeServeFunc func(s *http.Server) error
}

func (sc StartConfig) Start(ctx stdContext.Context, h http.Handler) error {
	_ = "STUB: not implemented"
	return nil
}

func (sc StartConfig) StartTLS(ctx stdContext.Context, h http.Handler, certFile, keyFile any) error {
	_ = "STUB: not implemented"
	return nil
}

func (sc StartConfig) start(ctx stdContext.Context, h http.Handler) error {
	_ = "STUB: not implemented"
	return nil
}

func filepathOrContent(fileOrContent any, certFilesystem fs.FS) (content []byte, err error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func gracefulShutdown(shutdownCtx stdContext.Context, sc *StartConfig, server *http.Server, logger *slog.Logger) {
	_ = "STUB: not implemented"
	return
}
