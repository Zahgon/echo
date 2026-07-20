package echotest

import (
	"testing"
)

type loadBytesOpts func([]byte) []byte

func TrimNewlineEnd(bytes []byte) []byte { _ = "STUB: not implemented"; return nil }

func LoadBytes(t *testing.T, name string, opts ...loadBytesOpts) []byte {
	_ = "STUB: not implemented"
	return nil
}

func loadBytes(t *testing.T, name string, callDepth int) []byte {
	_ = "STUB: not implemented"
	return nil
}
