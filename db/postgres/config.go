package postgres // import "go.microcore.dev/runtime/db/postgres"

import (
	"time"

	_ "go.microcore.dev/runtime"
)

const (
	pkg = "runtime/db/postgres"

	DefaultShutdownTimeout = 10 * time.Second
	DefaultShutdownHandler = true
)
