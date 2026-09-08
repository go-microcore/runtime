package core // import "go.microcore.dev/runtime/transport/grpc/client/core"

import (
	"context"
	"net"
	"time"

	_ "go.microcore.dev/runtime"
	"google.golang.org/grpc"
	"google.golang.org/grpc/channelz"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/keepalive"
	"google.golang.org/grpc/resolver"
	"google.golang.org/grpc/stats"
)

type Option func(*[]grpc.DialOption)

// WithSharedWriteBuffer allows reusing per-connection transport write buffer.
// If this option is set to true every connection will release the buffer after
// flushing the data on the wire.
//
// # Experimental
//
// Notice: This API is EXPERIMENTAL and may be changed or removed in a
// later release.
func WithSharedWriteBuffer(val bool) Option {
	return func(o *[]grpc.DialOption) {
		*o = append(*o, grpc.WithSharedWriteBuffer(val))
	}
}

// WithWriteBufferSize determines how much data can be batched before doing a
// write on the wire. The default value for this buffer is 32KB.
//
// Zero or negative values will disable the write buffer such that each write
// will be on underlying connection. Note: A Send call may not directly
// translate to a write.
func WithWriteBufferSize(s int) Option {
	return func(o *[]grpc.DialOption) {
		*o = append(*o, grpc.WithWriteBufferSize(s))
	}
}

// WithReadBufferSize lets you set the size of read buffer, this determines how
// much data can be read at most for each read syscall.
//
// The default value for this buffer is 32KB. Zero or negative values will
// disable read buffer for a connection so data framer can access the
// underlying conn directly.
func WithReadBufferSize(s int) Option {
	return func(o *[]grpc.DialOption) {
		*o = append(*o, grpc.WithReadBufferSize(s))
	}
}

// WithInitialWindowSize returns a DialOption which sets the value for initial
// window size on a stream. The lower bound for window size is 64K and any value
// smaller than that will be ignored.
func WithInitialWindowSize(s int32) Option {
	return func(o *[]grpc.DialOption) {
		*o = append(*o, grpc.WithInitialWindowSize(s))
	}
}

// WithInitialConnWindowSize returns a DialOption which sets the value for
// initial window size on a connection. The lower bound for window size is 64K
// and any value smaller than that will be ignored.
func WithInitialConnWindowSize(s int32) Option {
	return func(o *[]grpc.DialOption) {
		*o = append(*o, grpc.WithInitialConnWindowSize(s))
	}
}

// WithStaticStreamWindowSize returns a DialOption which sets the initial
// stream window size to the value provided and disables dynamic flow control.
func WithStaticStreamWindowSize(s int32) Option {
	return func(o *[]grpc.DialOption) {
		*o = append(*o, grpc.WithStaticStreamWindowSize(s))
	}
}

// WithStaticConnWindowSize returns a DialOption which sets the initial
// connection window size to the value provided and disables dynamic flow
// control.
func WithStaticConnWindowSize(s int32) Option {
	return func(o *[]grpc.DialOption) {
		*o = append(*o, grpc.WithStaticConnWindowSize(s))
	}
}

// WithDefaultCallOptions returns a DialOption which sets the default
// CallOptions for calls over the connection.
func WithDefaultCallOptions(cos ...grpc.CallOption) Option {
	return func(o *[]grpc.DialOption) {
		*o = append(*o, grpc.WithDefaultCallOptions(cos...))
	}
}

// WithConnectParams configures the ClientConn to use the provided ConnectParams
// for creating and maintaining connections to servers.
//
// The backoff configuration specified as part of the ConnectParams overrides
// all defaults specified in
// https://github.com/grpc/grpc/blob/master/doc/connection-backoff.md. Consider
// using the backoff.DefaultConfig as a base, in cases where you want to
// override only a subset of the backoff configuration.
func WithConnectParams(p grpc.ConnectParams) Option {
	return func(o *[]grpc.DialOption) {
		*o = append(*o, grpc.WithConnectParams(p))
	}
}

// WithNoProxy returns a DialOption which disables the use of proxies for this
// ClientConn. This is ignored if WithDialer or WithContextDialer are used.
//
// # Experimental
//
// Notice: This API is EXPERIMENTAL and may be changed or removed in a
// later release.
func WithNoProxy() Option {
	return func(o *[]grpc.DialOption) {
		*o = append(*o, grpc.WithNoProxy())
	}
}

// WithLocalDNSResolution forces local DNS name resolution even when a proxy is
// specified in the environment.  By default, the server name is provided
// directly to the proxy as part of the CONNECT handshake. This is ignored if
// WithNoProxy is used.
//
// # Experimental
//
// Notice: This API is EXPERIMENTAL and may be changed or removed in a
// later release.
func WithLocalDNSResolution() Option {
	return func(o *[]grpc.DialOption) {
		*o = append(*o, grpc.WithLocalDNSResolution())
	}
}

// WithTransportCredentials returns a DialOption which configures a connection
// level security credentials (e.g., TLS/SSL). This should not be used together
// with WithCredentialsBundle.
func WithTransportCredentials(creds credentials.TransportCredentials) Option {
	return func(o *[]grpc.DialOption) {
		*o = append(*o, grpc.WithTransportCredentials(creds))
	}
}

// WithPerRPCCredentials returns a DialOption which sets credentials and places
// auth state on each outbound RPC.
func WithPerRPCCredentials(creds credentials.PerRPCCredentials) Option {
	return func(o *[]grpc.DialOption) {
		*o = append(*o, grpc.WithPerRPCCredentials(creds))
	}
}

// WithCredentialsBundle returns a DialOption to set a credentials bundle for
// the ClientConn.WithCreds. This should not be used together with
// WithTransportCredentials.
//
// # Experimental
//
// Notice: This API is EXPERIMENTAL and may be changed or removed in a
// later release.
func WithCredentialsBundle(b credentials.Bundle) Option {
	return func(o *[]grpc.DialOption) {
		*o = append(*o, grpc.WithCredentialsBundle(b))
	}
}

// WithContextDialer returns a DialOption that sets a dialer to create
// connections. If FailOnNonTempDialError() is set to true, and an error is
// returned by f, gRPC checks the error's Temporary() method to decide if it
// should try to reconnect to the network address.
//
// Note that gRPC by default performs name resolution on the target passed to
// NewClient. To bypass name resolution and cause the target string to be
// passed directly to the dialer here instead, use the "passthrough" resolver
// by specifying it in the target string, e.g. "passthrough:target".
//
// Note: All supported releases of Go (as of December 2023) override the OS
// defaults for TCP keepalive time and interval to 15s. To enable TCP keepalive
// with OS defaults for keepalive time and interval, use a net.Dialer that sets
// the KeepAlive field to a negative value, and sets the SO_KEEPALIVE socket
// option to true from the Control field. For a concrete example of how to do
// this, see internal.NetDialerWithTCPKeepalive().
//
// For more information, please see [issue 23459] in the Go GitHub repo.
//
// [issue 23459]: https://github.com/golang/go/issues/23459
func WithContextDialer(f func(context.Context, string) (net.Conn, error)) Option {
	return func(o *[]grpc.DialOption) {
		*o = append(*o, grpc.WithContextDialer(f))
	}
}

// WithStatsHandler returns a DialOption that specifies the stats handler for
// all the RPCs and underlying network connections in this ClientConn.
func WithStatsHandler(h stats.Handler) Option {
	return func(o *[]grpc.DialOption) {
		*o = append(*o, grpc.WithStatsHandler(h))
	}
}

// WithUserAgent returns a DialOption that specifies a user agent string for all
// the RPCs.
func WithUserAgent(s string) Option {
	return func(o *[]grpc.DialOption) {
		*o = append(*o, grpc.WithUserAgent(s))
	}
}

// WithKeepaliveParams returns a DialOption that specifies keepalive parameters
// for the client transport.
//
// Keepalive is disabled by default.
func WithKeepaliveParams(kp keepalive.ClientParameters) Option {
	return func(o *[]grpc.DialOption) {
		*o = append(*o, grpc.WithKeepaliveParams(kp))
	}
}

// WithUnaryInterceptor returns a DialOption that specifies the interceptor for
// unary RPCs.
func WithUnaryInterceptor(f grpc.UnaryClientInterceptor) Option {
	return func(o *[]grpc.DialOption) {
		*o = append(*o, grpc.WithUnaryInterceptor(f))
	}
}

// WithChainUnaryInterceptor returns a DialOption that specifies the chained
// interceptor for unary RPCs. The first interceptor will be the outer most,
// while the last interceptor will be the inner most wrapper around the real call.
// All interceptors added by this method will be chained, and the interceptor
// defined by WithUnaryInterceptor will always be prepended to the chain.
func WithChainUnaryInterceptor(interceptors ...grpc.UnaryClientInterceptor) Option {
	return func(o *[]grpc.DialOption) {
		*o = append(*o, grpc.WithChainUnaryInterceptor(interceptors...))
	}
}

// WithStreamInterceptor returns a DialOption that specifies the interceptor for
// streaming RPCs.
func WithStreamInterceptor(f grpc.StreamClientInterceptor) Option {
	return func(o *[]grpc.DialOption) {
		*o = append(*o, grpc.WithStreamInterceptor(f))
	}
}

// WithChainStreamInterceptor returns a DialOption that specifies the chained
// interceptor for streaming RPCs. The first interceptor will be the outer most,
// while the last interceptor will be the inner most wrapper around the real call.
// All interceptors added by this method will be chained, and the interceptor
// defined by WithStreamInterceptor will always be prepended to the chain.
func WithChainStreamInterceptor(interceptors ...grpc.StreamClientInterceptor) Option {
	return func(o *[]grpc.DialOption) {
		*o = append(*o, grpc.WithChainStreamInterceptor(interceptors...))
	}
}

// WithAuthority returns a DialOption that specifies the value to be used as the
// :authority pseudo-header and as the server name in authentication handshake.
// This overrides all other ways of setting authority on the channel, but can be
// overridden per-call by using grpc.CallAuthority.
func WithAuthority(a string) Option {
	return func(o *[]grpc.DialOption) {
		*o = append(*o, grpc.WithAuthority(a))
	}
}

// WithChannelzParentID returns a DialOption that specifies the channelz ID of
// current ClientConn's parent. This function is used in nested channel creation
// (e.g. grpclb dial).
//
// # Experimental
//
// Notice: This API is EXPERIMENTAL and may be changed or removed in a
// later release.
func WithChannelzParentID(c channelz.Identifier) Option {
	return func(o *[]grpc.DialOption) {
		*o = append(*o, grpc.WithChannelzParentID(c))
	}
}

// WithDisableServiceConfig returns a DialOption that causes gRPC to ignore any
// service config provided by the resolver and provides a hint to the resolver
// to not fetch service configs.
//
// Note that this dial option only disables service config from resolver. If
// default service config is provided, gRPC will use the default service config.
func WithDisableServiceConfig() Option {
	return func(o *[]grpc.DialOption) {
		*o = append(*o, grpc.WithDisableServiceConfig())
	}
}

// WithDefaultServiceConfig returns a DialOption that configures the default
// service config, which will be used in cases where:
//
// 1. WithDisableServiceConfig is also used, or
//
// 2. The name resolver does not provide a service config or provides an
// invalid service config.
//
// The parameter s is the JSON representation of the default service config.
// For more information about service configs, see:
// https://github.com/grpc/grpc/blob/master/doc/service_config.md
// For a simple example of usage, see:
// examples/features/load_balancing/client/main.go
func WithDefaultServiceConfig(s string) Option {
	return func(o *[]grpc.DialOption) {
		*o = append(*o, grpc.WithDefaultServiceConfig(s))
	}
}

// WithDisableRetry returns a DialOption that disables retries, even if the
// service config enables them.  This does not impact transparent retries, which
// will happen automatically if no data is written to the wire or if the RPC is
// unprocessed by the remote server.
func WithDisableRetry() Option {
	return func(o *[]grpc.DialOption) {
		*o = append(*o, grpc.WithDisableRetry())
	}
}

// WithMaxHeaderListSize returns a DialOption that specifies the maximum
// (uncompressed) size of header list that the client is prepared to accept.
func WithMaxHeaderListSize(s uint32) Option {
	return func(o *[]grpc.DialOption) {
		*o = append(*o, grpc.WithMaxHeaderListSize(s))
	}
}

// WithDisableHealthCheck disables the LB channel health checking for all
// SubConns of this ClientConn.
//
// # Experimental
//
// Notice: This API is EXPERIMENTAL and may be changed or removed in a
// later release.
func WithDisableHealthCheck() Option {
	return func(o *[]grpc.DialOption) {
		*o = append(*o, grpc.WithDisableHealthCheck())
	}
}

// WithResolvers allows a list of resolver implementations to be registered
// locally with the ClientConn without needing to be globally registered via
// resolver.Register.  They will be matched against the scheme used for the
// current Dial only, and will take precedence over the global registry.
//
// # Experimental
//
// Notice: This API is EXPERIMENTAL and may be changed or removed in a
// later release.
func WithResolvers(rs ...resolver.Builder) Option {
	return func(o *[]grpc.DialOption) {
		*o = append(*o, grpc.WithResolvers(rs...))
	}
}

// WithIdleTimeout returns a DialOption that configures an idle timeout for the
// channel. If the channel is idle for the configured timeout, i.e there are no
// ongoing RPCs and no new RPCs are initiated, the channel will enter idle mode
// and as a result the name resolver and load balancer will be shut down. The
// channel will exit idle mode when the Connect() method is called or when an
// RPC is initiated.
//
// A default timeout of 30 minutes will be used if this dial option is not set
// at dial time and idleness can be disabled by passing a timeout of zero.
//
// # Experimental
//
// Notice: This API is EXPERIMENTAL and may be changed or removed in a
// later release.
func WithIdleTimeout(d time.Duration) Option {
	return func(o *[]grpc.DialOption) {
		*o = append(*o, grpc.WithIdleTimeout(d))
	}
}

// WithMaxCallAttempts returns a DialOption that configures the maximum number
// of attempts per call (including retries and hedging) using the channel.
// Service owners may specify a higher value for these parameters, but higher
// values will be treated as equal to the maximum value by the client
// implementation. This mitigates security concerns related to the service
// config being transferred to the client via DNS.
//
// A value of 5 will be used if this dial option is not set or n < 2.
func WithMaxCallAttempts(n int) Option {
	return func(o *[]grpc.DialOption) {
		*o = append(*o, grpc.WithMaxCallAttempts(n))
	}
}
