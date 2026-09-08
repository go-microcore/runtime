package kafka // import "go.microcore.dev/runtime/messaging/subscriber/kafka

import (
	"time"

	"github.com/IBM/sarama"
	_ "go.microcore.dev/runtime"
)

type Option func(*subscriber) error

// WithBrokers is kafka brokers list.
func WithBrokers(b []string) Option {
	return func(s *subscriber) error {
		s.config.Brokers = b
		return nil
	}
}

// WithSaramaConfig holds additional sarama settings.
func WithSaramaConfig(c *sarama.Config) Option {
	return func(s *subscriber) error {
		s.config.OverwriteSaramaConfig = c
		return nil
	}
}

// WithReconnectRetrySleep id how long about unsuccessful reconnecting next
// reconnect will occur.
func WithReconnectRetrySleep(d time.Duration) Option {
	return func(s *subscriber) error {
		s.config.ReconnectRetrySleep = d
		return nil
	}
}

func WithInitializeTopicDetails(d *sarama.TopicDetail) Option {
	return func(s *subscriber) error {
		s.config.InitializeTopicDetails = d
		return nil
	}
}

// WithDoNotWaitForTopicCreation is if true, SubscribeInitialize won't wait for all 
// partitions to be created across brokers. By default, SubscribeInitialize ensures 
// the topic is ready for consumer operations before returning.
func WithDoNotWaitForTopicCreation(v bool) Option {
	return func(s *subscriber) error {
		s.config.DoNotWaitForTopicCreation = v
		return nil
	}
}

// WithWaitForTopicCreationTimeout is timeout for waiting for topic creation.
func WithWaitForTopicCreationTimeout(d time.Duration) Option {
	return func(s *subscriber) error {
		s.config.WaitForTopicCreationTimeout = d
		return nil
	}
}