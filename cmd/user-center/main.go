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
	"strings"
	"syscall"
	"time"

	"github.com/dinghen/PixLink/middleware"
	"github.com/dinghen/PixLink/pkg/config"
	"github.com/dinghen/PixLink/pkg/db/mysql"
	"github.com/dinghen/PixLink/pkg/log"
	"github.com/dinghen/PixLink/services/usercenter"
	"github.com/gin-gonic/gin"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string) error {
	flags := flag.NewFlagSet("user-center", flag.ContinueOnError)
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

	logger := log.NewLogger()
	logger.SetLevel(cfg.Log.Level)
	if cfg.Log.LogPath != "" {
		logger.SetOutput(log.GetRotateWriter(cfg.Log.LogPath))
	}

	jwtKey := strings.TrimSpace(cfg.Jwt.HashKey)
	if jwtKey == "" {
		secret := strings.TrimSpace(cfg.ShortURL.AccessToken)
		if secret == "" {
			return fmt.Errorf("jwt hash key or short-url access token is required")
		}
		logger.Warn("jwt hash key is empty; deriving token key from short-url access token")
		jwtKey = string(usercenter.DeriveKey(secret))
	}

	db, err := mysql.Open(cfg)
	if err != nil {
		return err
	}
	defer db.Close()

	startupCtx, cancelStartup := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelStartup()
	if err := db.PingContext(startupCtx); err != nil {
		return fmt.Errorf("connect to mysql: %w", err)
	}
	store := usercenter.NewMySQLStore(db)
	if err := store.EnsureSchema(startupCtx); err != nil {
		return err
	}

	handler := usercenter.NewHandler(store, []byte(jwtKey), logger)
	engine := gin.New()
	engine.Use(gin.Recovery(), middleware.Cors())
	engine.GET("/health", func(c *gin.Context) { c.Status(http.StatusOK) })
	handler.RegisterRoutes(engine.Group("/api"))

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
