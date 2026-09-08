package router // import "go.microcore.dev/runtime/transport/http/server/router"

import (
	"log/slog"

	_ "go.microcore.dev/runtime"
	"go.microcore.dev/runtime/log"

	"github.com/fasthttp/router"
)

var logger = log.New(pkg)

func New(opts ...Option) *router.Router {
	router := router.New()

	router.SaveMatchedRoutePath = DefaultRouterSaveMatchedRoutePath
	router.RedirectTrailingSlash = DefaultRouterRedirectTrailingSlash
	router.RedirectFixedPath = DefaultRouterRedirectFixedPath
	router.HandleMethodNotAllowed = DefaultRouterHandleMethodNotAllowed
	router.HandleOPTIONS = DefaultRouterHandleOPTIONS
	router.GlobalOPTIONS = defaultRouterGlobalOPTIONS
	router.NotFound = defaultRouterNotFound
	router.MethodNotAllowed = defaultRouterMethodNotAllowed
	router.PanicHandler = defaultRouterPanicHandler

	for _, opt := range opts {
		opt(router)
	}

	logger.Debug(
		"router created",
		slog.Bool("save_matched_route_path", router.SaveMatchedRoutePath),
		slog.Bool("redirect_trailing_slash", router.RedirectTrailingSlash),
		slog.Bool("redirect_fixed_path", router.RedirectFixedPath),
		slog.Bool("handle_method_not_allowed", router.HandleMethodNotAllowed),
		slog.Bool("handle_options", router.HandleOPTIONS),
	)

	return router
}
