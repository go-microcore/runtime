package provider // import "go.microcore.dev/runtime/telemetry/trace/provider"

import (
	_ "go.microcore.dev/runtime"
	"go.microcore.dev/runtime/log"

	"go.opentelemetry.io/otel/sdk/trace"
)

var logger = log.New(pkg)

func New(opts ...Option) *trace.TracerProvider {
	options := []trace.TracerProviderOption{}

	for _, opt := range opts {
		opt(&options)
	}

	provider := trace.NewTracerProvider(options...)
	logger.Debug("provider created")
	
	return provider
}
