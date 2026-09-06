package echo

import (
	"time"
)

type TimeLayout string

type TimeOpts struct {
	Layout TimeLayout

	ParseInLocation *time.Location

	ToInLocation *time.Location
}

const (
	TimeLayoutUnixTime      = TimeLayout("UnixTime")
	TimeLayoutUnixTimeMilli = TimeLayout("UnixTimeMilli")
	TimeLayoutUnixTimeNano  = TimeLayout("UnixTimeNano")
)

func PathParam[T any](c *Context, paramName string, opts ...any) (T, error) {
	_ = "STUB: not implemented"
	return *new(T), nil
}

func PathParamOr[T any](c *Context, paramName string, defaultValue T, opts ...any) (T, error) {
	_ = "STUB: not implemented"
	return *new(T), nil
}

func QueryParam[T any](c *Context, key string, opts ...any) (T, error) {
	_ = "STUB: not implemented"
	return *new(T), nil
}

func QueryParamOr[T any](c *Context, key string, defaultValue T, opts ...any) (T, error) {
	_ = "STUB: not implemented"
	return *new(T), nil
}

func QueryParams[T any](c *Context, key string, opts ...any) ([]T, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func QueryParamsOr[T any](c *Context, key string, defaultValue []T, opts ...any) ([]T, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func FormValue[T any](c *Context, key string, opts ...any) (T, error) {
	_ = "STUB: not implemented"
	return *new(T), nil
}

func FormValueOr[T any](c *Context, key string, defaultValue T, opts ...any) (T, error) {
	_ = "STUB: not implemented"
	return *new(T), nil
}

func FormValues[T any](c *Context, key string, opts ...any) ([]T, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func FormValuesOr[T any](c *Context, key string, defaultValue []T, opts ...any) ([]T, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func ParseValues[T any](values []string, opts ...any) ([]T, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func ParseValuesOr[T any](values []string, defaultValue []T, opts ...any) ([]T, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func ParseValue[T any](value string, opts ...any) (T, error) {
	_ = "STUB: not implemented"
	return *new(T), nil
}

func ParseValueOr[T any](value string, defaultValue T, opts ...any) (T, error) {
	_ = "STUB: not implemented"
	return *new(T), nil
}

func bindValue(value string, dest any, opts ...any) error { _ = "STUB: not implemented"; return nil }
