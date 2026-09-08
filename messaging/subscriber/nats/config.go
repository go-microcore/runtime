package nats // import "go.microcore.dev/runtime/messaging/subscriber/nats

import (
	"time"

	_ "go.microcore.dev/runtime"
)

const (
	DefaultSubscribersCount = 1
	DefaultAckWaitTimeout   = 30 * time.Second
	DefaultCloseTimeout     = 30 * time.Second
	DefaultSubscribeTimeout = 5 * time.Second
)
