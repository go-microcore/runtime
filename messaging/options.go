package messaging // import "go.microcore.dev/runtime/messaging"

import (
	"time"

	"github.com/ThreeDotsLabs/watermill/message"
	_ "go.microcore.dev/runtime"
)

type Option func(*manager) error

func WithSubscriber(subscriber message.Subscriber) Option {
	return func(m *manager) error {
		m.subscriber = subscriber
		return nil
	}
}

func WithPublisher(publisher message.Publisher) Option {
	return func(m *manager) error {
		m.publisher = publisher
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
