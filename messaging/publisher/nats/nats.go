package nats // import "go.microcore.dev/runtime/messaging/publisher/nats

import (
	"github.com/ThreeDotsLabs/watermill"
	"github.com/ThreeDotsLabs/watermill-nats/v2/pkg/nats"
	"github.com/ThreeDotsLabs/watermill/message"
	_ "go.microcore.dev/runtime"
)

type (
	publisher struct {
		config nats.PublisherConfig
		logger watermill.LoggerAdapter
	}
)

func New(opts ...Option) (message.Publisher, error) {
	p := &publisher{
		config: nats.PublisherConfig{
			Marshaler: nats.GobMarshaler{},
			JetStream: nats.JetStreamConfig{
				Disabled:      false,
				AutoProvision: false,
				TrackMsgID:    true,
			},
		},
	}

	for _, opt := range opts {
		if err := opt(p); err != nil {
			return nil, err
		}
	}

	publisher, err := nats.NewPublisher(p.config, p.logger)
	if err != nil {
		return nil, err
	}

	return publisher, nil
}
