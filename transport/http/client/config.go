package client // import "go.microcore.dev/runtime/transport/http/client"

import (
	"context"

	_ "go.microcore.dev/runtime"
	"go.microcore.dev/runtime/errors"
	"go.microcore.dev/runtime/transport/http"
)

const (
	pkg = "runtime/transport/http/client"

	DefaultRequestMethod = http.MethodGet
)

var (
	defaultRequestContext = context.Background()
	defaultResponseErr    = errors.ErrInternal
	defaultResponseCode   = "UNKNOWN_ERROR"
)
