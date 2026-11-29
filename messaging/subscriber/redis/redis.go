package redis // import "go.microcore.dev/runtime/messaging/subscriber/redis

import (
	"github.com/ThreeDotsLabs/watermill"
	"github.com/ThreeDotsLabs/watermill-redisstream/pkg/redisstream"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/google/uuid"
	_ "go.microcore.dev/runtime"
)

type (
	subscriber struct {
		config redisstream.SubscriberConfig
		logger watermill.LoggerAdapter
	}
)

func New(group string, opts ...Option) (message.Subscriber, error) {
	s := &subscriber{
		config: redisstream.SubscriberConfig{
			Unmarshaller:                  redisstream.DefaultMarshallerUnmarshaller{},
			Consumer:                      uuid.NewString(),
			ConsumerGroup:                 group,
			NackResendSleep:               DefaultNackResendSleep,
			BlockTime:                     DefaultBlockTime,
			ClaimInterval:                 DefaultClaimInterval,
			ClaimBatchSize:                DefaultClaimBatchSize,
			MaxIdleTime:                   DefaultMaxIdleTime,
			CheckConsumersInterval:        DefaultCheckConsumersInterval,
			ConsumerTimeout:               DefaultConsumerTimeout,
			OldestId:                      DefaultOldestId,
			FanOutOldestId:                DefaultFanOutOldestId,
			DisableIndefiniteInitialBlock: DefaultDisableIndefiniteInitialBlock,
		},
	}

	for _, opt := range opts {
		if err := opt(s); err != nil {
			return nil, err
		}
	}

	subscriber, err := redisstream.NewSubscriber(s.config, s.logger)
	if err != nil {
		return nil, err
	}

	return subscriber, nil
}
