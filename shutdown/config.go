package shutdown // import "go.microcore.dev/runtime/shutdown"

import (
	"os"
	"syscall"
	"time"

	_ "go.microcore.dev/runtime"
)

const (
	pkg = "runtime/shutdown"

	defaultShutdownTimeout = 60 * time.Second
)

var (
	signals = []os.Signal{
		syscall.SIGINT,
		syscall.SIGTERM,
		syscall.SIGQUIT,
	}
)
