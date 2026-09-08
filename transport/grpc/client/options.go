package client // import "go.microcore.dev/runtime/transport/grpc/client"

import (
	_ "go.microcore.dev/runtime"
	"go.microcore.dev/runtime/transport/grpc/client/core"
	"google.golang.org/grpc"
)

type Option func(target string, client *client) error

func WithCore(core *grpc.ClientConn) Option {
	return func(target string, client *client) error {
		client.core = core
		return nil
	}
}

func WithCoreOptions(opts ...core.Option) Option {
	return func(target string, client *client) error {
		c, err := core.New(target, opts...)
		if err != nil {
			return err
		}
		client.core = c
		return nil
	}
}
