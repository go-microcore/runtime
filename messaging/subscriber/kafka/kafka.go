package kafka // import "go.microcore.dev/runtime/messaging/subscriber/kafka

import (
	"time"

	"github.com/IBM/sarama"
	"github.com/ThreeDotsLabs/watermill"
	"github.com/ThreeDotsLabs/watermill-kafka/v3/pkg/kafka"
	"github.com/ThreeDotsLabs/watermill/message"
	_ "go.microcore.dev/runtime"
)

type (
	subscriber struct {
		config kafka.SubscriberConfig
		logger watermill.LoggerAdapter
	}
)

func New(group string, opts ...Option) (message.Subscriber, error) {
	saramaSubscriberConfig := kafka.DefaultSaramaSubscriberConfig()
	saramaSubscriberConfig.Consumer.Offsets.Initial = sarama.OffsetOldest
	saramaSubscriberConfig.Consumer.Offsets.AutoCommit.Enable = false

	s := &subscriber{
		config: kafka.SubscriberConfig{
			Unmarshaler:                 kafka.DefaultMarshaler{},
			OverwriteSaramaConfig:       saramaSubscriberConfig,
			ConsumerGroup:               group,
			NackResendSleep:             0,
			ReconnectRetrySleep:         time.Second,
			InitializeTopicDetails:      nil,
			DoNotWaitForTopicCreation:   true,
			WaitForTopicCreationTimeout: 0,
			Tracer:                      nil,
		},
	}

	for _, opt := range opts {
		if err := opt(s); err != nil {
			return nil, err
		}
	}

	subscriber, err := kafka.NewSubscriber(s.config, s.logger)
	if err != nil {
		return nil, err
	}

	return subscriber, nil
}
