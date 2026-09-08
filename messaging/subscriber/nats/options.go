package nats // import "go.microcore.dev/runtime/messaging/subscriber/nats

import (
	"time"

	natsw "github.com/ThreeDotsLabs/watermill-nats/v2/pkg/nats"
	"github.com/nats-io/nats.go"
	_ "go.microcore.dev/runtime"
)

type Option func(*subscriber) error

// WithURL is the NATS URL.
func WithURL(u string) Option {
	return func(s *subscriber) error {
		s.config.URL = u
		return nil
	}
}

// WithSubscribersCount determines how many concurrent subscribers should be started.
func WithSubscribersCount(c int) Option {
	return func(s *subscriber) error {
		s.config.SubscribersCount = c
		return nil
	}
}

// WithAckWaitTimeout how long subscriber should wait for Ack/Nack. When no Ack/Nack 
// was received, message will be redelivered.
func WithAckWaitTimeout(t time.Duration) Option {
	return func(s *subscriber) error {
		s.config.AckWaitTimeout = t
		return nil
	}
}

// WithCloseTimeout determines how long subscriber will wait for Ack/Nack on close.
// When no Ack/Nack is received after CloseTimeout, subscriber will be closed.
func WithCloseTimeout(t time.Duration) Option {
	return func(s *subscriber) error {
		s.config.CloseTimeout = t
		return nil
	}
}

// WithSubscribeTimeout determines how long subscriber will wait for a successful subscription.
func WithSubscribeTimeout(t time.Duration) Option {
	return func(s *subscriber) error {
		s.config.SubscribeTimeout = t
		return nil
	}
}

// WithNatsOptions are custom options for a connection.
func WithNatsOptions(o []nats.Option) Option {
	return func(s *subscriber) error {
		s.config.NatsOptions = o
		return nil
	}
}

// WithJetStream holds JetStream specific settings.
func WithJetStream(c natsw.JetStreamConfig) Option {
	return func(s *subscriber) error {
		s.config.JetStream = c
		return nil
	}
}
