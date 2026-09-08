package postgres // import "go.microcore.dev/runtime/db/postgres"

import (
	"time"

	_ "go.microcore.dev/runtime"
	"go.microcore.dev/runtime/db/postgres/client"

	"gorm.io/gorm"
)

type Option func(*manager) error

func WithClient(client *gorm.DB) Option {
	return func(m *manager) error {
		m.client = client
		return nil
	}
}

func WithClientOptions(opts ...client.Option) Option {
	return func(m *manager) error {
		client, err := client.New(opts...)
		if err != nil {
			return err
		}
		m.client = client
		return nil
	}
}

func WithShutdownTimeout(timeout time.Duration) Option {
	return func(m *manager) error {
		m.shutdownTimeout = timeout
		return nil
	}
}

func WithoutShutdownHandler() Option {
	return func(m *manager) error {
		m.shutdownHandler = false
		return nil
	}
}
