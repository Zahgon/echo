package echo

import (
	"sync"
)

type DefaultJSONSerializer struct{}

var jsonBufPool = sync.Pool{New: newJSONBuf}

func newJSONBuf() any { _ = "STUB: not implemented"; return *new(any) }

const maxPooledJSONBuf = 1 << 16

func (d DefaultJSONSerializer) Serialize(c *Context, target any, indent string) error {
	_ = "STUB: not implemented"
	return nil
}

func (d DefaultJSONSerializer) Deserialize(c *Context, target any) error {
	_ = "STUB: not implemented"
	return nil
}
