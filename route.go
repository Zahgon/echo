package echo

type Route struct {
	Method string
	Path   string
	Name   string

	Handler     HandlerFunc
	Middlewares []MiddlewareFunc

	allowOverwrite bool
}

func (r Route) ToRouteInfo(params []string) RouteInfo {
	_ = "STUB: not implemented"
	return *new(RouteInfo)
}

func (r Route) WithPrefix(pathPrefix string, middlewares []MiddlewareFunc) Route {
	_ = "STUB: not implemented"
	return *new(Route)
}

type RouteInfo struct {
	Name       string
	Method     string
	Path       string
	Parameters []string
}

func (r RouteInfo) Clone() RouteInfo { _ = "STUB: not implemented"; return *new(RouteInfo) }

func (r RouteInfo) Reverse(pathValues ...any) string { _ = "STUB: not implemented"; return "" }

func HandlerName(h HandlerFunc) string { _ = "STUB: not implemented"; return "" }

func (r Routes) Clone() Routes { _ = "STUB: not implemented"; return *new(Routes) }

func (r Routes) Reverse(routeName string, pathValues ...any) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

func (r Routes) FindByMethodPath(method string, path string) (RouteInfo, error) {
	_ = "STUB: not implemented"
	return *new(RouteInfo), nil
}

func (r Routes) FilterByMethod(method string) (Routes, error) {
	_ = "STUB: not implemented"
	return *new(Routes), nil
}

func (r Routes) FilterByPath(path string) (Routes, error) {
	_ = "STUB: not implemented"
	return *new(Routes), nil
}

func (r Routes) FilterByName(name string) (Routes, error) {
	_ = "STUB: not implemented"
	return *new(Routes), nil
}
