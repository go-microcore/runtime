package telemetry // import "go.microcore.dev/runtime/telemetry"

import (
	"time"

	_ "go.microcore.dev/runtime"
	"go.opentelemetry.io/otel/propagation"
)

const (
	pkg = "runtime/telemetry"

	DefaultShutdownTimeout = 10 * time.Second
	DefaultShutdownHandler = true
	DefaultSetLogProvider  = true

	DefaultMetricPeriodicReaderInterval = 30 * time.Second
	DefaultMetricPeriodicReaderTimeout  = 10 * time.Second

	DefaultLogExportInterval = 30 * time.Second
	DefaultLogExportTimeout  = 10 * time.Second
)

var (
	defaultPropagator = &propagation.TraceContext{}
)
