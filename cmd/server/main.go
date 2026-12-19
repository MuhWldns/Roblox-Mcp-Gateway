package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"robloxkit/internal/appconfig"
	"robloxkit/internal/gatewayapp"
	"robloxkit/internal/httpserver"
	"syscall"
	"time"
)

const shutdownBudget = 30 * time.Second

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	config, err := appconfig.LoadServer(os.Getenv)
	if err != nil {
		logger.Error("startup failed", "error", err)
		os.Exit(1)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	app, err := gatewayapp.New(ctx, config, logger)
	if err != nil {
		logger.Error("gateway setup failed", "error", err)
		os.Exit(1)
	}
	server, err := httpserver.NewServer(httpserver.ServerConfig{
		Addr: config.ListenAddress, Handler: app.Handler,
		ReadTimeout: config.HTTPReadTimeout, WriteTimeout: config.HTTPWriteTimeout,
		Gate: app.Gate, Work: app.Work, Hub: app.Hub, Pool: app.DB, Logger: logger,
	})
	if err != nil {
		logger.Error("server setup failed", "error", err)
		os.Exit(1)
	}
	shutdownDone := make(chan struct{})
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownBudget)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			logger.Error("shutdown failed", "error", err)
		}
		close(shutdownDone)
	}()
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		logger.Error("server stopped", "error", err)
		os.Exit(1)
	}
	<-shutdownDone
	logger.Info("server exited cleanly")
}
