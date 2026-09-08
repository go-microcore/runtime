package provider // import "go.microcore.dev/runtime/telemetry/metric/provider"

import (
	_ "go.microcore.dev/runtime"
	"go.microcore.dev/runtime/log"

	"go.opentelemetry.io/otel/sdk/metric"
)

var logger = log.New(pkg)

func New(opts ...Option) *metric.MeterProvider {
	options := []metric.Option{}
	for _, opt := range opts {
		opt(&options)
	}
	provider := metric.NewMeterProvider(options...)
	logger.Debug("provider created")
	return provider
}
