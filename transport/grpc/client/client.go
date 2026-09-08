package client // import "go.microcore.dev/runtime/transport/grpc/client"

import (
	"context"
	"log/slog"
	"time"

	_ "go.microcore.dev/runtime"
	"go.microcore.dev/runtime/log"
	"go.microcore.dev/runtime/shutdown"
	"go.microcore.dev/runtime/transport/grpc/client/core"
	"google.golang.org/grpc"
)

type (
	Manager interface {
		SetCore(core *grpc.ClientConn) Manager
		Core() *grpc.ClientConn
		GetShutdownTimeout() time.Duration
		GetShutdownHandler() bool
		Shutdown(ctx context.Context, code int) error
	}

	client struct {
		core            *grpc.ClientConn
		shutdownTimeout time.Duration
		shutdownHandler bool
	}
)

var logger = log.New(pkg)

func New(target string, opts ...Option) (Manager, error) {
	client := &client{
		shutdownTimeout: DefaultShutdownTimeout,
		shutdownHandler: DefaultShutdownHandler,
	}

	for _, opt := range opts {
		if err := opt(target, client); err != nil {
			return nil, err
		}
	}

	if client.core == nil {
		c, err := core.New(target)
		if err != nil {
			return nil, err
		}
		client.core = c
	}

	if client.shutdownHandler {
		shutdown.AddHandler(client.Shutdown)
		logger.Debug("shutdown handler registered")
	}

	return client, nil
}

func (s *client) SetCore(core *grpc.ClientConn) Manager {
	s.core = core
	return s
}

func (s *client) Core() *grpc.ClientConn {
	return s.core
}

func (s *client) GetShutdownTimeout() time.Duration {
	return s.shutdownTimeout
}

func (s *client) GetShutdownHandler() bool {
	return s.shutdownHandler
}

func (s *client) Shutdown(ctx context.Context, code int) error {
	ctx, cancel := context.WithTimeout(ctx, s.shutdownTimeout)
	defer cancel()

	logger.Debug(
		"shutdown",
		slog.Int("code", code),
	)

	done := make(chan error, 1)

	go func() {
		done <- s.core.Close()
	}()

	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}
