package kafka // import "go.microcore.dev/runtime/messaging/publisher/kafka

import (
	"github.com/IBM/sarama"
	_ "go.microcore.dev/runtime"
)

type Option func(*publisher) error

// WithBrokers is kafka brokers list.
func WithBrokers(b []string) Option {
	return func(s *publisher) error {
		s.config.Brokers = b
		return nil
	}
}

// WithSaramaConfig holds additional sarama settings.
func WithSaramaConfig(c *sarama.Config) Option {
	return func(s *publisher) error {
		s.config.OverwriteSaramaConfig = c
		return nil
	}
}
