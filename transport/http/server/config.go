package server // import "go.microcore.dev/runtime/transport/http/server"

import (
	"time"

	"github.com/valyala/fasthttp"
	_ "go.microcore.dev/runtime"
	"go.microcore.dev/runtime/errors"
	"go.microcore.dev/runtime/transport/http"
)

const (
	pkg = "runtime/transport/http/server"

	DefaultRouteMethod = http.MethodGet
	DefaultRoutePath   = "/"

	DefaultCorsOrigin  = "*"
	DefaultCorsMethods = "*"
	DefaultCorsHeaders = "*"

	DefaultShutdownTimeout = 10 * time.Second
	DefaultShutdownHandler = true
)

var (
	defaultResponseErr  = errors.ErrInternal
	defaultResponseCode = "INTERNAL_SERVER_ERROR"
)

func defaultRouteHandler(c *RequestContext) {
	c.Response.SetStatusCode(fasthttp.StatusOK)
	c.Response.SetBodyString(fasthttp.StatusMessage(fasthttp.StatusOK))
}
