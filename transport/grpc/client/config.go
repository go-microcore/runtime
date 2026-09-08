package client // import "go.microcore.dev/runtime/transport/grpc/client"

import (
	"time"

	_ "go.microcore.dev/runtime"
)

const (
	pkg = "runtime/transport/grpc/client"

	DefaultShutdownTimeout = 10 * time.Second
	DefaultShutdownHandler = true
)
