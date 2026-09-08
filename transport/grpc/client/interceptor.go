package client // import "go.microcore.dev/runtime/transport/grpc/client"

import (
	"context"

	_ "go.microcore.dev/runtime"
	"go.microcore.dev/runtime/telemetry"
	grpctransport "go.microcore.dev/runtime/transport/grpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

// Unary

func UnaryTelemetryInterceptor(
	telemetry telemetry.Manager,
) grpc.UnaryClientInterceptor {
	return func(
		ctx context.Context,
		method string,
		req any,
		reply any,
		cc *grpc.ClientConn,
		invoker grpc.UnaryInvoker,
		opts ...grpc.CallOption,
	) error {
		if telemetry != nil {
			md, ok := metadata.FromOutgoingContext(ctx)
			if !ok {
				md = metadata.New(nil)
			} else {
				md = md.Copy()
			}

			telemetry.GetPropagator().Inject(
				ctx,
				grpctransport.MetadataCarrier{
					Md: md,
				},
			)

			ctx = metadata.NewOutgoingContext(ctx, md)
		}

		return invoker(
			ctx,
			method,
			req,
			reply,
			cc,
			opts...,
		)
	}
}

// Stream

func StreamTelemetryInterceptor(
	telemetry telemetry.Manager,
) grpc.StreamClientInterceptor {
	return func(
		ctx context.Context,
		desc *grpc.StreamDesc,
		cc *grpc.ClientConn,
		method string,
		streamer grpc.Streamer,
		opts ...grpc.CallOption,
	) (grpc.ClientStream, error) {
		if telemetry != nil {
			md, ok := metadata.FromOutgoingContext(ctx)
			if !ok {
				md = metadata.New(nil)
			} else {
				md = md.Copy()
			}

			telemetry.GetPropagator().Inject(
				ctx,
				grpctransport.MetadataCarrier{
					Md: md,
				},
			)

			ctx = metadata.NewOutgoingContext(ctx, md)
		}

		return streamer(
			ctx,
			desc,
			cc,
			method,
			opts...,
		)
	}
}
