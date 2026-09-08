package server // import "go.microcore.dev/runtime/transport/grpc/server"

import (
	"time"

	_ "go.microcore.dev/runtime"
	"go.microcore.dev/runtime/errors"
)

const (
	pkg = "runtime/transport/grpc/server"

	DefaultShutdownTimeout = 10 * time.Second
	DefaultShutdownHandler = true
)

var (
	defaultResponseError = errors.New(
		errors.ErrInternal,
		"unknown error",
		"UNKNOWN_ERROR",
	)
)
