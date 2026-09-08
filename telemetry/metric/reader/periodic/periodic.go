package periodic // import "go.microcore.dev/runtime/telemetry/metric/reader/periodic"

import (
	_ "go.microcore.dev/runtime"
	"go.microcore.dev/runtime/log"

	"go.opentelemetry.io/otel/sdk/metric"
)

var logger = log.New(pkg)

func New(exporter metric.Exporter, opts ...Option) *metric.PeriodicReader {
	options := []metric.PeriodicReaderOption{}
	for _, opt := range opts {
		opt(&options)
	}
	reader := metric.NewPeriodicReader(exporter, options...)
	logger.Debug("reader created")
	return reader
}
