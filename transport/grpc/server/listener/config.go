package listener // import "go.microcore.dev/runtime/transport/grpc/server/listener"

import (
	_ "go.microcore.dev/runtime"
)

const (
	pkg = "runtime/transport/grpc/server/listener"

	DefaultListenerNetwork  = "tcp4"
	DefaultListenerHostname = ""
	DefaultListenerPort     = "8080"
)
