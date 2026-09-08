package server // import "go.microcore.dev/runtime/transport/grpc/server"

import (
	"context"
	"log/slog"
	"net"
	"time"

	_ "go.microcore.dev/runtime"
	"go.microcore.dev/runtime/log"
	"go.microcore.dev/runtime/shutdown"
	"go.microcore.dev/runtime/transport/grpc/server/core"
	"go.microcore.dev/runtime/transport/grpc/server/listener"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

type (
	Manager interface {
		SetListener(listener net.Listener) Manager
		SetCore(core *grpc.Server) Manager
		Core() *grpc.Server
		EnableReflection() Manager
		Listen() <-chan error
		Up()
		GetShutdownTimeout() time.Duration
		GetShutdownHandler() bool
		Shutdown(ctx context.Context, code int) error
	}

	server struct {
		listener        net.Listener
		core            *grpc.Server
		shutdownTimeout time.Duration
		shutdownHandler bool
	}
)

var logger = log.New(pkg)

func New(opts ...Option) (Manager, error) {
	server := &server{
		shutdownTimeout: DefaultShutdownTimeout,
		shutdownHandler: DefaultShutdownHandler,
	}

	for _, opt := range opts {
		if err := opt(server); err != nil {
			return nil, err
		}
	}

	if server.listener == nil {
		listener, err := listener.New()
		if err != nil {
			return nil, err
		}
		server.listener = listener
	}

	if server.core == nil {
		server.core = core.New()
	}

	if server.shutdownHandler {
		shutdown.AddHandler(server.Shutdown)
		logger.Debug("shutdown handler registered")
	}

	return server, nil
}

func (s *server) SetListener(listener net.Listener) Manager {
	s.listener = listener
	return s
}

func (s *server) SetCore(core *grpc.Server) Manager {
	s.core = core
	return s
}

func (s *server) Core() *grpc.Server {
	return s.core
}

func (s *server) EnableReflection() Manager {
	reflection.Register(s.core)
	return s
}

func (s *server) Listen() <-chan error {
	exit := make(chan error, 1)
	go func() {
		addr := s.listener.Addr().(*net.TCPAddr)
		host := addr.IP.String()
		port := addr.Port
		network := addr.Network()

		logger.Info(
			"started",
			slog.String("network", network),
			slog.String("host", host),
			slog.Int("port", port),
		)

		if err := s.core.Serve(s.listener); err != nil {
			exit <- err
		}

		close(exit)
	}()
	return exit
}

func (s *server) Up() {
	if err := <-s.Listen(); err != nil {
		logger.Error(
			"failed to listen",
			slog.Any("error", err),
		)
	}
	logger.Info("stopped")
}

func (s *server) GetShutdownTimeout() time.Duration {
	return s.shutdownTimeout
}

func (s *server) GetShutdownHandler() bool {
	return s.shutdownHandler
}

func (s *server) Shutdown(ctx context.Context, code int) error {
	ctx, cancel := context.WithTimeout(ctx, s.shutdownTimeout)
	defer cancel()

	logger.Debug(
		"shutdown started",
		slog.Int("code", code),
	)

	done := make(chan struct{})

	go func() {
		s.core.GracefulStop()
		close(done)
	}()

	select {
	case <-done:
		logger.Debug("shutdown completed gracefully")
	case <-ctx.Done():
		logger.Warn("shutdown timed out, forcing stop")
		s.core.Stop() // fallback
		<-done
	}

	return nil
}
