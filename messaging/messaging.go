package messaging // import "go.microcore.dev/runtime/messaging

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"

	"github.com/ThreeDotsLabs/watermill"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/vmihailenco/msgpack/v5"
	_ "go.microcore.dev/runtime"
	"go.microcore.dev/runtime/log"
	"go.microcore.dev/runtime/shutdown"
	"go.microcore.dev/runtime/telemetry"
	"google.golang.org/protobuf/proto"
)

type (
	Manager interface {
		Subscribe(ctx context.Context, router ...Router) error
		Publish(ctx context.Context, service string, message Message) error
		RawPublish(ctx context.Context, service string, message RawMessage) error
		SetTelemetryManager(telemetry telemetry.Manager)
		GetShutdownTimeout() time.Duration
		GetShutdownHandler() bool
		Shutdown(ctx context.Context, code int) error
	}

	manager struct {
		subscriber      message.Subscriber
		publisher       message.Publisher
		telemetry       telemetry.Manager
		shutdownTimeout time.Duration
		shutdownHandler bool
		shuttingDown    atomic.Bool
		wg              sync.WaitGroup
	}

	envelope struct {
		Version    uint16     `msgpack:"v"`
		Descriptor Descriptor `msgpack:"d"`
		Headers    Headers    `msgpack:"h,omitempty"`
		Body       []byte     `msgpack:"b"`
	}

	Message struct {
		Descriptor Descriptor
		Headers    Headers
		Body       proto.Message
	}

	RawMessage struct {
		Descriptor Descriptor
		Headers    Headers
		Body       []byte
	}

	Descriptor struct {
		Namespace string `msgpack:"n"`
		Resource  string `msgpack:"r"`
		Action    string `msgpack:"a"`
	}
)

const (
	protocolVersion = 1
)

var (
	logger = log.New(pkg)
)

func New(opts ...Option) (Manager, error) {
	m := &manager{
		shutdownTimeout: DefaultShutdownTimeout,
		shutdownHandler: DefaultShutdownHandler,
	}

	for _, opt := range opts {
		if err := opt(m); err != nil {
			return nil, err
		}
	}

	if m.shutdownHandler {
		shutdown.AddHandler(m.Shutdown)
		logger.Debug("shutdown handler registered")
	}

	return m, nil
}

func (m *manager) Publish(ctx context.Context, service string, msg Message) error {
	if m.publisher == nil {
		return fmt.Errorf("publisher not defined")
	}

	if m.shuttingDown.Load() {
		return fmt.Errorf("shutting down")
	}

	if service == "" {
		return fmt.Errorf("service empty")
	}

	if msg.Descriptor.Namespace == "" {
		return fmt.Errorf("descriptor namesapce empty")
	}

	if msg.Descriptor.Resource == "" {
		return fmt.Errorf("descriptor resource empty")
	}

	if msg.Descriptor.Action == "" {
		return fmt.Errorf("descriptor action empty")
	}

	// Telemetry
	if m.telemetry != nil {
		m.telemetry.GetPropagator().Inject(
			ctx,
			HeadersCarrier{
				Headers: msg.Headers,
			},
		)
	}

	body, err := proto.Marshal(msg.Body)
	if err != nil {
		return err
	}

	payload, err := msgpack.Marshal(
		envelope{
			Version:    protocolVersion,
			Descriptor: msg.Descriptor,
			Headers:    msg.Headers,
			Body:       body,
		},
	)
	if err != nil {
		return err
	}

	if err := m.publisher.Publish(
		service,
		message.NewMessageWithContext(
			ctx,
			watermill.NewUUID(),
			payload,
		),
	); err != nil {
		return err
	}

	return nil
}

func (m *manager) RawPublish(ctx context.Context, service string, msg RawMessage) error {
	if m.publisher == nil {
		return fmt.Errorf("publisher not defined")
	}

	if m.shuttingDown.Load() {
		return fmt.Errorf("shutting down")
	}

	if service == "" {
		return fmt.Errorf("service empty")
	}

	if msg.Descriptor.Namespace == "" {
		return fmt.Errorf("descriptor namesapce empty")
	}

	if msg.Descriptor.Resource == "" {
		return fmt.Errorf("descriptor resource empty")
	}

	if msg.Descriptor.Action == "" {
		return fmt.Errorf("descriptor action empty")
	}

	// Telemetry
	if m.telemetry != nil {
		m.telemetry.GetPropagator().Inject(
			ctx,
			HeadersCarrier{
				Headers: msg.Headers,
			},
		)
	}

	payload, err := msgpack.Marshal(
		envelope{
			Version:    protocolVersion,
			Descriptor: msg.Descriptor,
			Headers:    msg.Headers,
			Body:       msg.Body,
		},
	)
	if err != nil {
		return err
	}

	if err := m.publisher.Publish(
		service,
		message.NewMessageWithContext(
			ctx,
			watermill.NewUUID(),
			payload,
		),
	); err != nil {
		return err
	}

	return nil
}

func (m *manager) Subscribe(ctx context.Context, router ...Router) error {
	if m.subscriber == nil {
		return fmt.Errorf("subscriber not defined")
	}

	for _, r := range router {
		messages, err := m.subscriber.Subscribe(ctx, r.Channel())
		if err != nil {
			return err
		}

		go func() {
			for {
				select {
				case <-ctx.Done():
					return
				case message, ok := <-messages:
					if !ok {
						return
					}
					m.wg.Go(func() {
						r.handle(ctx, message, m.telemetry)
					})
				}
			}
		}()
	}

	return nil
}

func (m *manager) SetTelemetryManager(telemetry telemetry.Manager) {
	m.telemetry = telemetry
}

func (m *manager) GetShutdownTimeout() time.Duration {
	return m.shutdownTimeout
}

func (m *manager) GetShutdownHandler() bool {
	return m.shutdownHandler
}

func (m *manager) Shutdown(
	ctx context.Context,
	code int,
) error {
	m.shuttingDown.Store(true)

	ctx, cancel := context.WithTimeout(ctx, m.shutdownTimeout)
	defer cancel()

	logger.Debug(
		"shutdown",
		slog.Int("code", code),
	)

	ch := make(chan error, 1)

	go func() {
		m.wg.Wait()
		var err error
		if m.subscriber != nil {
			err = errors.Join(err, m.subscriber.Close())
		}
		if m.publisher != nil {
			err = errors.Join(err, m.publisher.Close())
		}
		ch <- err
	}()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case err := <-ch:
		if err == nil {
			logger.Debug("messaging closed")
		}
		return err
	}
}
