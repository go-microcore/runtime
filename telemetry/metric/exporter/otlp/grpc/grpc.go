package grpc // import "go.microcore.dev/runtime/telemetry/metric/exporter/otlp/grpc"

import (
	"context"
	"fmt"

	_ "go.microcore.dev/runtime"
	"go.microcore.dev/runtime/log"

	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetricgrpc"
)

var logger = log.New(pkg)

func New(ctx context.Context, opts ...Option) (*otlpmetricgrpc.Exporter, error) {
	options := []otlpmetricgrpc.Option{}

	for _, opt := range opts {
		opt(&options)
	}

	exporter, err := otlpmetricgrpc.New(ctx, options...)
	if err != nil {
		return nil, fmt.Errorf("failed to create exporter: %w", err)
	}

	logger.Debug("exporter created")

	return exporter, nil
}
