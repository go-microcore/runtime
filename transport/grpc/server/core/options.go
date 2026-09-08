package core // import "go.microcore.dev/runtime/transport/grpc/server/core"

import (
	"time"

	_ "go.microcore.dev/runtime"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/encoding"
	"google.golang.org/grpc/keepalive"
	"google.golang.org/grpc/stats"
	"google.golang.org/grpc/tap"
)

type Option func(*[]grpc.ServerOption)

// WithSharedWriteBuffer allows reusing per-connection transport write buffer.
// If this option is set to true every connection will release the buffer after
// flushing the data on the wire.
//
// # Experimental
//
// Notice: This API is EXPERIMENTAL and may be changed or removed in a
// later release.
func WithSharedWriteBuffer(val bool) Option {
	return func(o *[]grpc.ServerOption) {
		*o = append(*o, grpc.SharedWriteBuffer(val))
	}
}

// WithWriteBufferSize determines how much data can be batched before doing a write
// on the wire. The default value for this buffer is 32KB. Zero or negative
// values will disable the write buffer such that each write will be on underlying
// connection. Note: A Send call may not directly translate to a write.
func WithWriteBufferSize(s int) Option {
	return func(o *[]grpc.ServerOption) {
		*o = append(*o, grpc.WriteBufferSize(s))
	}
}

// WithReadBufferSize lets you set the size of read buffer, this determines how much
// data can be read at most for one read syscall. The default value for this
// buffer is 32KB. Zero or negative values will disable read buffer for a
// connection so data framer can access the underlying conn directly.
func WithReadBufferSize(s int) Option {
	return func(o *[]grpc.ServerOption) {
		*o = append(*o, grpc.ReadBufferSize(s))
	}
}

// WithInitialWindowSize returns a ServerOption that sets window size for stream.
// The lower bound for window size is 64K and any value smaller than that will be ignored.
func WithInitialWindowSize(s int32) Option {
	return func(o *[]grpc.ServerOption) {
		*o = append(*o, grpc.InitialWindowSize(s))
	}
}

// WithInitialConnWindowSize returns a ServerOption that sets window size for a connection.
// The lower bound for window size is 64K and any value smaller than that will be ignored.
func WithInitialConnWindowSize(s int32) Option {
	return func(o *[]grpc.ServerOption) {
		*o = append(*o, grpc.InitialConnWindowSize(s))
	}
}

// WithStaticStreamWindowSize returns a ServerOption to set the initial stream
// window size to the value provided and disables dynamic flow control.
// The lower bound for window size is 64K and any value smaller than that
// will be ignored.
func WithStaticStreamWindowSize(s int32) Option {
	return func(o *[]grpc.ServerOption) {
		*o = append(*o, grpc.StaticStreamWindowSize(s))
	}
}

// WithStaticConnWindowSize returns a ServerOption to set the initial connection
// window size to the value provided and disables dynamic flow control.
// The lower bound for window size is 64K and any value smaller than that
// will be ignored.
func WithStaticConnWindowSize(s int32) Option {
	return func(o *[]grpc.ServerOption) {
		*o = append(*o, grpc.StaticConnWindowSize(s))
	}
}

// WithKeepaliveParams returns a ServerOption that sets keepalive and max-age parameters for the server.
func WithKeepaliveParams(kp keepalive.ServerParameters) Option {
	return func(o *[]grpc.ServerOption) {
		*o = append(*o, grpc.KeepaliveParams(kp))
	}
}

// WithKeepaliveEnforcementPolicy returns a ServerOption that sets keepalive enforcement policy for the server.
func WithKeepaliveEnforcementPolicy(kep keepalive.EnforcementPolicy) Option {
	return func(o *[]grpc.ServerOption) {
		*o = append(*o, grpc.KeepaliveEnforcementPolicy(kep))
	}
}

// WithForceServerCodec returns a ServerOption that sets a codec for message
// marshaling and unmarshaling.
//
// This will override any lookups by content-subtype for Codecs registered
// with RegisterCodec.
//
// See Content-Type on
// https://github.com/grpc/grpc/blob/master/doc/PROTOCOL-HTTP2.md#requests for
// more details. Also see the documentation on RegisterCodec and
// CallContentSubtype for more details on the interaction between encoding.Codec
// and content-subtype.
//
// This function is provided for advanced users; prefer to register codecs
// using encoding.RegisterCodec.
// The server will automatically use registered codecs based on the incoming
// requests' headers. See also
// https://github.com/grpc/grpc-go/blob/master/Documentation/encoding.md#using-a-codec.
// Will be supported throughout 1.x.
//
// # Experimental
//
// Notice: This API is EXPERIMENTAL and may be changed or removed in a
// later release.
func WithForceServerCodec(codec encoding.Codec) Option {
	return func(o *[]grpc.ServerOption) {
		*o = append(*o, grpc.ForceServerCodec(codec))
	}
}

// WithForceServerCodecV2 is the equivalent of ForceServerCodec, but for the new
// CodecV2 interface.
//
// Will be supported throughout 1.x.
//
// # Experimental
//
// Notice: This API is EXPERIMENTAL and may be changed or removed in a
// later release.
func WithForceServerCodecV2(codecV2 encoding.CodecV2) Option {
	return func(o *[]grpc.ServerOption) {
		*o = append(*o, grpc.ForceServerCodecV2(codecV2))
	}
}

// WithMaxRecvMsgSize returns a ServerOption to set the max message size in bytes the server can receive.
// If this is not set, gRPC uses the default 4MB.
func WithMaxRecvMsgSize(m int) Option {
	return func(o *[]grpc.ServerOption) {
		*o = append(*o, grpc.MaxRecvMsgSize(m))
	}
}

// WithMaxSendMsgSize returns a ServerOption to set the max message size in bytes the server can send.
// If this is not set, gRPC uses the default `math.MaxInt32`.
func WithMaxSendMsgSize(m int) Option {
	return func(o *[]grpc.ServerOption) {
		*o = append(*o, grpc.MaxSendMsgSize(m))
	}
}

// WithMaxConcurrentStreams returns a ServerOption that will apply a limit on the number
// of concurrent streams to each ServerTransport.
func WithMaxConcurrentStreams(n uint32) Option {
	return func(o *[]grpc.ServerOption) {
		*o = append(*o, grpc.MaxConcurrentStreams(n))
	}
}

// WithCreds returns a ServerOption that sets credentials for server connections.
func WithCreds(c credentials.TransportCredentials) Option {
	return func(o *[]grpc.ServerOption) {
		*o = append(*o, grpc.Creds(c))
	}
}

// WithUnaryInterceptor returns a ServerOption that sets the UnaryServerInterceptor for the
// server. Only one unary interceptor can be installed. The construction of multiple
// interceptors (e.g., chaining) can be implemented at the caller.
func WithUnaryInterceptor(i grpc.UnaryServerInterceptor) Option {
	return func(o *[]grpc.ServerOption) {
		*o = append(*o, grpc.UnaryInterceptor(i))
	}
}

// WithChainUnaryInterceptor returns a ServerOption that specifies the chained interceptor
// for unary RPCs. The first interceptor will be the outer most,
// while the last interceptor will be the inner most wrapper around the real call.
// All unary interceptors added by this method will be chained.
func WithChainUnaryInterceptor(interceptors ...grpc.UnaryServerInterceptor) Option {
	return func(o *[]grpc.ServerOption) {
		*o = append(*o, grpc.ChainUnaryInterceptor(interceptors...))
	}
}

// WithStreamInterceptor returns a ServerOption that sets the StreamServerInterceptor for the
// server. Only one stream interceptor can be installed.
func WithStreamInterceptor(i grpc.StreamServerInterceptor) Option {
	return func(o *[]grpc.ServerOption) {
		*o = append(*o, grpc.StreamInterceptor(i))
	}
}

// WithChainStreamInterceptor returns a ServerOption that specifies the chained interceptor
// for streaming RPCs. The first interceptor will be the outer most,
// while the last interceptor will be the inner most wrapper around the real call.
// All stream interceptors added by this method will be chained.
func WithChainStreamInterceptor(interceptors ...grpc.StreamServerInterceptor) Option {
	return func(o *[]grpc.ServerOption) {
		*o = append(*o, grpc.ChainStreamInterceptor(interceptors...))
	}
}

// WithInTapHandle returns a ServerOption that sets the tap handle for all the server
// transport to be created. Only one can be installed.
//
// # Experimental
//
// Notice: This API is EXPERIMENTAL and may be changed or removed in a
// later release.
func WithInTapHandle(h tap.ServerInHandle) Option {
	return func(o *[]grpc.ServerOption) {
		*o = append(*o, grpc.InTapHandle(h))
	}
}

// WithStatsHandler returns a ServerOption that sets the stats handler for the server.
func WithStatsHandler(h stats.Handler) Option {
	return func(o *[]grpc.ServerOption) {
		*o = append(*o, grpc.StatsHandler(h))
	}
}

// WithUnknownServiceHandler returns a ServerOption that allows for adding a custom
// unknown service handler. The provided method is a bidi-streaming RPC service
// handler that will be invoked instead of returning the "unimplemented" gRPC
// error whenever a request is received for an unregistered service or method.
// The handling function and stream interceptor (if set) have full access to
// the ServerStream, including its Context.
func WithUnknownServiceHandler(streamHandler grpc.StreamHandler) Option {
	return func(o *[]grpc.ServerOption) {
		*o = append(*o, grpc.UnknownServiceHandler(streamHandler))
	}
}

// WithConnectionTimeout returns a ServerOption that sets the timeout for
// connection establishment (up to and including HTTP/2 handshaking) for all
// new connections.  If this is not set, the default is 120 seconds.  A zero or
// negative value will result in an immediate timeout.
//
// # Experimental
//
// Notice: This API is EXPERIMENTAL and may be changed or removed in a
// later release.
func WithConnectionTimeout(d time.Duration) Option {
	return func(o *[]grpc.ServerOption) {
		*o = append(*o, grpc.ConnectionTimeout(d))
	}
}

// WithMaxHeaderListSize returns a ServerOption that sets the max (uncompressed) size
// of header list that the server is prepared to accept.
func WithMaxHeaderListSize(s uint32) Option {
	return func(o *[]grpc.ServerOption) {
		*o = append(*o, grpc.MaxHeaderListSize(s))
	}
}

// WithHeaderTableSize returns a ServerOption that sets the size of dynamic
// header table for stream.
//
// # Experimental
//
// Notice: This API is EXPERIMENTAL and may be changed or removed in a
// later release.
func WithHeaderTableSize(s uint32) Option {
	return func(o *[]grpc.ServerOption) {
		*o = append(*o, grpc.HeaderTableSize(s))
	}
}

// WithNumStreamWorkers returns a ServerOption that sets the number of worker
// goroutines that should be used to process incoming streams. Setting this to
// zero (default) will disable workers and spawn a new goroutine for each
// stream.
//
// # Experimental
//
// Notice: This API is EXPERIMENTAL and may be changed or removed in a
// later release.
func WithNumStreamWorkers(numServerWorkers uint32) Option {
	return func(o *[]grpc.ServerOption) {
		*o = append(*o, grpc.NumStreamWorkers(numServerWorkers))
	}
}

// WithWaitForHandlers cause Stop to wait until all outstanding method handlers have
// exited before returning.  If false, Stop will return as soon as all
// connections have closed, but method handlers may still be running. By
// default, Stop does not wait for method handlers to return.
//
// # Experimental
//
// Notice: This API is EXPERIMENTAL and may be changed or removed in a
// later release.
func WithWaitForHandlers(w bool) Option {
	return func(o *[]grpc.ServerOption) {
		*o = append(*o, grpc.WaitForHandlers(w))
	}
}
