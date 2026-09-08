package messaging // import "go.microcore.dev/runtime/messaging

import (
	"context"
	"fmt"
	"slices"

	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/vmihailenco/msgpack/v5"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
)

type (
	Router interface {
		Channel() string
		WithMiddlewares(middlewares ...Middleware) *router
		RegisterHandler(opts ...HandlerOption) error
		handle(ctx context.Context, message *message.Message)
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
		headers *Headers,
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

	handler := r.handlers[env.Descriptor]
	if handler == nil {
		message.Nack()
		return
	}

	body := handler.messageType.New().Interface()

	if err := proto.Unmarshal(env.Body, body); err != nil {
		message.Nack()
		return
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

	if err := h(ctx, body); err != nil {
		// Asynchronous message processing is at-most-once. Failed messages are logged
		// and acknowledged. Retry and Dead Letter Queue support will be added in a
		// future release.
		message.Ack()
	}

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
