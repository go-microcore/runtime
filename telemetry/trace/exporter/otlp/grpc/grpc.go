package grpc // import "go.microcore.dev/runtime/telemetry/trace/exporter/otlp/grpc"

import (
	"context"
	"fmt"

	_ "go.microcore.dev/runtime"
	"go.microcore.dev/runtime/log"

	"go.opentelemetry.io/otel/exporters/otlp/otlptrace"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
)

var logger = log.New(pkg)

func New(ctx context.Context, opts ...Option) (*otlptrace.Exporter, error) {
	options := []otlptracegrpc.Option{}

	for _, opt := range opts {
		opt(&options)
	}

	exporter, err := otlptracegrpc.New(ctx, options...)
	if err != nil {
		return nil, fmt.Errorf("failed to create exporter: %w", err)
	}

	logger.Debug("exporter created")

	return exporter, nil
}
