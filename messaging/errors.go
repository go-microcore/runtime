package messaging // import "go.microcore.dev/runtime/messaging"

import (
	_ "go.microcore.dev/runtime"
	"go.microcore.dev/runtime/errors"
)

var (
	MapErrStatusCode = map[error]StatusCode{
		errors.ErrValidation:         StatusInvalidArgument,
		errors.ErrMalformed:          StatusMalformed,
		errors.ErrUnauthenticated:    StatusUnauthenticated,
		errors.ErrPermissionDenied:   StatusPermissionDenied,
		errors.ErrNotFound:           StatusNotFound,
		errors.ErrAlreadyExists:      StatusAlreadyExists,
		errors.ErrConflict:           StatusConflict,
		errors.ErrFailedPrecondition: StatusFailedPrecondition,
		errors.ErrResourceExhausted:  StatusResourceExhausted,
		errors.ErrDeadlineExceeded:   StatusDeadlineExceeded,
		errors.ErrCanceled:           StatusCanceled,
		errors.ErrUnavailable:        StatusUnavailable,
		errors.ErrAborted:            StatusAborted,
		errors.ErrInternal:           StatusInternalError,
	}
)
