package redis // import "go.microcore.dev/runtime/messaging/subscriber/redis

import (
	"github.com/redis/go-redis/v9"
	_ "go.microcore.dev/runtime"
)

type Option func(*subscriber) error

func WithClient(c redis.UniversalClient) Option {
	return func(s *subscriber) error {
		s.config.Client = c
		return nil
	}
}
