package messaging // import "go.microcore.dev/runtime/messaging

import (
	"context"
	"fmt"
	"slices"

	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/vmihailenco/msgpack/v5"
	"go.microcore.dev/runtime/telemetry"
	"go.opentelemetry.io/otel/attribute"
	otelcodes "go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
)

type (
	Router interface {
		Channel() string
		WithMiddlewares(middlewares ...Middleware) *router
		RegisterHandler(opts ...HandlerOption) error
		handle(ctx context.Context, message *message.Message, telemetry telemetry.Manager)
	}

	router struct {
		channel     string
		handlers    map[Descriptor]*handler
		middlewares []Middleware
	}

	handler struct {
		messageType protoreflect.MessageType
		handle      HandleFn
		middlewares []Middleware
	}

	HandleFn func(ctx context.Context, msg any) error

	Middleware func(
		ctx context.Context,
		descriptor Descriptor,
		headers Headers,
		msg any,
		handler HandleFn,
	) error

	HandlerOption func(*handlerConfig) error

	handlerConfig struct {
		descriptor  *Descriptor
		handler     *handler
		middlewares []Middleware
	}
)

func NewRouter(channel string) (Router, error) {
	r := &router{
		channel:  channel,
		handlers: make(map[Descriptor]*handler),
	}

	return r, nil
}

func (r *router) Channel() string {
	return r.channel
}

func (r *router) WithMiddlewares(middlewares ...Middleware) *router {
	r.middlewares = slices.Concat(r.middlewares, middlewares)
	return r
}

func (r *router) RegisterHandler(opts ...HandlerOption) error {
	cfg := handlerConfig{}

	for _, opt := range opts {
		if err := opt(&cfg); err != nil {
			return err
		}
	}

	if cfg.descriptor == nil {
		return fmt.Errorf("descriptor not defined")
	}
	if cfg.handler == nil {
		return fmt.Errorf("handler not defined")
	}

	if _, ok := r.handlers[*cfg.descriptor]; ok {
		return fmt.Errorf("handler already registered")
	}

	cfg.handler.middlewares = cfg.middlewares

	r.handlers[*cfg.descriptor] = cfg.handler

	return nil
}

func (r *router) handle(
	ctx context.Context,
	message *message.Message,
	telemetry telemetry.Manager,
) {
	var env envelope

	if err := msgpack.Unmarshal(message.Payload, &env); err != nil {
		message.Nack()
		return
	}

	if env.Version != protocolVersion {
		message.Nack()
		return
	}

	handler, ok := r.handlers[env.Descriptor]
	if !ok {
		message.Ack()
		return
	}

	var body any

	if handler.messageType == nil {
		body = env.Body
	} else {
		body = handler.messageType.New().Interface()
		if err := proto.Unmarshal(env.Body, body.(proto.Message)); err != nil {
			message.Nack()
			return
		}
	}

	h := handler.handle
	middlewares := slices.Concat(handler.middlewares, r.middlewares)

	for _, mw := range slices.Backward(middlewares) {
		next := h
		h = func(ctx context.Context, msg any) error {
			return mw(
				ctx,
				env.Descriptor,
				env.Headers,
				msg,
				next,
			)
		}
	}

	if telemetry == nil {
		if err := h(ctx, body); err != nil {
			message.Nack()
			return
		}
		message.Ack()
		return
	}

	ctx = telemetry.GetPropagator().Extract(
		ctx,
		HeadersCarrier{
			Headers: env.Headers,
		},
	)

	ctx, span := telemetry.GetTracer().Start(ctx, "incoming message")
	defer span.End()

	defer recoverTelemetryPanic(span)

	err := h(ctx, body)

	span.SetAttributes(
		attribute.Int("version", int(env.Version)),
		attribute.String("service", r.Channel()),
		attribute.String("namespace", env.Descriptor.Namespace),
		attribute.String("resource", env.Descriptor.Resource),
		attribute.String("action", env.Descriptor.Action),
		attribute.Bool("result", err == nil),
	)

	if err != nil {
		span.RecordError(err)
		span.SetStatus(otelcodes.Error, err.Error())
		message.Nack()
		return
	}

	span.SetStatus(otelcodes.Ok, "")
	message.Ack()
}

// Options

func WithHandler[T proto.Message](fn func(context.Context, T) error) HandlerOption {
	return func(cfg *handlerConfig) error {
		if cfg.handler != nil {
			return fmt.Errorf("handler already defined")
		}

		var zero T

		cfg.handler = &handler{
			messageType: zero.ProtoReflect().Type(),
			handle: func(ctx context.Context, msg any) error {
				return fn(ctx, msg.(T))
			},
		}

		return nil
	}
}

func WithRawHandler(fn func(context.Context, []byte) error) HandlerOption {
	return func(cfg *handlerConfig) error {
		if cfg.handler != nil {
			return fmt.Errorf("handler already defined")
		}

		cfg.handler = &handler{
			messageType: nil,
			handle: func(ctx context.Context, msg any) error {
				payload, ok := msg.([]byte)
				if !ok {
					return fmt.Errorf("expected []byte, got %T", msg)
				}

				return fn(ctx, payload)
			},
		}

		return nil
	}
}

func WithDescriptor(descriptor Descriptor) HandlerOption {
	return func(cfg *handlerConfig) error {
		if cfg.descriptor != nil {
			return fmt.Errorf("descriptor already defined")
		}

		if descriptor.Namespace == "" {
			return fmt.Errorf("descriptor namespace empty")
		}

		if descriptor.Resource == "" {
			return fmt.Errorf("descriptor resource empty")
		}

		if descriptor.Action == "" {
			return fmt.Errorf("descriptor action empty")
		}

		cfg.descriptor = &descriptor

		return nil
	}
}

func WithMiddlewares(middlewares ...Middleware) HandlerOption {
	return func(cfg *handlerConfig) error {
		cfg.middlewares = append(cfg.middlewares, middlewares...)
		return nil
	}
}

func recoverTelemetryPanic(
	span trace.Span,
) {
	if rec := recover(); rec != nil {
		span.RecordError(fmt.Errorf("%v", rec))
		span.SetStatus(
			otelcodes.Error,
			"panic",
		)
		panic(rec)
	}
}
