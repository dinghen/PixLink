package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/dinghen/PixLink/pkg/config"
	"github.com/dinghen/PixLink/pkg/db/mysql"
	redisdb "github.com/dinghen/PixLink/pkg/db/redis"
	"github.com/dinghen/PixLink/pkg/log"
	"github.com/dinghen/PixLink/services/shorturl/server"
	"github.com/dinghen/PixLink/services/shorturl/server/cache"
	"github.com/dinghen/PixLink/services/shorturl/server/data"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/health/grpc_health_v1"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string) error {
	flags := flag.NewFlagSet("shorturl-server", flag.ContinueOnError)
	configPath := flags.String("config", "shorturl.config.yaml", "configuration file")
	listenOverride := flags.String("listen", "", "gRPC listen address override")
	healthCheck := flags.Bool("healthcheck", false, "check the local gRPC health endpoint")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if *healthCheck {
		if *listenOverride == "" {
			return fmt.Errorf("-listen is required with -healthcheck")
		}
		return checkHealth(*listenOverride)
	}

	cfg, err := config.Load(*configPath)
	if err != nil {
		return err
	}
	if cfg.ShortURL.AccessToken == "" {
		return fmt.Errorf("shortUrl.accessToken is required")
	}
	if strings.TrimSpace(cfg.ShortURL.ShortDomain) == "" || strings.TrimSpace(cfg.ShortURL.UserShortDomain) == "" {
		return fmt.Errorf("shortUrl.shortDomain and shortUrl.userShortDomain are required")
	}
	listenAddress := cfg.ShortURL.ListenAddress
	if *listenOverride != "" {
		listenAddress = *listenOverride
	}
	if listenAddress == "" {
		return fmt.Errorf("shortUrl.listenAddress or -listen is required")
	}
	if cfg.ShortURL.HTTPListenAddress == "" {
		return fmt.Errorf("shortUrl.httpListenAddress is required")
	}

	logger := log.NewLogger()
	logger.SetLevel(cfg.Log.Level)
	if cfg.Log.LogPath != "" {
		logger.SetOutput(log.GetRotateWriter(cfg.Log.LogPath))
	}

	db, err := mysql.Open(cfg)
	if err != nil {
		return err
	}
	defer db.Close()

	rdb, err := redisdb.NewClient(cfg)
	if err != nil {
		return err
	}
	defer rdb.Close()

	startupCtx, cancelStartup := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelStartup()
	if err := db.PingContext(startupCtx); err != nil {
		return fmt.Errorf("connect to mysql: %w", err)
	}
	if err := rdb.Ping(startupCtx).Err(); err != nil {
		return fmt.Errorf("connect to redis: %w", err)
	}

	grpcListener, err := net.Listen("tcp", listenAddress)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", listenAddress, err)
	}
	httpListener, err := net.Listen("tcp", cfg.ShortURL.HTTPListenAddress)
	if err != nil {
		grpcListener.Close()
		return fmt.Errorf("listen on %s: %w", cfg.ShortURL.HTTPListenAddress, err)
	}
	urlCache := cache.NewShortURLCache(rdb, "shorturl_")
	urlData := data.NewUrlMapDataFactory(db)
	grpcServer := server.NewGRPCServer(cfg, logger, urlCache, urlData)
	httpService := server.NewService(cfg, logger, urlCache, urlData)
	httpServer := &http.Server{
		Addr:              cfg.ShortURL.HTTPListenAddress,
		Handler:           server.NewHTTPHandler(httpService),
		ReadHeaderTimeout: 5 * time.Second,
	}
	serveErr := make(chan error, 2)
	go func() { serveErr <- fmt.Errorf("short-url gRPC server: %w", grpcServer.Serve(grpcListener)) }()
	go func() { serveErr <- fmt.Errorf("short-url HTTP server: %w", httpServer.Serve(httpListener)) }()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	select {
	case err := <-serveErr:
		grpcServer.Stop()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = httpServer.Shutdown(shutdownCtx)
		if errors.Is(err, grpc.ErrServerStopped) || errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		httpErr := httpServer.Shutdown(shutdownCtx)
		stopped := make(chan struct{})
		go func() {
			grpcServer.GracefulStop()
			close(stopped)
		}()
		select {
		case <-stopped:
		case <-time.After(10 * time.Second):
			grpcServer.Stop()
			<-stopped
		}
		if httpErr != nil {
			return fmt.Errorf("shutdown short-url HTTP server: %w", httpErr)
		}
		return nil
	}
}

func checkHealth(address string) error {
	conn, err := grpc.NewClient(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return err
	}
	defer conn.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	response, err := grpc_health_v1.NewHealthClient(conn).Check(ctx, &grpc_health_v1.HealthCheckRequest{})
	if err != nil {
		return err
	}
	if response.GetStatus() != grpc_health_v1.HealthCheckResponse_SERVING {
		return fmt.Errorf("gRPC health status is %s", response.GetStatus())
	}
	return nil
}
