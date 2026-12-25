// Package interceptor contains short-url gRPC authentication interceptors.
package interceptor

import (
	"context"
	"strings"

	"github.com/dinghen/PixLink/pkg/config"
	"github.com/dinghen/PixLink/pkg/zerror"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

func UnaryAuthInterceptor(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp any, err error) {
	if info.FullMethod != "/grpc.health.v1.Health/Check" {
		if err = oauth2Valid(ctx); err != nil {
			return nil, err
		}
	}
	return handler(ctx, req)
}

func StreamAuthInterceptor(srv any, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
	if err := oauth2Valid(ss.Context()); err != nil {
		return err
	}
	return handler(srv, ss)
}

func oauth2Valid(ctx context.Context) error {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return zerror.NewByMsg("元数据获取失败，身份认证失败")
	}
	authorization := md["authorization"]
	if len(authorization) < 1 {
		return zerror.NewByMsg("元数据获取失败，身份认证失败")
	}
	token := strings.TrimPrefix(authorization[0], "Bearer ")
	cnf := config.GetConfig()
	if cnf == nil || cnf.ShortURL.AccessToken != token {
		return zerror.NewByMsg("身份认证失败")
	}
	return nil
}
