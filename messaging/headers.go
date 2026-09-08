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
