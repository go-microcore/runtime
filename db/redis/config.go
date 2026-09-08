package redis // import "go.microcore.dev/runtime/db/redis"

import (
	"time"

	_ "go.microcore.dev/runtime"
)

const (
	pkg = "runtime/db/redis"

	DefaultShutdownTimeout = 10 * time.Second
	DefaultShutdownHandler = true
)
