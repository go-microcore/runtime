package http // import "go.microcore.dev/runtime/transport/http"

import (
	_ "go.microcore.dev/runtime"
	"go.microcore.dev/runtime/errors"
)

var (
	MapErrStatusCode = map[error]StatusCode{
		errors.ErrValidation:         StatusUnprocessableEntity,
		errors.ErrMalformed:          StatusBadRequest,
		errors.ErrUnauthenticated:    StatusUnauthorized,
		errors.ErrPermissionDenied:   StatusForbidden,
		errors.ErrNotFound:           StatusNotFound,
		errors.ErrAlreadyExists:      StatusConflict,
		errors.ErrConflict:           StatusConflict,
		errors.ErrFailedPrecondition: StatusPreconditionFailed,
		errors.ErrResourceExhausted:  StatusTooManyRequests,
		errors.ErrDeadlineExceeded:   StatusGatewayTimeout,
		errors.ErrCanceled:           StatusRequestTimeout,
		errors.ErrUnavailable:        StatusServiceUnavailable,
		errors.ErrAborted:            StatusConflict,
		errors.ErrInternal:           StatusInternalServerError,
	}

	MapStatusCodeErr = map[StatusCode]error{
		StatusUnprocessableEntity: errors.ErrValidation,
		StatusBadRequest:          errors.ErrMalformed,
		StatusUnauthorized:        errors.ErrUnauthenticated,
		StatusForbidden:           errors.ErrPermissionDenied,
		StatusNotFound:            errors.ErrNotFound,
		StatusConflict:            errors.ErrConflict,
		StatusPreconditionFailed:  errors.ErrFailedPrecondition,
		StatusTooManyRequests:     errors.ErrResourceExhausted,
		StatusGatewayTimeout:      errors.ErrDeadlineExceeded,
		StatusRequestTimeout:      errors.ErrCanceled,
		StatusServiceUnavailable:  errors.ErrUnavailable,
		StatusInternalServerError: errors.ErrInternal,
	}
)
