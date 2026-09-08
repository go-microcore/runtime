package core // import "go.microcore.dev/runtime/transport/grpc/server/core"

import (
	_ "go.microcore.dev/runtime"
	"go.microcore.dev/runtime/log"
	"google.golang.org/grpc"
)

var logger = log.New(pkg)

func New(opts ...Option) *grpc.Server {
	options := []grpc.ServerOption{}

	for _, opt := range opts {
		opt(&options)
	}

	core := grpc.NewServer(options...)
	logger.Debug("core created")

	return core
}
