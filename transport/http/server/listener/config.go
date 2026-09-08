package listener // import "go.microcore.dev/runtime/transport/http/server/listener"

import (
	_ "go.microcore.dev/runtime"
)

const (
	pkg = "runtime/transport/http/server/listener"

	DefaultListenerNetwork  = "tcp4"
	DefaultListenerHostname = ""
	DefaultListenerPort     = "80"
)
