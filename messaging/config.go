package messaging // import "go.microcore.dev/runtime/messaging"

import (
	"time"

	_ "go.microcore.dev/runtime"
	"go.microcore.dev/runtime/errors"
)

const (
	pkg = "runtime/messaging"

	DefaultShutdownTimeout = 10 * time.Second
	DefaultShutdownHandler = true
)

var (
	defaultError = errors.New(
		errors.ErrInternal,
		"unknown error",
		"UNKNOWN_ERROR",
	)
)
