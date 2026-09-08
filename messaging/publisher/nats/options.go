package nats // import "go.microcore.dev/runtime/messaging/publisher/nats

import (
	natsw "github.com/ThreeDotsLabs/watermill-nats/v2/pkg/nats"
	"github.com/nats-io/nats.go"
	_ "go.microcore.dev/runtime"
)

type Option func(*publisher) error

// WithURL is the NATS URL.
func WithURL(u string) Option {
	return func(s *publisher) error {
		s.config.URL = u
		return nil
	}
}

// WithNatsOptions are custom options for a connection.
func WithNatsOptions(o []nats.Option) Option {
	return func(s *publisher) error {
		s.config.NatsOptions = o
		return nil
	}
}

// WithJetStream holds JetStream specific settings.
func WithJetStream(c natsw.JetStreamConfig) Option {
	return func(s *publisher) error {
		s.config.JetStream = c
		return nil
	}
}
