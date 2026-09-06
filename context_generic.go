package echo

import "errors"

var ErrNonExistentKey = errors.New("non existent key")

var ErrInvalidKeyType = errors.New("invalid key type")

func ContextGet[T any](c *Context, key string) (T, error) {
	_ = "STUB: not implemented"
	return *new(T), nil
}

func ContextGetOr[T any](c *Context, key string, defaultValue T) (T, error) {
	_ = "STUB: not implemented"
	return *new(T), nil
}
