package postgres // import "go.microcore.dev/runtime/db/postgres"

import (
	"context"
	"log/slog"
	"time"

	_ "go.microcore.dev/runtime"
	"go.microcore.dev/runtime/db/postgres/client"
	"go.microcore.dev/runtime/log"
	"go.microcore.dev/runtime/shutdown"
	"go.microcore.dev/runtime/telemetry"

	"gorm.io/gorm"
	"gorm.io/plugin/opentelemetry/tracing"

	"github.com/go-gormigrate/gormigrate/v2"
)

type (
	Manager interface {
		Client() *gorm.DB
		SetTelemetryManager(telemetry telemetry.Manager) error
		Migrate(migrations []*gormigrate.Migration, options *gormigrate.Options) error
		Transaction(ctx context.Context, fn func(Manager) error) error
		GetShutdownTimeout() time.Duration
		GetShutdownHandler() bool
		Shutdown(ctx context.Context, code int) error
	}

	manager struct {
		client          *gorm.DB
		shutdownTimeout time.Duration
		shutdownHandler bool
	}
)

var logger = log.New(pkg)

func New(opts ...Option) (Manager, error) {
	m := &manager{
		shutdownTimeout: DefaultShutdownTimeout,
		shutdownHandler: DefaultShutdownHandler,
	}

	for _, opt := range opts {
		if err := opt(m); err != nil {
			return nil, err
		}
	}

	if m.client == nil {
		client, err := client.New()
		if err != nil {
			return nil, err
		}
		m.client = client
	}

	if m.shutdownHandler {
		shutdown.AddHandler(m.Shutdown)
		logger.Debug("shutdown handler registered")
	}

	return m, nil
}

func (m *manager) Client() *gorm.DB {
	return m.client
}

func (m *manager) SetTelemetryManager(
	telemetry telemetry.Manager,
) error {
	return m.client.Use(
		tracing.NewPlugin(
			tracing.WithTracerProvider(
				telemetry.GetTraceProvider(),
			),
		),
	)
}

func (m *manager) Migrate(
	migrations []*gormigrate.Migration,
	options *gormigrate.Options,
) error {
	return gormigrate.New(m.client, options, migrations).Migrate()
}

// Transaction executes fn within a database transaction.
//
// A scoped transactional manager is created and passed to the callback.
// The transactional manager inherits the current manager configuration
// but uses the transaction-bound *gorm.DB instance internally.
//
// If fn returns an error, the transaction is rolled back.
// If fn completes successfully, the transaction is committed.
func (m *manager) Transaction(
	ctx context.Context,
	fn func(Manager) error,
) error {
	return m.client.
		WithContext(ctx).
		Transaction(func(tx *gorm.DB) error {
			txm := *m
			txm.client = tx
			return fn(&txm)
		})
}

func (m *manager) GetShutdownTimeout() time.Duration {
	return m.shutdownTimeout
}

func (m *manager) GetShutdownHandler() bool {
	return m.shutdownHandler
}

func (m *manager) Shutdown(
	ctx context.Context,
	code int,
) error {
	ctx, cancel := context.WithTimeout(ctx, m.shutdownTimeout)
	defer cancel()

	logger.Debug(
		"shutdown",
		slog.Int("code", code),
	)

	db, err := m.client.DB()
	if err != nil {
		return err
	}

	ch := make(chan error, 1)
	go func() {
		ch <- db.Close()
	}()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case err := <-ch:
		if err == nil {
			logger.Debug("database connection closed")
		}
		return err
	}
}
