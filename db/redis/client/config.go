package client // import "go.microcore.dev/runtime/db/redis/client"

import (
	_ "go.microcore.dev/runtime"
)

const (
	pkg = "runtime/db/redis/client"

	defaultNetwork    = "tcp"
	defaultAddr       = "localhost:6379"
	defaultClientName = "microcore"
	defaultDb         = 0
)
