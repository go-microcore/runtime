package grpc // import "go.microcore.dev/runtime/transport/grpc"

import (
	_ "go.microcore.dev/runtime"
	"go.microcore.dev/runtime/errors"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	unknownGRPCErrorReason = "UNKNOWN_ERROR"
)

var (
	MapErrStatusCode = map[error]codes.Code{
		errors.ErrValidation:         codes.InvalidArgument,
		errors.ErrMalformed:          codes.InvalidArgument,
		errors.ErrUnauthenticated:    codes.Unauthenticated,
		errors.ErrPermissionDenied:   codes.PermissionDenied,
		errors.ErrNotFound:           codes.NotFound,
		errors.ErrAlreadyExists:      codes.AlreadyExists,
		errors.ErrFailedPrecondition: codes.FailedPrecondition,
		errors.ErrResourceExhausted:  codes.ResourceExhausted,
		errors.ErrDeadlineExceeded:   codes.DeadlineExceeded,
		errors.ErrCanceled:           codes.Canceled,
		errors.ErrUnavailable:        codes.Unavailable,
		errors.ErrAborted:            codes.Aborted,
		errors.ErrInternal:           codes.Internal,
	}

	MapStatusCodeErr = map[codes.Code]error{
		codes.InvalidArgument:    errors.ErrValidation,
		codes.Unauthenticated:    errors.ErrUnauthenticated,
		codes.PermissionDenied:   errors.ErrPermissionDenied,
		codes.NotFound:           errors.ErrNotFound,
		codes.AlreadyExists:      errors.ErrAlreadyExists,
		codes.FailedPrecondition: errors.ErrFailedPrecondition,
		codes.ResourceExhausted:  errors.ErrResourceExhausted,
		codes.DeadlineExceeded:   errors.ErrDeadlineExceeded,
		codes.Canceled:           errors.ErrCanceled,
		codes.Unavailable:        errors.ErrUnavailable,
		codes.Aborted:            errors.ErrAborted,
		codes.Internal:           errors.ErrInternal,
	}
)

func ParseError(err error) error {
	if st, ok := status.FromError(err); ok {
		e, ok := MapStatusCodeErr[st.Code()]
		if !ok {
			e = errors.ErrInternal
		}
		for _, d := range st.Details() {
			info, ok := d.(*errdetails.ErrorInfo)
			if !ok {
				continue
			}
			return errors.New(e, st.Message(), info.Reason)
		}
		return errors.New(e, st.Message(), unknownGRPCErrorReason)
	}
	return err
}
