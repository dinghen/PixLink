package server

import (
	"github.com/dinghen/PixLink/pkg/config"
	"github.com/dinghen/PixLink/pkg/log"
	"github.com/dinghen/PixLink/services/shorturl/proto"
	"github.com/dinghen/PixLink/services/shorturl/server/data"
	"github.com/dinghen/PixLink/services/shorturl/server/interceptor"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"
)

func NewGRPCServer(cfg *config.Config, logger log.ILogger, c shortURLCache, df data.UrlMapDataFactory) *grpc.Server {
	s := grpc.NewServer(
		grpc.StreamInterceptor(interceptor.StreamAuthInterceptor),
		grpc.UnaryInterceptor(interceptor.UnaryAuthInterceptor),
	)
	service := NewService(cfg, logger, c, df)
	proto.RegisterShortUrlServer(s, service)

	healthCheckSrv := health.NewServer()
	grpc_health_v1.RegisterHealthServer(s, healthCheckSrv)
	return s
}
