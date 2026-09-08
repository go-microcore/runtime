package redis // import "go.microcore.dev/runtime/messaging/publisher/redis

import (
	"github.com/ThreeDotsLabs/watermill"
	"github.com/ThreeDotsLabs/watermill-redisstream/pkg/redisstream"
	"github.com/ThreeDotsLabs/watermill/message"
	_ "go.microcore.dev/runtime"
)

type (
	publisher struct {
		config redisstream.PublisherConfig
		logger watermill.LoggerAdapter
	}
)

func New(opts ...Option) (message.Publisher, error) {
	p := &publisher{
		config: redisstream.PublisherConfig{
			Marshaller: redisstream.DefaultMarshallerUnmarshaller{},
		},
	}

	for _, opt := range opts {
		if err := opt(p); err != nil {
			return nil, err
		}
	}

	publisher, err := redisstream.NewPublisher(p.config, p.logger)
	if err != nil {
		return nil, err
	}

	return publisher, nil
}
