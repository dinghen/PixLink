// Package interceptor contains short-url gRPC authentication interceptors.
package interceptor

import (
	"context"
	"strings"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

const healthCheckMethod = "/grpc.health.v1.Health/Check"

func UnaryAuthInterceptor(accessToken string) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		if info.FullMethod != healthCheckMethod {
			if err := validate(ctx, accessToken); err != nil {
				return nil, err
			}
		}
		return handler(ctx, req)
	}
}

func StreamAuthInterceptor(accessToken string) grpc.StreamServerInterceptor {
	return func(srv any, stream grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
		if err := validate(stream.Context(), accessToken); err != nil {
			return err
		}
		return handler(srv, stream)
	}
}

func validate(ctx context.Context, expectedToken string) error {
	if expectedToken == "" {
		return status.Error(codes.FailedPrecondition, "short-url access token is not configured")
	}
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return status.Error(codes.Unauthenticated, "authorization metadata is required")
	}
	values := md.Get("authorization")
	if len(values) != 1 || !strings.HasPrefix(values[0], "Bearer ") {
		return status.Error(codes.Unauthenticated, "a bearer token is required")
	}
	if strings.TrimPrefix(values[0], "Bearer ") != expectedToken {
		return status.Error(codes.Unauthenticated, "invalid bearer token")
	}
	return nil
}
