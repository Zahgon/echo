package echo

import (
	"sync"
)

func NewConcurrentRouter(r Router) Router { _ = "STUB: not implemented"; return *new(Router) }

type concurrentRouter struct {
	mu     sync.RWMutex
	router Router
}

func (r *concurrentRouter) Route(c *Context) HandlerFunc {
	_ = "STUB: not implemented"
	return *new(HandlerFunc)
}

func (r *concurrentRouter) Routes() Routes { _ = "STUB: not implemented"; return *new(Routes) }

func (r *concurrentRouter) Add(routable Route) (RouteInfo, error) {
	_ = "STUB: not implemented"
	return *new(RouteInfo), nil
}

func (r *concurrentRouter) Remove(method string, path string) error {
	_ = "STUB: not implemented"
	return nil
}
