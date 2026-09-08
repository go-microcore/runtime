package redis // import "go.microcore.dev/runtime/messaging/publisher/redis

import (
	"github.com/redis/go-redis/v9"
	_ "go.microcore.dev/runtime"
)

type Option func(*publisher) error

func WithClient(c redis.UniversalClient) Option {
	return func(s *publisher) error {
		s.config.Client = c
		return nil
	}
}

func WithMaxlens(m map[string]int64) Option {
	return func(s *publisher) error {
		s.config.Maxlens = m
		return nil
	}
}

func WithDefaultMaxlen(m int64) Option {
	return func(s *publisher) error {
		s.config.DefaultMaxlen = m
		return nil
	}
}
