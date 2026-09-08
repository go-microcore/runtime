package server // import "go.microcore.dev/runtime/transport/grpc/server"

import (
	"net"

	_ "go.microcore.dev/runtime"
	"go.microcore.dev/runtime/transport/grpc/server/core"
	"go.microcore.dev/runtime/transport/grpc/server/listener"
	"google.golang.org/grpc"
)

type Option func(*server) error

func WithListener(listener net.Listener) Option {
	return func(s *server) error {
		s.listener = listener
		return nil
	}
}

func WithListenerOptions(opts ...listener.Option) Option {
	return func(s *server) error {
		listener, err := listener.New(opts...)
		if err != nil {
			return err
		}
		s.listener = listener
		return nil
	}
}

func WithCore(core *grpc.Server) Option {
	return func(s *server) error {
		s.core = core
		return nil
	}
}

func WithCoreOptions(opts ...core.Option) Option {
	return func(s *server) error {
		s.core = core.New(opts...)
		return nil
	}
}
