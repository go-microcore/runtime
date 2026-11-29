package server // import "go.microcore.dev/runtime/transport/grpc/server"

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"runtime/debug"
	"sync/atomic"
	"time"

	"github.com/mssola/useragent"
	_ "go.microcore.dev/runtime"
	rerrors "go.microcore.dev/runtime/errors"
	"go.microcore.dev/runtime/telemetry"
	grpctransport "go.microcore.dev/runtime/transport/grpc"
	"go.opentelemetry.io/otel/attribute"
	otelcodes "go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/peer"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
)

const (
	defaultDomain = "microcore.dev"
)

type (
	// ServerStreamWithContext wraps a gRPC stream with a custom context.
	ServerStreamWithContext struct {
		grpc.ServerStream
		Ctx context.Context //nolint:containedctx // context is required to override ServerStream.Context
	}

	serverStreamWithLogger struct {
		grpc.ServerStream
		logger    *slog.Logger
		recvCount atomic.Int64
		sendCount atomic.Int64
		recvBytes atomic.Int64
		sendBytes atomic.Int64
	}

	serverStreamWithTelemetry struct {
		grpc.ServerStream
		span trace.Span
	}

	domainKey struct{}

	ClientInfo struct {
		IP             string
		Country        string
		Region         string
		City           string
		UserAgent      string
		OsFullName     string
		OsName         string
		OsVersion      string
		Platform       string
		Model          string
		BrowserName    string
		BrowserVersion string
		EngineName     string
		EngineVersion  string
	}

	clientInfoContextKey struct{}
)

func (s *serverStreamWithTelemetry) RecvMsg(m any) error {
	start := time.Now()
	err := s.ServerStream.RecvMsg(m)

	if err == nil {
		s.span.AddEvent("recv message", trace.WithAttributes(
			attribute.Int("size", protoSize(m)),
			attribute.Float64("duration", time.Since(start).Seconds()),
		))
	}

	return err
}

func (s *serverStreamWithTelemetry) SendMsg(m any) error {
	start := time.Now()
	err := s.ServerStream.SendMsg(m)

	if err == nil {
		s.span.AddEvent("send message", trace.WithAttributes(
			attribute.Int("size", protoSize(m)),
			attribute.Float64("duration", time.Since(start).Seconds()),
		))
	}

	return err
}

func (w *ServerStreamWithContext) Context() context.Context {
	return w.Ctx
}

func (w *serverStreamWithLogger) RecvMsg(m any) error {
	start := time.Now()
	size := 0

	err := w.ServerStream.RecvMsg(m)
	if err == nil {
		size = protoSize(m)
		w.recvCount.Add(1)
		w.recvBytes.Add(int64(size))
	}

	if w.logger.Enabled(w.Context(), slog.LevelDebug) {
		w.logger.DebugContext(
			w.Context(),
			"recv stream msg",
			slog.String("type", fmt.Sprintf("%T", m)),
			slog.Duration("duration", time.Since(start)),
			slog.Int("size", size),
			slog.String("error", errMess(err)),
		)
	}

	return err
}

func (w *serverStreamWithLogger) SendMsg(m any) error {
	start := time.Now()
	size := protoSize(m)

	err := w.ServerStream.SendMsg(m)
	if err == nil {
		w.sendCount.Add(1)
		w.sendBytes.Add(int64(size))
	}

	if w.logger.Enabled(w.Context(), slog.LevelDebug) {
		w.logger.DebugContext(
			w.Context(),
			"send stream msg",
			slog.String("type", fmt.Sprintf("%T", m)),
			slog.Duration("duration", time.Since(start)),
			slog.Int("size", size),
			slog.String("error", errMess(err)),
		)
	}

	return err
}

// Unary

func UnaryRecoveryInterceptor(
	ctx context.Context,
	req any,
	info *grpc.UnaryServerInfo,
	handler grpc.UnaryHandler,
) (_ any, err error) {
	defer func() {
		if r := recover(); r != nil {
			logger.Error(
				"unary panic recovered",
				slog.String("method", info.FullMethod),
				slog.Any("panic", r),
				slog.String("stack", string(debug.Stack())),
			)

			err = status.Error(
				codes.Internal,
				"internal server error",
			)
		}
	}()

	return handler(ctx, req)
}

func UnaryDomainInterceptor(domain string) grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req any,
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (any, error) {
		return handler(
			setDomain(ctx, domain),
			req,
		)
	}
}

func UnaryTelemetryInterceptor(telemetry telemetry.Manager) grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req any,
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (any, error) {
		if telemetry == nil {
			return handler(ctx, req)
		}

		md, _ := metadata.FromIncomingContext(ctx)
		ctx = telemetry.GetPropagator().Extract(
			ctx,
			grpctransport.MetadataCarrier{
				Md: md,
			},
		)

		ctx, span := telemetry.GetTracer().Start(ctx, "incoming grpc.unary")
		defer span.End()

		defer recoverTelemetryPanic(span)

		if err := grpc.SetHeader(
			ctx,
			metadata.Pairs(
				"x-trace-id",
				span.SpanContext().TraceID().String(),
			),
		); err != nil {
			logger.ErrorContext(
				ctx,
				"failed to set trace id header",
				slog.Any("error", err),
			)
		}

		resp, err := handler(ctx, req)

		span.SetAttributes(
			attribute.String("method", info.FullMethod),
			attribute.Int("grpc_code", int(grpcCode(err))),
			attribute.String("addr", peerAddr(ctx)),
			attribute.Int("req_size", protoSize(req)),
			attribute.Int("res_size", protoSize(resp)),
		)

		if err != nil {
			span.RecordError(err)
			span.SetStatus(otelcodes.Error, err.Error())
		} else {
			span.SetStatus(otelcodes.Ok, "")
		}

		return resp, err
	}
}

func UnaryLoggingInterceptor(
	ctx context.Context,
	req any,
	info *grpc.UnaryServerInfo,
	handler grpc.UnaryHandler,
) (any, error) {
	start := time.Now()
	resp, err := handler(ctx, req)

	logger.InfoContext(
		ctx,
		"request",
		slog.String("method", info.FullMethod),
		slog.Int("grpc_code", int(grpcCode(err))),
		slog.Duration("duration", time.Since(start)),
		slog.String("addr", peerAddr(ctx)),
		slog.Int("req_size", protoSize(req)),
		slog.Int("res_size", protoSize(resp)),
		slog.String("error", errMess(err)),
	)

	return resp, err
}

func UnaryErrorsInterceptor(
	ctx context.Context,
	req any,
	info *grpc.UnaryServerInfo,
	handler grpc.UnaryHandler,
) (any, error) {
	resp, err := handler(ctx, req)
	return resp, statusError(ctx, err)
}

func UnaryClientInfoInterceptor(
	ctx context.Context,
	req any,
	info *grpc.UnaryServerInfo,
	handler grpc.UnaryHandler,
) (_ any, err error) {
	md, _ := metadata.FromIncomingContext(ctx)
	clientInfo := &ClientInfo{}

	// IP

	ip := peerAddr(ctx)

	if v := md.Get("x-client-ip"); len(v) > 0 {
		ip = v[0]
	}

	if host, _, err := net.SplitHostPort(ip); err == nil {
		ip = host
	}

	clientInfo.IP = ip

	// Country

	if v := md.Get("country"); len(v) > 0 {
		clientInfo.Country = v[0]
	}

	// Region

	if v := md.Get("region"); len(v) > 0 {
		clientInfo.Region = v[0]
	}

	// City

	if v := md.Get("city"); len(v) > 0 {
		clientInfo.City = v[0]
	}

	// UserAgent

	if v := md.Get("user-agent"); len(v) > 0 {
		clientInfo.UserAgent = v[0]
	}

	if clientInfo.UserAgent != "" {
		ua := useragent.New(clientInfo.UserAgent)
		browserName, browserVersion := ua.Browser()
		engineName, engineVersion := ua.Engine()
		osInfo := ua.OSInfo()

		clientInfo.OsFullName = osInfo.FullName
		clientInfo.OsName = osInfo.Name
		clientInfo.OsVersion = osInfo.Version
		clientInfo.Platform = ua.Platform()
		clientInfo.Model = ua.Model()
		clientInfo.BrowserName = browserName
		clientInfo.BrowserVersion = browserVersion
		clientInfo.EngineName = engineName
		clientInfo.EngineVersion = engineVersion
	}

	ctx = context.WithValue(
		ctx,
		clientInfoContextKey{},
		clientInfo,
	)

	return handler(ctx, req)
}

// Stream

func StreamRecoveryInterceptor(
	srv any,
	ss grpc.ServerStream,
	info *grpc.StreamServerInfo,
	handler grpc.StreamHandler,
) (err error) {
	defer func() {
		if r := recover(); r != nil {
			logger.Error(
				"stream panic recovered",
				slog.String("method", info.FullMethod),
				slog.Any("panic", r),
				slog.String("stack", string(debug.Stack())),
			)

			err = status.Error(
				codes.Internal,
				"internal server error",
			)
		}
	}()

	return handler(srv, ss)
}

func StreamContextInterceptor(
	srv any,
	ss grpc.ServerStream,
	info *grpc.StreamServerInfo,
	handler grpc.StreamHandler,
) error {
	if _, ok := ss.(*ServerStreamWithContext); ok {
		return handler(srv, ss)
	}
	return handler(
		srv,
		&ServerStreamWithContext{
			ServerStream: ss,
			Ctx:          ss.Context(),
		},
	)
}

func StreamDomainInterceptor(domain string) grpc.StreamServerInterceptor {
	return func(
		srv any,
		ss grpc.ServerStream,
		info *grpc.StreamServerInfo,
		handler grpc.StreamHandler,
	) error {
		return handler(
			srv,
			setStreamContext(
				ss,
				setDomain(ss.Context(), domain),
			),
		)
	}
}

func StreamTelemetryInterceptor(telemetry telemetry.Manager) grpc.StreamServerInterceptor {
	return func(
		srv any,
		ss grpc.ServerStream,
		info *grpc.StreamServerInfo,
		handler grpc.StreamHandler,
	) error {
		if telemetry == nil {
			return handler(srv, ss)
		}

		md, _ := metadata.FromIncomingContext(ss.Context())

		ctx := telemetry.GetPropagator().Extract(
			ss.Context(),
			grpctransport.MetadataCarrier{
				Md: md,
			},
		)

		ctx, span := telemetry.GetTracer().Start(ctx, "incoming grpc.stream")
		defer span.End()

		defer recoverTelemetryPanic(span)

		if err := grpc.SetHeader(
			ctx,
			metadata.Pairs(
				"x-trace-id",
				span.SpanContext().TraceID().String(),
			),
		); err != nil {
			logger.ErrorContext(
				ctx,
				"failed to set trace id header",
				slog.Any("error", err),
			)
		}

		err := handler(
			srv,
			&serverStreamWithTelemetry{
				ServerStream: setStreamContext(ss, ctx),
				span:         span,
			},
		)

		span.SetAttributes(
			attribute.String("method", info.FullMethod),
			attribute.String("addr", peerAddr(ctx)),
			attribute.Int("grpc_code", int(grpcCode(err))),
		)

		if err != nil {
			span.RecordError(err)
			span.SetStatus(otelcodes.Error, err.Error())
		} else {
			span.SetStatus(otelcodes.Ok, "")
		}

		return err
	}
}

func StreamLoggingInterceptor(
	srv any,
	ss grpc.ServerStream,
	info *grpc.StreamServerInfo,
	handler grpc.StreamHandler,
) error {
	start := time.Now()

	stream := &serverStreamWithLogger{
		ServerStream: ss,
		logger: logger.With(
			slog.String("method", info.FullMethod),
			slog.String("addr", peerAddr(ss.Context())),
		),
	}

	err := handler(srv, stream)

	stream.logger.InfoContext(
		ss.Context(),
		"stream",
		slog.Int("grpc_code", int(grpcCode(err))),
		slog.Duration("duration", time.Since(start)),
		slog.Int64("recv_count", stream.recvCount.Load()),
		slog.Int64("send_count", stream.sendCount.Load()),
		slog.Int64("recv_bytes", stream.recvBytes.Load()),
		slog.Int64("send_bytes", stream.sendBytes.Load()),
		slog.String("error", errMess(err)),
	)

	return err
}

func StreamErrorsInterceptor(
	srv any,
	ss grpc.ServerStream,
	info *grpc.StreamServerInfo,
	handler grpc.StreamHandler,
) error {
	return statusError(
		ss.Context(),
		handler(srv, ss),
	)
}

// Helpers

func statusError(ctx context.Context, err error) error {
	if err == nil {
		return nil
	}
	if st, ok := status.FromError(err); ok {
		return filterStatusError(ctx, st)
	}
	var e rerrors.Error
	if errors.As(err, &e) {
		return filterStatusError(ctx, mapError(ctx, e))
	}
	logger.ErrorContext(
		ctx,
		"unknown error",
		slog.Any("error", err),
	)
	return mapError(ctx, defaultResponseError).Err()
}

func mapError(ctx context.Context, err rerrors.Error) *status.Status {
	status, _ := status.New(
		grpctransport.MapErrStatusCode[err.Type],
		err.Error(),
	).WithDetails(
		&errdetails.ErrorInfo{
			Reason: err.GetCode(),
			Domain: getDomain(ctx),
		},
	)
	return status
}

func filterStatusError(ctx context.Context, s *status.Status) error {
	switch s.Code() {
	case codes.Internal,
		codes.Unavailable,
		codes.DataLoss,
		codes.DeadlineExceeded,
		codes.Aborted,
		codes.ResourceExhausted:
		e := grpctransport.MapStatusCodeErr[s.Code()].Error()
		logger.ErrorContext(
			ctx,
			e,
			slog.Any("error", s.Err()),
		)
		return status.New(
			s.Code(),
			e,
		).Err()
	default:
		return s.Err()
	}
}

func peerAddr(ctx context.Context) string {
	p, ok := peer.FromContext(ctx)
	if !ok || p == nil || p.Addr == nil {
		return "unknown"
	}
	return p.Addr.String()
}

func grpcCode(err error) codes.Code {
	if err == nil {
		return codes.OK
	}
	if st, ok := status.FromError(err); ok {
		return st.Code()
	}
	return codes.Internal
}

func protoSize(msg any) int {
	m, ok := msg.(proto.Message)
	if !ok {
		return 0
	}
	return proto.Size(m)
}

func errMess(err error) string {
	if err == nil {
		return "none"
	}
	if st, ok := status.FromError(err); ok {
		return st.Message()
	}
	return err.Error()
}

func setDomain(ctx context.Context, domain string) context.Context {
	return context.WithValue(ctx, domainKey{}, domain)
}

func getDomain(ctx context.Context) string {
	domain, ok := ctx.Value(domainKey{}).(string)
	if !ok {
		domain = defaultDomain
	}
	return domain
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

func setStreamContext(
	ss grpc.ServerStream,
	ctx context.Context,
) grpc.ServerStream {
	stream, ok := ss.(*ServerStreamWithContext)
	if !ok {
		panic("stream context interceptor must be first in chain")
	}
	stream.Ctx = ctx
	return stream
}

func GetClientInfo(
	ctx context.Context,
) (*ClientInfo, bool) {
	data, ok := ctx.Value(clientInfoContextKey{}).(*ClientInfo)
	return data, ok
}
