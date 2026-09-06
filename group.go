package echo

import (
	"io/fs"
)

type Group struct {
	echo       *Echo
	prefix     string
	middleware []MiddlewareFunc

	noAutoRegisterRoutes bool
}

func (g *Group) Use(middleware ...MiddlewareFunc) { _ = "STUB: not implemented"; return }

func (g *Group) CONNECT(path string, h HandlerFunc, m ...MiddlewareFunc) RouteInfo {
	_ = "STUB: not implemented"
	return *new(RouteInfo)
}

func (g *Group) DELETE(path string, h HandlerFunc, m ...MiddlewareFunc) RouteInfo {
	_ = "STUB: not implemented"
	return *new(RouteInfo)
}

func (g *Group) GET(path string, h HandlerFunc, m ...MiddlewareFunc) RouteInfo {
	_ = "STUB: not implemented"
	return *new(RouteInfo)
}

func (g *Group) HEAD(path string, h HandlerFunc, m ...MiddlewareFunc) RouteInfo {
	_ = "STUB: not implemented"
	return *new(RouteInfo)
}

func (g *Group) OPTIONS(path string, h HandlerFunc, m ...MiddlewareFunc) RouteInfo {
	_ = "STUB: not implemented"
	return *new(RouteInfo)
}

func (g *Group) PATCH(path string, h HandlerFunc, m ...MiddlewareFunc) RouteInfo {
	_ = "STUB: not implemented"
	return *new(RouteInfo)
}

func (g *Group) POST(path string, h HandlerFunc, m ...MiddlewareFunc) RouteInfo {
	_ = "STUB: not implemented"
	return *new(RouteInfo)
}

func (g *Group) PUT(path string, h HandlerFunc, m ...MiddlewareFunc) RouteInfo {
	_ = "STUB: not implemented"
	return *new(RouteInfo)
}

func (g *Group) QUERY(path string, h HandlerFunc, m ...MiddlewareFunc) RouteInfo {
	_ = "STUB: not implemented"
	return *new(RouteInfo)
}

func (g *Group) TRACE(path string, h HandlerFunc, m ...MiddlewareFunc) RouteInfo {
	_ = "STUB: not implemented"
	return *new(RouteInfo)
}

func (g *Group) Any(path string, handler HandlerFunc, middleware ...MiddlewareFunc) RouteInfo {
	_ = "STUB: not implemented"
	return *new(RouteInfo)
}

func (g *Group) Match(methods []string, path string, handler HandlerFunc, middleware ...MiddlewareFunc) Routes {
	_ = "STUB: not implemented"
	return *new(Routes)
}

func (g *Group) Group(prefix string, middleware ...MiddlewareFunc) (sg *Group) {
	_ = "STUB: not implemented"
	return nil
}

func (g *Group) Static(pathPrefix, fsRoot string, middleware ...MiddlewareFunc) RouteInfo {
	_ = "STUB: not implemented"
	return *new(RouteInfo)
}

func (g *Group) StaticFS(pathPrefix string, filesystem fs.FS, middleware ...MiddlewareFunc) RouteInfo {
	_ = "STUB: not implemented"
	return *new(RouteInfo)
}

func (g *Group) FileFS(path, file string, filesystem fs.FS, m ...MiddlewareFunc) RouteInfo {
	_ = "STUB: not implemented"
	return *new(RouteInfo)
}

func (g *Group) File(path, file string, middleware ...MiddlewareFunc) RouteInfo {
	_ = "STUB: not implemented"
	return *new(RouteInfo)
}

func (g *Group) RouteNotFound(path string, h HandlerFunc, m ...MiddlewareFunc) RouteInfo {
	_ = "STUB: not implemented"
	return *new(RouteInfo)
}

func (g *Group) Add(method, path string, handler HandlerFunc, middleware ...MiddlewareFunc) RouteInfo {
	_ = "STUB: not implemented"
	return *new(RouteInfo)
}

func (g *Group) AddRoute(route Route) (RouteInfo, error) {
	_ = "STUB: not implemented"
	return *new(RouteInfo), nil
}
