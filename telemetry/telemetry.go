package telemetry // import "go.microcore.dev/runtime/telemetry"

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus/promhttp"

	logSdk "go.opentelemetry.io/otel/sdk/log"
	metricSdk "go.opentelemetry.io/otel/sdk/metric"
	metricSdkExemplar "go.opentelemetry.io/otel/sdk/metric/exemplar"
	traceSdk "go.opentelemetry.io/otel/sdk/trace"

	telemetryLog "go.microcore.dev/runtime/telemetry/log"

	logProvider "go.microcore.dev/runtime/telemetry/log/provider"
	metricProvider "go.microcore.dev/runtime/telemetry/metric/provider"
	traceProvider "go.microcore.dev/runtime/telemetry/trace/provider"

	logOtlpGrpcExporter "go.microcore.dev/runtime/telemetry/log/exporter/otlp/grpc"
	metricOtlpGrpcExporter "go.microcore.dev/runtime/telemetry/metric/exporter/otlp/grpc"
	traceOtlpGrpcExporter "go.microcore.dev/runtime/telemetry/trace/exporter/otlp/grpc"

	metricPeriodicReader "go.microcore.dev/runtime/telemetry/metric/reader/periodic"

	otelLog "go.opentelemetry.io/otel/log"
	otelMetric "go.opentelemetry.io/otel/metric"
	otelTrace "go.opentelemetry.io/otel/trace"

	"go.opentelemetry.io/contrib/bridges/otelslog"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	semconv "go.opentelemetry.io/otel/semconv/v1.4.0"

	_ "go.microcore.dev/runtime"
	"go.microcore.dev/runtime/log"
	"go.microcore.dev/runtime/shutdown"
)

type (
	Manager interface {
		GetTraceProvider() *traceSdk.TracerProvider
		GetMetricProvider() *metricSdk.MeterProvider
		GetLogProvider() *logSdk.LoggerProvider
		GetTracer() otelTrace.Tracer
		GetMeter() otelMetric.Meter
		GetLogger() otelLog.Logger
		GetPropagator() propagation.TextMapPropagator
		GetMetricsHttpHandler() http.Handler
		GetShutdownTimeout() time.Duration
		GetShutdownHandler() bool
		GetSetLogProvider() bool
		ForceFlush(ctx context.Context) error
		Shutdown(ctx context.Context, code int) error
	}

	t struct {
		traceProvider   *traceSdk.TracerProvider
		metricProvider  *metricSdk.MeterProvider
		logProvider     *logSdk.LoggerProvider
		propagator      propagation.TextMapPropagator
		shutdownTimeout time.Duration
		shutdownHandler bool
		setLogProvider  bool
	}
)

var logger = log.New(pkg)

func New(opts ...Option) Manager {
	t := &t{
		propagator:      defaultPropagator,
		shutdownTimeout: DefaultShutdownTimeout,
		shutdownHandler: DefaultShutdownHandler,
		setLogProvider:  DefaultSetLogProvider,
	}

	for _, opt := range opts {
		opt(t)
	}

	if t.traceProvider == nil {
		t.traceProvider = traceProvider.New()
	}

	if t.metricProvider == nil {
		t.metricProvider = metricProvider.New()
	}

	if t.logProvider == nil {
		t.logProvider = logProvider.New()
	}

	if t.shutdownHandler {
		shutdown.AddHandler(t.Shutdown)
		logger.Debug("shutdown handler registered")
	}

	if t.setLogProvider {
		logger.Info(
			"switching logger backend to telemetry",
			slog.String("provider", logProvider.InstrumentationName),
		)
		log.SetBackend(
			otelslog.NewHandler(
				logProvider.InstrumentationName,
				otelslog.WithLoggerProvider(t.logProvider),
			),
		)
	}

	return t
}

func NewDefaultInsecureOtlpGrpc(ctx context.Context, endpoint string, service string) (Manager, error) {
	host, err := os.Hostname()
	if err != nil {
		host = "undefined"
	}

	// Create trace exporter
	otlpTraceGrpcExporter, err := traceOtlpGrpcExporter.New(
		ctx,
		traceOtlpGrpcExporter.WithEndpoint(endpoint),
		traceOtlpGrpcExporter.WithInsecure(),
	)
	if err != nil {
		return nil, err
	}

	// Create metric exporter
	otlpMetricGrpcExporter, err := metricOtlpGrpcExporter.New(
		ctx,
		metricOtlpGrpcExporter.WithEndpoint(endpoint),
		metricOtlpGrpcExporter.WithInsecure(),
	)
	if err != nil {
		return nil, err
	}

	// Create log exporter
	otlpLogGrpcExporter, err := logOtlpGrpcExporter.New(
		ctx,
		logOtlpGrpcExporter.WithEndpoint(endpoint),
		logOtlpGrpcExporter.WithInsecure(),
	)
	if err != nil {
		return nil, err
	}

	return New(
		WithTraceProviderOptions(
			traceProvider.WithBatcher(
				otlpTraceGrpcExporter,
			),
			traceProvider.WithSampler(
				traceSdk.ParentBased(
					traceSdk.AlwaysSample(),
					traceSdk.WithRemoteParentSampled(
						traceSdk.AlwaysSample(),
					),
					traceSdk.WithRemoteParentNotSampled(
						traceSdk.NeverSample(),
					),
					traceSdk.WithLocalParentSampled(
						traceSdk.AlwaysSample(),
					),
					traceSdk.WithLocalParentNotSampled(
						traceSdk.NeverSample(),
					),
				),
			),
			traceProvider.WithResource(
				resource.NewWithAttributes(
					semconv.SchemaURL,
					semconv.ServiceNameKey.String(service),
					semconv.HostNameKey.String(host),
				),
			),
		),
		WithMetricProviderOptions(
			metricProvider.WithReader(
				metricPeriodicReader.New(
					otlpMetricGrpcExporter,
					metricPeriodicReader.WithInterval(DefaultMetricPeriodicReaderInterval),
					metricPeriodicReader.WithTimeout(DefaultMetricPeriodicReaderTimeout),
				),
			),
			metricProvider.WithExemplarFilter(
				metricSdkExemplar.TraceBasedFilter,
			),
			metricProvider.WithResource(
				resource.NewWithAttributes(
					semconv.SchemaURL,
					semconv.ServiceNameKey.String(service),
					semconv.HostNameKey.String(host),
				),
			),
		),
		WithLogProviderOptions(
			logProvider.WithProcessor(
				telemetryLog.NewProcessor(
					logSdk.NewBatchProcessor(
						otlpLogGrpcExporter,
						logSdk.WithExportInterval(DefaultLogExportInterval),
						logSdk.WithExportTimeout(DefaultLogExportTimeout),
					),
				),
			),
			logProvider.WithResource(
				resource.NewWithAttributes(
					semconv.SchemaURL,
					semconv.ServiceNameKey.String(service),
					semconv.HostNameKey.String(host),
				),
			),
		),
	), nil
}

func (t *t) GetTraceProvider() *traceSdk.TracerProvider {
	return t.traceProvider
}

func (t *t) GetMetricProvider() *metricSdk.MeterProvider {
	return t.metricProvider
}

func (t *t) GetLogProvider() *logSdk.LoggerProvider {
	return t.logProvider
}

func (t *t) GetTracer() otelTrace.Tracer {
	return t.traceProvider.Tracer(traceProvider.InstrumentationName)
}

func (t *t) GetMeter() otelMetric.Meter {
	return t.metricProvider.Meter(metricProvider.InstrumentationName)
}

func (t *t) GetLogger() otelLog.Logger {
	return t.logProvider.Logger(logProvider.InstrumentationName)
}

func (t *t) GetPropagator() propagation.TextMapPropagator {
	return t.propagator
}

func (t *t) GetMetricsHttpHandler() http.Handler {
	return promhttp.Handler()
}

func (t *t) GetShutdownTimeout() time.Duration {
	return t.shutdownTimeout
}

func (t *t) GetShutdownHandler() bool {
	return t.shutdownHandler
}

func (t *t) GetSetLogProvider() bool {
	return t.setLogProvider
}

func (t *t) ForceFlush(ctx context.Context) error {
	logger.Debug("force flush")

	providers := []struct {
		name string
		fn   func(context.Context) error
	}{
		{"trace", t.traceProvider.ForceFlush},
		{"metric", t.metricProvider.ForceFlush},
		{"log", t.logProvider.ForceFlush},
	}

	return runProviders(ctx, "force flush", providers)
}

func (t *t) Shutdown(ctx context.Context, code int) error {
	ctx, cancel := context.WithTimeout(ctx, t.shutdownTimeout)
	defer cancel()

	logger.Debug(
		"shutdown",
		slog.Int("code", code),
	)

	providers := []struct {
		name string
		fn   func(context.Context) error
	}{
		{"trace", t.traceProvider.Shutdown},
		{"metric", t.metricProvider.Shutdown},
		{"log", t.logProvider.Shutdown},
	}

	return errors.Join(
		t.ForceFlush(ctx),
		runProviders(ctx, "shutdown", providers),
	)
}

func runProviders(ctx context.Context, action string, providers []struct {
	name string
	fn   func(context.Context) error
}) error {
	var wg sync.WaitGroup
	var mu sync.Mutex
	var errs []error

	for _, p := range providers {
		if p.fn == nil {
			continue
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := p.fn(ctx); err != nil {
				mu.Lock()
				errs = append(errs, fmt.Errorf("telemetry %s %s failed: %w", p.name, action, err))
				mu.Unlock()
			}
		}()
	}

	wg.Wait()
	return errors.Join(errs...)
}
