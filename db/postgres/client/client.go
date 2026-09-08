package client // import "go.microcore.dev/runtime/db/postgres/client"

import (
	"fmt"
	"log/slog"
	"time"

	_ "go.microcore.dev/runtime"
	"go.microcore.dev/runtime/log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormLogger "gorm.io/gorm/logger"
)

type config struct {
	postgres postgres.Config
	gorm     *gorm.Config
}

var logger = log.New(pkg)

func New(opts ...Option) (*gorm.DB, error) {
	config := &config{
		postgres: postgres.Config{},
		gorm: &gorm.Config{
			Logger: gormLogger.NewSlogLogger(
				logger,
				gormLogger.Config{
					SlowThreshold:             200 * time.Millisecond,
					Colorful:                  false,
					IgnoreRecordNotFoundError: true,
					ParameterizedQueries:      true,
					// LogLevel is set to Silent to prevent redundant output, as errors are already
					// handled at the application level. Will be made configurable in future versions.
					LogLevel: gormLogger.Silent,
				},
			),
			TranslateError: false,
		},
	}

	for _, opt := range opts {
		opt(config)
	}

	client, err := gorm.Open(
		postgres.New(config.postgres),
		config.gorm,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create client: %w", err)
	}

	logger.Debug(
		"client created",
		slog.Group("postgres",
			slog.String("driver_name", config.postgres.DriverName),
			slog.String("dsn", MaskDSN(config.postgres.DSN)),
			slog.Bool("without_quoting_check", config.postgres.WithoutQuotingCheck),
			slog.Bool("prefer_simple_protocol", config.postgres.PreferSimpleProtocol),
			slog.Bool("without_returning", config.postgres.WithoutReturning),
		),
		slog.Group("gorm",
			slog.Bool("skip_default_transaction", config.gorm.SkipDefaultTransaction),
			slog.Duration("default_transaction_timeout", config.gorm.DefaultTransactionTimeout),
			slog.Duration("default_context_timeout", config.gorm.DefaultContextTimeout),
			slog.Bool("full_save_associations", config.gorm.FullSaveAssociations),
			slog.Bool("dry_run", config.gorm.DryRun),
			slog.Bool("prepare_stmt", config.gorm.PrepareStmt),
			slog.Int("prepare_stmt_max_size", config.gorm.PrepareStmtMaxSize),
			slog.Duration("prepare_stmt_ttl", config.gorm.PrepareStmtTTL),
			slog.Bool("disable_automatic_ping", config.gorm.DisableAutomaticPing),
			slog.Bool("disable_foreign_key_constraint_when_migrating", config.gorm.DisableForeignKeyConstraintWhenMigrating),
			slog.Bool("ignore_relationships_when_migrating", config.gorm.IgnoreRelationshipsWhenMigrating),
			slog.Bool("disable_nested_transaction", config.gorm.DisableNestedTransaction),
			slog.Bool("allow_global_update", config.gorm.AllowGlobalUpdate),
			slog.Bool("query_fields", config.gorm.QueryFields),
			slog.Int("create_batch_size", config.gorm.CreateBatchSize),
			slog.Bool("translate_error", config.gorm.TranslateError),
			slog.Bool("propagate_unscoped", config.gorm.PropagateUnscoped),
		),
	)

	return client, nil
}
