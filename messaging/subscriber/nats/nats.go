package nats // import "go.microcore.dev/runtime/messaging/subscriber/nats

import (
	"github.com/ThreeDotsLabs/watermill"
	"github.com/ThreeDotsLabs/watermill-nats/v2/pkg/nats"
	"github.com/ThreeDotsLabs/watermill/message"
	natsgo "github.com/nats-io/nats.go"
	_ "go.microcore.dev/runtime"
)

type (
	subscriber struct {
		config nats.SubscriberConfig
		logger watermill.LoggerAdapter
	}
)

func New(group string, opts ...Option) (message.Subscriber, error) {
	p := &subscriber{
		config: nats.SubscriberConfig{
			QueueGroupPrefix: group,
			SubscribersCount: DefaultSubscribersCount,
			AckWaitTimeout:   DefaultAckWaitTimeout,
			CloseTimeout:     DefaultCloseTimeout,
			SubscribeTimeout: DefaultSubscribeTimeout,
			Unmarshaler:      nats.GobMarshaler{},
			JetStream: nats.JetStreamConfig{
				Disabled:      false,
				AutoProvision: false,
				SubscribeOptions: []natsgo.SubOpt{
					natsgo.AckExplicit(),
					natsgo.DeliverAll(),
				},
				AckAsync:      false,
				DurablePrefix: group,
			},
		},
	}

	for _, opt := range opts {
		if err := opt(p); err != nil {
			return nil, err
		}
	}

	subscriber, err := nats.NewSubscriber(p.config, p.logger)
	if err != nil {
		return nil, err
	}

	return subscriber, nil
}
