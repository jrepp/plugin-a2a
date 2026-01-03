package a2ahost

import (
	"context"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

// UnaryAgentRoutingInterceptor selects an agent ID from incoming metadata.
func UnaryAgentRoutingInterceptor(defaultAgent string) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		ctx = withAgentFromMetadata(ctx, defaultAgent)
		return handler(ctx, req)
	}
}

// StreamAgentRoutingInterceptor selects an agent ID from incoming metadata for streaming calls.
func StreamAgentRoutingInterceptor(defaultAgent string) grpc.StreamServerInterceptor {
	return func(srv any, stream grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
		ctx := withAgentFromMetadata(stream.Context(), defaultAgent)
		return handler(srv, &wrappedServerStream{ServerStream: stream, ctx: ctx})
	}
}

type wrappedServerStream struct {
	grpc.ServerStream
	ctx context.Context
}

func (w *wrappedServerStream) Context() context.Context {
	return w.ctx
}

func withAgentFromMetadata(ctx context.Context, defaultAgent string) context.Context {
	if md, ok := metadata.FromIncomingContext(ctx); ok {
		if values := md.Get(HeaderAgentID); len(values) > 0 {
			agentID := values[0]
			if agentID != "" {
				return WithAgentID(ctx, agentID)
			}
		}
	}
	return WithAgentID(ctx, defaultAgent)
}
