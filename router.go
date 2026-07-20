package echo

import (
	"net/http"
)

type Router interface {
	Add(routable Route) (RouteInfo, error)

	Remove(method string, path string) error

	Routes() Routes

	Route(c *Context) HandlerFunc
}

const (
	NotFoundRouteName = "echo_route_not_found_name"

	MethodNotAllowedRouteName = "echo_route_method_not_allowed_name"
)

type Routes []RouteInfo

type DefaultRouter struct {
	tree                    *node
	notFoundHandler         HandlerFunc
	methodNotAllowedHandler HandlerFunc
	optionsMethodHandler    HandlerFunc
	routes                  Routes

	maxPathParamsLength int

	allowOverwritingRoute    bool
	unescapePathParamValues  bool
	useEscapedPathForRouting bool
	autoHandleHEAD           bool
}

type RouterConfig struct {
	NotFoundHandler HandlerFunc

	MethodNotAllowedHandler HandlerFunc

	OptionsMethodHandler HandlerFunc

	AllowOverwritingRoute bool

	UnescapePathParamValues bool

	UseEscapedPathForMatching bool

	AutoHandleHEAD bool
}

func NewRouter(config RouterConfig) *DefaultRouter { _ = "STUB: not implemented"; return nil }

type children []*node

type node struct {
	parent         *node
	methods        *routeMethods
	paramChild     *node
	anyChild       *node
	prefix         string
	originalPath   string
	staticChildren children

	scLabels    []byte
	paramsCount int
	kind        kind
	label       byte
	isLeaf      bool
	isHandler   bool
}

type kind uint8

const (
	staticKind kind = iota
	paramKind
	anyKind

	paramLabel = byte(':')
	anyLabel   = byte('*')
)

type routeMethod struct {
	*RouteInfo
	handler            HandlerFunc
	wrappedHeadHandler HandlerFunc
	orgRouteInfo       RouteInfo
}

type routeMethods struct {
	connect  *routeMethod
	delete   *routeMethod
	get      *routeMethod
	head     *routeMethod
	options  *routeMethod
	patch    *routeMethod
	post     *routeMethod
	propfind *routeMethod
	put      *routeMethod
	trace    *routeMethod
	report   *routeMethod
	query    *routeMethod
	any      *routeMethod
	anyOther map[string]*routeMethod

	notFoundHandler *routeMethod

	allowHeader string
}

func (m *routeMethods) set(method string, r *routeMethod) { _ = "STUB: not implemented"; return }

func (m *routeMethods) find(method string, fallbackToAny bool, autoHandleHEAD bool) *routeMethod {
	_ = "STUB: not implemented"
	return nil
}

func (m *routeMethods) updateAllowHeader() { _ = "STUB: not implemented"; return }

func (m *routeMethods) isHandler() bool { _ = "STUB: not implemented"; return false }

func (r *DefaultRouter) Routes() Routes { _ = "STUB: not implemented"; return *new(Routes) }

func (r *DefaultRouter) Remove(method string, path string) error {
	_ = "STUB: not implemented"
	return nil
}

type AddRouteError struct {
	Err    error
	Method string
	Path   string
}

func (e *AddRouteError) Error() string { _ = "STUB: not implemented"; return "" }

func (e *AddRouteError) Unwrap() error { _ = "STUB: not implemented"; return nil }

func newAddRouteError(route Route, err error) *AddRouteError { _ = "STUB: not implemented"; return nil }

func (r *DefaultRouter) Add(route Route) (RouteInfo, error) {
	_ = "STUB: not implemented"
	return *new(RouteInfo), nil
}

func normalizePathSlash(path string) string { _ = "STUB: not implemented"; return "" }

func (r *DefaultRouter) storeRouteInfo(ri RouteInfo) { _ = "STUB: not implemented"; return }

func (r *DefaultRouter) insert(t kind, path string, method string, ri routeMethod) {
	_ = "STUB: not implemented"
	return
}

func newNode(
	t kind,
	pre string,
	p *node,
	sc children,
	mh *routeMethods,
	paramsCount int,
	ppath string,
	paramChildren,
	anyChildren *node,
) *node {
	_ = "STUB: not implemented"
	return nil
}

func (n *node) refreshLeaf() { _ = "STUB: not implemented"; return }

func (n *node) addStaticChild(c *node) { _ = "STUB: not implemented"; return }

func (n *node) findStaticChild(l byte) *node { _ = "STUB: not implemented"; return nil }

func (n *node) findChildWithLabel(l byte) *node { _ = "STUB: not implemented"; return nil }

func (n *node) setHandler(method string, r *routeMethod) { _ = "STUB: not implemented"; return }

var notFoundRouteInfo = &RouteInfo{
	Method:     "",
	Path:       "",
	Parameters: nil,
	Name:       NotFoundRouteName,
}

var methodNotAllowedRouteInfo = &RouteInfo{
	Method:     "",
	Path:       "",
	Parameters: nil,
	Name:       MethodNotAllowedRouteName,
}

var notFoundHandler = func(c *Context) error {
	return ErrNotFound
}

var methodNotAllowedHandler = func(c *Context) error {

	routerAllowMethods, ok := c.Get(ContextKeyHeaderAllow).(string)
	if ok && routerAllowMethods != "" {
		c.Response().Header().Set(HeaderAllow, routerAllowMethods)
	}
	return ErrMethodNotAllowed
}

var optionsMethodHandler = func(c *Context) error {

	routerAllowMethods, ok := c.Get(ContextKeyHeaderAllow).(string)
	if ok && routerAllowMethods != "" {
		c.Response().Header().Set(HeaderAllow, routerAllowMethods)
	}
	return c.NoContent(http.StatusNoContent)
}

func (r *DefaultRouter) Route(c *Context) HandlerFunc {
	_ = "STUB: not implemented"
	return *new(HandlerFunc)
}

type PathValues []PathValue

type PathValue struct {
	Name  string
	Value string
}

func (p PathValues) Get(name string) (string, bool) { _ = "STUB: not implemented"; return "", false }

func (p PathValues) GetOr(name string, defaultValue string) string {
	_ = "STUB: not implemented"
	return ""
}
