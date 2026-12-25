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
	"strconv"
	"syscall"
	"time"

	"github.com/dinghen/PixLink/controller"
	"github.com/dinghen/PixLink/middleware"
	"github.com/dinghen/PixLink/pkg/config"
	"github.com/dinghen/PixLink/pkg/log"
	"github.com/dinghen/PixLink/pkg/router"
	"github.com/dinghen/PixLink/pkg/storage"
	"github.com/dinghen/PixLink/pkg/storage/cos"
	"github.com/dinghen/PixLink/services/shorturl"
	"github.com/gin-gonic/gin"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string) error {
	flags := flag.NewFlagSet("mediahub", flag.ContinueOnError)
	configPath := flags.String("config", "dev.config.yaml", "configuration file")
	if err := flags.Parse(args); err != nil {
		return err
	}
	cfg, err := config.Load(*configPath)
	if err != nil {
		return err
	}
	config.SetCurrent(cfg)
	if cfg.Http.Port < 1 || cfg.Http.Port > 65535 {
		return fmt.Errorf("http port must be between 1 and 65535")
	}
	if cfg.DependOn.ShortUrl.Address == "" || cfg.DependOn.ShortUrl.AccessToken == "" {
		return fmt.Errorf("short-url address and access token are required")
	}
	if cfg.DependOn.User.Address == "" {
		return fmt.Errorf("user service address is required")
	}
	if cfg.Cos.BucketUrl == "" || cfg.Cos.SecretId == "" || cfg.Cos.SecretKey == "" {
		return fmt.Errorf("COS bucket URL and API credentials are required")
	}

	logger := log.NewLogger()
	logger.SetLevel(cfg.Log.Level)
	if cfg.Log.LogPath != "" {
		logger.SetOutput(log.GetRotateWriter(cfg.Log.LogPath))
	}
	shortURLClient, err := shorturl.NewClient(cfg.DependOn.ShortUrl.Address, cfg.DependOn.ShortUrl.AccessToken)
	if err != nil {
		return err
	}
	defer shortURLClient.Close()

	storageFactory := cos.NewCosStorageFactory(cfg.Cos.BucketUrl, cfg.Cos.SecretId, cfg.Cos.SecretKey, cfg.Cos.CDNDomain)
	engine := newEngine(cfg, storageFactory, shortURLClient.Shorten)
	host := cfg.Http.IP
	if host == "" {
		host = "0.0.0.0"
	}
	address := net.JoinHostPort(host, strconv.Itoa(cfg.Http.Port))
	server := &http.Server{Addr: address, Handler: engine, ReadHeaderTimeout: 5 * time.Second}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	serveErr := make(chan error, 1)
	go func() {
		err := server.ListenAndServe()
		if errors.Is(err, http.ErrServerClosed) {
			err = nil
		}
		serveErr <- err
	}()
	select {
	case err := <-serveErr:
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("shutdown HTTP server: %w", err)
		}
		return <-serveErr
	}
}

func newEngine(cfg *config.Config, storageFactory storage.StorageFactory, shorten controller.ShortenFunc) *gin.Engine {
	rootRouter := gin.Default()
	router.SetupWithDependencies(rootRouter, middleware.AuthWithConfig(cfg, nil), storageFactory, shorten)
	return rootRouter
}
