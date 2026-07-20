package echo

import (
	"io/fs"
	"log/slog"
	"net/http"
	"sync"
	"sync/atomic"
)

type Echo struct {
	serveHTTPFunc func(http.ResponseWriter, *http.Request)

	Binder Binder

	Filesystem fs.FS

	Renderer         Renderer
	Validator        Validator
	JSONSerializer   JSONSerializer
	IPExtractor      IPExtractor
	OnAddRoute       func(route Route) error
	HTTPErrorHandler HTTPErrorHandler
	Logger           *slog.Logger

	contextPool sync.Pool

	router Router

	premiddleware []MiddlewareFunc

	middleware []MiddlewareFunc

	chain HandlerFunc

	preChain HandlerFunc

	contextPathParamAllocSize atomic.Int32

	formParseMaxMemory int64

	noGroupAutoRegisterRoutes bool

	enablePathUnescapingStaticFiles bool
}

type JSONSerializer interface {
	Serialize(c *Context, target any, indent string) error
	Deserialize(c *Context, target any) error
}

type HTTPErrorHandler func(c *Context, err error)

type HandlerFunc func(c *Context) error

type MiddlewareFunc func(next HandlerFunc) HandlerFunc

type MiddlewareConfigurator interface {
	ToMiddleware() (MiddlewareFunc, error)
}

type Validator interface {
	Validate(i any) error
}

const (
	MIMEApplicationJSON = "application/json"

	MIMEApplicationJSONCharsetUTF8       = MIMEApplicationJSON + "; " + charsetUTF8
	MIMEApplicationJavaScript            = "application/javascript"
	MIMEApplicationJavaScriptCharsetUTF8 = MIMEApplicationJavaScript + "; " + charsetUTF8
	MIMEApplicationXML                   = "application/xml"
	MIMEApplicationXMLCharsetUTF8        = MIMEApplicationXML + "; " + charsetUTF8
	MIMETextXML                          = "text/xml"
	MIMETextXMLCharsetUTF8               = MIMETextXML + "; " + charsetUTF8
	MIMEApplicationForm                  = "application/x-www-form-urlencoded"
	MIMEApplicationProtobuf              = "application/protobuf"
	MIMEApplicationMsgpack               = "application/msgpack"
	MIMETextHTML                         = "text/html"
	MIMETextHTMLCharsetUTF8              = MIMETextHTML + "; " + charsetUTF8
	MIMETextPlain                        = "text/plain"
	MIMETextPlainCharsetUTF8             = MIMETextPlain + "; " + charsetUTF8
	MIMEMultipartForm                    = "multipart/form-data"
	MIMEOctetStream                      = "application/octet-stream"
)

const (
	charsetUTF8 = "charset=UTF-8"

	PROPFIND = "PROPFIND"

	REPORT = "REPORT"

	QUERY = "QUERY"

	RouteNotFound = "echo_route_not_found"

	RouteAny = "echo_route_any"
)

const (
	HeaderAccept         = "Accept"
	HeaderAcceptEncoding = "Accept-Encoding"

	HeaderAllow               = "Allow"
	HeaderAuthorization       = "Authorization"
	HeaderContentDisposition  = "Content-Disposition"
	HeaderContentEncoding     = "Content-Encoding"
	HeaderContentLength       = "Content-Length"
	HeaderContentType         = "Content-Type"
	HeaderCookie              = "Cookie"
	HeaderSetCookie           = "Set-Cookie"
	HeaderIfModifiedSince     = "If-Modified-Since"
	HeaderLastModified        = "Last-Modified"
	HeaderLocation            = "Location"
	HeaderRetryAfter          = "Retry-After"
	HeaderUpgrade             = "Upgrade"
	HeaderVary                = "Vary"
	HeaderWWWAuthenticate     = "WWW-Authenticate"
	HeaderXForwardedFor       = "X-Forwarded-For"
	HeaderXForwardedProto     = "X-Forwarded-Proto"
	HeaderXForwardedProtocol  = "X-Forwarded-Protocol"
	HeaderXForwardedSsl       = "X-Forwarded-Ssl"
	HeaderXUrlScheme          = "X-Url-Scheme"
	HeaderXHTTPMethodOverride = "X-HTTP-Method-Override"
	HeaderXRealIP             = "X-Real-Ip"
	HeaderXRequestID          = "X-Request-Id"
	HeaderXCorrelationID      = "X-Correlation-Id"
	HeaderXRequestedWith      = "X-Requested-With"
	HeaderServer              = "Server"

	HeaderOrigin       = "Origin"
	HeaderCacheControl = "Cache-Control"
	HeaderConnection   = "Connection"

	HeaderAccessControlRequestMethod    = "Access-Control-Request-Method"
	HeaderAccessControlRequestHeaders   = "Access-Control-Request-Headers"
	HeaderAccessControlAllowOrigin      = "Access-Control-Allow-Origin"
	HeaderAccessControlAllowMethods     = "Access-Control-Allow-Methods"
	HeaderAccessControlAllowHeaders     = "Access-Control-Allow-Headers"
	HeaderAccessControlAllowCredentials = "Access-Control-Allow-Credentials"
	HeaderAccessControlExposeHeaders    = "Access-Control-Expose-Headers"
	HeaderAccessControlMaxAge           = "Access-Control-Max-Age"

	HeaderStrictTransportSecurity         = "Strict-Transport-Security"
	HeaderXContentTypeOptions             = "X-Content-Type-Options"
	HeaderXXSSProtection                  = "X-XSS-Protection"
	HeaderXFrameOptions                   = "X-Frame-Options"
	HeaderContentSecurityPolicy           = "Content-Security-Policy"
	HeaderContentSecurityPolicyReportOnly = "Content-Security-Policy-Report-Only"
	HeaderXCSRFToken                      = "X-CSRF-Token"
	HeaderReferrerPolicy                  = "Referrer-Policy"

	HeaderSecFetchSite = "Sec-Fetch-Site"
)

type Config struct {
	Logger *slog.Logger

	HTTPErrorHandler HTTPErrorHandler

	Router Router

	OnAddRoute func(route Route) error

	Filesystem fs.FS

	Binder Binder

	Validator Validator

	Renderer Renderer

	JSONSerializer JSONSerializer

	IPExtractor IPExtractor

	FormParseMaxMemory int64

	EnablePathUnescapingStaticFiles bool

	NoGroupAutoRegister404Routes bool
}

func NewWithConfig(config Config) *Echo { _ = "STUB: not implemented"; return nil }

func New() *Echo { _ = "STUB: not implemented"; return nil }

func (e *Echo) buildRouterChains() { _ = "STUB: not implemented"; return }

func (e *Echo) NewContext(r *http.Request, w http.ResponseWriter) *Context {
	_ = "STUB: not implemented"
	return nil
}

func (e *Echo) Router() Router { _ = "STUB: not implemented"; return *new(Router) }

func DefaultHTTPErrorHandler(exposeError bool) HTTPErrorHandler {
	_ = "STUB: not implemented"
	return *new(HTTPErrorHandler)
}

func (e *Echo) Pre(middleware ...MiddlewareFunc) { _ = "STUB: not implemented"; return }

func (e *Echo) Use(middleware ...MiddlewareFunc) { _ = "STUB: not implemented"; return }

func (e *Echo) CONNECT(path string, h HandlerFunc, m ...MiddlewareFunc) RouteInfo {
	_ = "STUB: not implemented"
	return *new(RouteInfo)
}

func (e *Echo) DELETE(path string, h HandlerFunc, m ...MiddlewareFunc) RouteInfo {
	_ = "STUB: not implemented"
	return *new(RouteInfo)
}

func (e *Echo) GET(path string, h HandlerFunc, m ...MiddlewareFunc) RouteInfo {
	_ = "STUB: not implemented"
	return *new(RouteInfo)
}

func (e *Echo) HEAD(path string, h HandlerFunc, m ...MiddlewareFunc) RouteInfo {
	_ = "STUB: not implemented"
	return *new(RouteInfo)
}

func (e *Echo) OPTIONS(path string, h HandlerFunc, m ...MiddlewareFunc) RouteInfo {
	_ = "STUB: not implemented"
	return *new(RouteInfo)
}

func (e *Echo) PATCH(path string, h HandlerFunc, m ...MiddlewareFunc) RouteInfo {
	_ = "STUB: not implemented"
	return *new(RouteInfo)
}

func (e *Echo) POST(path string, h HandlerFunc, m ...MiddlewareFunc) RouteInfo {
	_ = "STUB: not implemented"
	return *new(RouteInfo)
}

func (e *Echo) PUT(path string, h HandlerFunc, m ...MiddlewareFunc) RouteInfo {
	_ = "STUB: not implemented"
	return *new(RouteInfo)
}

func (e *Echo) QUERY(path string, h HandlerFunc, m ...MiddlewareFunc) RouteInfo {
	_ = "STUB: not implemented"
	return *new(RouteInfo)
}

func (e *Echo) TRACE(path string, h HandlerFunc, m ...MiddlewareFunc) RouteInfo {
	_ = "STUB: not implemented"
	return *new(RouteInfo)
}

func (e *Echo) RouteNotFound(path string, h HandlerFunc, m ...MiddlewareFunc) RouteInfo {
	_ = "STUB: not implemented"
	return *new(RouteInfo)
}

func (e *Echo) Any(path string, handler HandlerFunc, middleware ...MiddlewareFunc) RouteInfo {
	_ = "STUB: not implemented"
	return *new(RouteInfo)
}

func (e *Echo) Match(methods []string, path string, handler HandlerFunc, middleware ...MiddlewareFunc) Routes {
	_ = "STUB: not implemented"
	return *new(Routes)
}

func (e *Echo) Static(pathPrefix, fsRoot string, middleware ...MiddlewareFunc) RouteInfo {
	_ = "STUB: not implemented"
	return *new(RouteInfo)
}

func (e *Echo) StaticFS(pathPrefix string, filesystem fs.FS, middleware ...MiddlewareFunc) RouteInfo {
	_ = "STUB: not implemented"
	return *new(RouteInfo)
}

func StaticDirectoryHandler(fileSystem fs.FS, disablePathUnescaping bool) HandlerFunc {
	_ = "STUB: not implemented"
	return *new(HandlerFunc)
}

func (e *Echo) FileFS(path, file string, filesystem fs.FS, m ...MiddlewareFunc) RouteInfo {
	_ = "STUB: not implemented"
	return *new(RouteInfo)
}

func StaticFileHandler(file string, filesystem fs.FS) HandlerFunc {
	_ = "STUB: not implemented"
	return *new(HandlerFunc)
}

func (e *Echo) File(path, file string, middleware ...MiddlewareFunc) RouteInfo {
	_ = "STUB: not implemented"
	return *new(RouteInfo)
}

func (e *Echo) AddRoute(route Route) (RouteInfo, error) {
	_ = "STUB: not implemented"
	return *new(RouteInfo), nil
}

func (e *Echo) add(route Route) (RouteInfo, error) {
	_ = "STUB: not implemented"
	return *new(RouteInfo), nil
}

func (e *Echo) Add(method, path string, handler HandlerFunc, middleware ...MiddlewareFunc) RouteInfo {
	_ = "STUB: not implemented"
	return *new(RouteInfo)
}

func (e *Echo) Group(prefix string, m ...MiddlewareFunc) (g *Group) {
	_ = "STUB: not implemented"
	return nil
}

func (e *Echo) PreMiddlewares() []MiddlewareFunc { _ = "STUB: not implemented"; return nil }

func (e *Echo) Middlewares() []MiddlewareFunc { _ = "STUB: not implemented"; return nil }

func (e *Echo) AcquireContext() *Context { _ = "STUB: not implemented"; return nil }

func (e *Echo) ReleaseContext(c *Context) { _ = "STUB: not implemented"; return }

func (e *Echo) ServeHTTP(w http.ResponseWriter, r *http.Request) { _ = "STUB: not implemented"; return }

func (e *Echo) serveHTTP(w http.ResponseWriter, r *http.Request) { _ = "STUB: not implemented"; return }

func (e *Echo) Start(address string) error { _ = "STUB: not implemented"; return nil }

func WrapHandler(h http.Handler) HandlerFunc { _ = "STUB: not implemented"; return *new(HandlerFunc) }

func WrapMiddleware(m func(http.Handler) http.Handler) MiddlewareFunc {
	_ = "STUB: not implemented"
	return *new(MiddlewareFunc)
}

func applyMiddleware(h HandlerFunc, middleware ...MiddlewareFunc) HandlerFunc {
	_ = "STUB: not implemented"
	return *new(HandlerFunc)
}

type defaultFS struct {
	fs     fs.FS
	prefix string
}

func NewDefaultFS(dir string) fs.FS { _ = "STUB: not implemented"; return *new(fs.FS) }

func (fs defaultFS) Open(name string) (fs.File, error) {
	_ = "STUB: not implemented"
	return *new(fs.File), nil
}

func subFS(currentFs fs.FS, root string) (fs.FS, error) {
	_ = "STUB: not implemented"
	return *new(fs.FS), nil
}

func MustSubFS(currentFs fs.FS, fsRoot string) fs.FS { _ = "STUB: not implemented"; return *new(fs.FS) }

func sanitizeURI(uri string) string { _ = "STUB: not implemented"; return "" }
