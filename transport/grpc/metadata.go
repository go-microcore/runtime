package grpc // import "go.microcore.dev/runtime/transport/grpc"

import (
	_ "go.microcore.dev/runtime"
	"google.golang.org/grpc/metadata"
)

type MetadataCarrier struct {
	Md metadata.MD
}

func (c MetadataCarrier) Get(key string) string {
	values := c.Md.Get(key)
	if len(values) == 0 {
		return ""
	}
	return values[0]
}

func (c MetadataCarrier) Set(key, value string) {
	c.Md.Set(key, value)
}

func (c MetadataCarrier) Keys() []string {
	keys := make([]string, 0, len(c.Md))
	for k := range c.Md {
		keys = append(keys, k)
	}
	return keys
}
