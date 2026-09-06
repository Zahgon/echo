package middleware

import (
	"bufio"
	"crypto/rand"
	"sync"
)

const (
	_ = int64(1 << (10 * iota))

	KB

	MB

	GB

	TB

	PB

	EB
)

func matchScheme(domain, pattern string) bool { _ = "STUB: not implemented"; return false }

func createRandomStringGenerator(length uint8) func() string { _ = "STUB: not implemented"; return nil }

var randomReaderPool = sync.Pool{New: func() any {
	return bufio.NewReader(rand.Reader)
}}

const randomStringCharset = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
const randomStringCharsetLen = 52
const randomStringMaxByte = 255 - (256 % randomStringCharsetLen)

type randStringScratch struct {
	b []byte
	r []byte
}

var randStringScratchPool = sync.Pool{New: func() any { return new(randStringScratch) }}

func randomString(length uint8) string { _ = "STUB: not implemented"; return "" }

func validateOrigins(origins []string, what string) error { _ = "STUB: not implemented"; return nil }

func validateOrigin(origin string, what string) error { _ = "STUB: not implemented"; return nil }
