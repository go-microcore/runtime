package core // import "go.microcore.dev/runtime/transport/grpc/client/core"

import (
	_ "go.microcore.dev/runtime"
	"go.microcore.dev/runtime/log"
	"google.golang.org/grpc"
)

var logger = log.New(pkg)

func New(target string, opts ...Option) (*grpc.ClientConn, error) {
	options := []grpc.DialOption{}

	for _, opt := range opts {
		opt(&options)
	}

	core, err := grpc.NewClient(target, options...)
	if err != nil {
		return nil, err
	}

	logger.Debug("core created")

	return core, nil
}
