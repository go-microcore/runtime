package log // import "go.microcore.dev/runtime/log"

import (
	"log/slog"
	"os"
	"time"

	"github.com/lmittmann/tint"
	_ "go.microcore.dev/runtime"
)

const (
	DefaultLogLevel = slog.LevelInfo
	DefaultFormat   = FormatPretty
)

var (
	DefaultWriter            = os.Stderr
	DefaultTimeFormat        = time.StampMilli
	DefaultPrettyReplaceAttr = func(groups []string, a slog.Attr) slog.Attr {
		if a.Key == "pkg" {
			return tint.Attr(243, a)
		}
		if a.Key == "http_status" {
			code := a.Value.Int64()
			switch {
			case code >= 200 && code < 300:
				return tint.Attr(2, a) // 2xx
			case code >= 400 && code < 500:
				return tint.Attr(3, a) // 4xx
			case code >= 500 && code < 600:
				return tint.Attr(1, a) // 5xx
			}
		}
		if a.Key == "grpc_code" {
			code := a.Value.Int64()

			switch {
			// OK
			case code == 0:
				return tint.Attr(2, a)

			// client-side errors
			case code == 3 || // INVALID_ARGUMENT
				code == 5 || // NOT_FOUND
				code == 6 || // ALREADY_EXISTS
				code == 7 || // PERMISSION_DENIED
				code == 9 || // FAILED_PRECONDITION
				code == 11 || // OUT_OF_RANGE
				code == 16: // UNAUTHENTICATED
				return tint.Attr(3, a)

			// infra / transient / retryable
			case code == 4 || // DEADLINE_EXCEEDED
				code == 8 || // RESOURCE_EXHAUSTED
				code == 10 || // ABORTED
				code == 14: // UNAVAILABLE
				return tint.Attr(3, a)

			// server-side errors
			case code == 1 || // CANCELLED
				code == 2 || // UNKNOWN
				code == 12 || // UNIMPLEMENTED
				code == 13 || // INTERNAL
				code == 15: // DATA_LOSS
				return tint.Attr(1, a)
			}
		}
		if a.Key == "messaging_code" {
			code := a.Value.Int64()

			switch {
			// OK
			case code == 0:
				return tint.Attr(2, a)

			// client-side errors
			case code == 1 ||
				code == 2 ||
				code == 3 ||
				code == 4 ||
				code == 5 ||
				code == 6 ||
				code == 7 ||
				code == 8:
				return tint.Attr(3, a)

			// infra / transient / retryable
			case code == 9 ||
				code == 10 ||
				code == 12 ||
				code == 13:
				return tint.Attr(3, a)

			// server-side errors
			case code == 11 ||
				code == 14:
				return tint.Attr(1, a)
			}

		}
		return a
	}
)
