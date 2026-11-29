package messaging // import "go.microcore.dev/runtime/messaging

import (
	_ "go.microcore.dev/runtime"
)

type (
	Headers map[string]string
)

func (h Headers) Get(key string) (string, bool) {
	if h == nil {
		return "", false
	}
	val, ok := h[key]
	return val, ok
}

type HeadersCarrier struct {
	Headers Headers
}

func (c HeadersCarrier) Get(key string) string {
	return c.Headers[key]
}

func (c HeadersCarrier) Set(key, value string) {
	c.Headers[key] = value
}

func (c HeadersCarrier) Keys() []string {
	keys := make([]string, 0, len(c.Headers))
	for k := range c.Headers {
		keys = append(keys, k)
	}
	return keys
}