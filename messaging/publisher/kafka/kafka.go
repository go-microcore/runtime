package kafka // import "go.microcore.dev/runtime/messaging/publisher/kafka

import (
	"github.com/IBM/sarama"
	"github.com/ThreeDotsLabs/watermill"
	"github.com/ThreeDotsLabs/watermill-kafka/v3/pkg/kafka"
	"github.com/ThreeDotsLabs/watermill/message"
	_ "go.microcore.dev/runtime"
)

type (
	publisher struct {
		config kafka.PublisherConfig
		logger watermill.LoggerAdapter
	}
)

func New(opts ...Option) (message.Publisher, error) {
	config := sarama.NewConfig()

	config.Producer.RequiredAcks = sarama.WaitForAll
	config.Producer.Return.Successes = true

	p := &publisher{
		config: kafka.PublisherConfig{
			Marshaler:             kafka.DefaultMarshaler{},
			OverwriteSaramaConfig: config,
			Tracer:                nil,
		},
	}

	for _, opt := range opts {
		if err := opt(p); err != nil {
			return nil, err
		}
	}

	publisher, err := kafka.NewPublisher(p.config, p.logger)
	if err != nil {
		return nil, err
	}

	return publisher, nil
}
