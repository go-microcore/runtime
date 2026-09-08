package messaging // import "go.microcore.dev/runtime/messaging"

import (
	"context"
	"errors"
	"log/slog"
	"runtime/debug"
	"time"

	_ "go.microcore.dev/runtime"
	rerrors "go.microcore.dev/runtime/errors"
)

func RecoveryMiddleware(
	ctx context.Context,
	descriptor Descriptor,
	headers *Headers,
	msg any,
	handler HandleFn,
) error {
	defer func() {
		if r := recover(); r != nil {
			logger.Error(
				"panic recovered",
				slog.Any("namespace", descriptor.Namespace),
				slog.Any("resource", descriptor.Resource),
				slog.Any("action", descriptor.Action),
				slog.Any("panic", r),
				slog.String("stack", string(debug.Stack())),
			)
		}
	}()

	return handler(ctx, msg)
}

func LoggingMiddleware(
	ctx context.Context,
	descriptor Descriptor,
	headers *Headers,
	msg any,
	handler HandleFn,
) error {
	start := time.Now()
	err := handler(ctx, msg)

	logger.InfoContext(
		ctx,
		"handle",
		slog.Any("namespace", descriptor.Namespace),
		slog.Any("resource", descriptor.Resource),
		slog.Any("action", descriptor.Action),
		slog.Int("messaging_code", int(messagingCode(err))),
		slog.Duration("duration", time.Since(start)),
		slog.String("error", errMess(err)),
	)

	return err
}

func ErrorsMiddleware(
	ctx context.Context,
	descriptor Descriptor,
	headers *Headers,
	msg any,
	handler HandleFn,
) error {
	err := handler(ctx, msg)
	if err == nil {
		return nil
	}

	var e rerrors.Error
	if errors.As(err, &e) {
		switch e.Type {
		case rerrors.ErrUnavailable,
			rerrors.ErrInternal,
			rerrors.ErrResourceExhausted,
			rerrors.ErrDeadlineExceeded,
			rerrors.ErrCanceled,
			rerrors.ErrAborted:
			logger.ErrorContext(
				ctx,
				e.Type.Error(),
				slog.Any("error", err),
			)
		}

		return e
	}

	logger.ErrorContext(
		ctx,
		"unknown error",
		slog.Any("error", err),
	)

	return defaultError
}

func messagingCode(err error) StatusCode {
	if err == nil {
		return StatusOK
	}

	var e rerrors.Error
	if errors.As(err, &e) {
		if status, ok := MapErrStatusCode[e.Type]; ok {
			return status
		}
	}

	return StatusInternalError
}

func errMess(err error) string {
	if err == nil {
		return "none"
	}
	return err.Error()
}
