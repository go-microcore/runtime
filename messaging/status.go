package messaging // import "go.microcore.dev/runtime/messaging"

import (
	_ "go.microcore.dev/runtime"
)

// StatusCode represents an messaging status code.
type StatusCode int

const (
	StatusOK StatusCode = iota
	StatusInvalidArgument
	StatusMalformed
	StatusUnauthenticated
	StatusPermissionDenied
	StatusNotFound
	StatusAlreadyExists
	StatusConflict
	StatusFailedPrecondition
	StatusResourceExhausted
	StatusDeadlineExceeded
	StatusCanceled
	StatusUnavailable
	StatusAborted
	StatusInternalError
)
