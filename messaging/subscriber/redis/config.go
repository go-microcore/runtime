package redis // import "go.microcore.dev/runtime/messaging/subscriber/redis

import (
	"time"

	_ "go.microcore.dev/runtime"
)

const (
	DefaultNackResendSleep               = 1 * time.Minute
	DefaultBlockTime                     = 5 * time.Second
	DefaultClaimInterval                 = 30 * time.Second
	DefaultClaimBatchSize                = 100
	DefaultMaxIdleTime                   = 2 * time.Minute
	DefaultCheckConsumersInterval        = 1 * time.Minute
	DefaultConsumerTimeout               = 5 * time.Minute
	DefaultOldestId                      = "0"
	DefaultFanOutOldestId                = "0"
	DefaultDisableIndefiniteInitialBlock = true
)
