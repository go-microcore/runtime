package redis // import "go.microcore.dev/runtime/messaging/subscriber/redis

import (
	"time"

	"github.com/ThreeDotsLabs/watermill-redisstream/pkg/redisstream"
	"github.com/redis/go-redis/v9"
	_ "go.microcore.dev/runtime"
)

type Option func(*subscriber) error

func WithClient(v redis.UniversalClient) Option {
	return func(s *subscriber) error {
		s.config.Client = v
		return nil
	}
}

func WithUnmarshaller(v redisstream.Unmarshaller) Option {
	return func(s *subscriber) error {
		s.config.Unmarshaller = v
		return nil
	}
}

func WithNackResendSleep(v time.Duration) Option {
	return func(s *subscriber) error {
		s.config.NackResendSleep = v
		return nil
	}
}

func WithBlockTime(v time.Duration) Option {
	return func(s *subscriber) error {
		s.config.BlockTime = v
		return nil
	}
}

func WithClaimInterval(v time.Duration) Option {
	return func(s *subscriber) error {
		s.config.ClaimInterval = v
		return nil
	}
}

func WithClaimBatchSize(v int64) Option {
	return func(s *subscriber) error {
		s.config.ClaimBatchSize = v
		return nil
	}
}

func WithMaxIdleTime(v time.Duration) Option {
	return func(s *subscriber) error {
		s.config.MaxIdleTime = v
		return nil
	}
}

func WithCheckConsumersInterval(v time.Duration) Option {
	return func(s *subscriber) error {
		s.config.CheckConsumersInterval = v
		return nil
	}
}

func WithConsumerTimeout(v time.Duration) Option {
	return func(s *subscriber) error {
		s.config.ConsumerTimeout = v
		return nil
	}
}

func WithOldestId(v string) Option {
	return func(s *subscriber) error {
		s.config.OldestId = v
		return nil
	}
}

func WithFanOutOldestId(v string) Option {
	return func(s *subscriber) error {
		s.config.FanOutOldestId = v
		return nil
	}
}

func WithDisableIndefiniteInitialBlock(v bool) Option {
	return func(s *subscriber) error {
		s.config.DisableIndefiniteInitialBlock = v
		return nil
	}
}
