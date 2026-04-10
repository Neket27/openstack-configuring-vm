package main

import (
	"context"
	_ "errors"
	"fmt"
	"log/slog"
	"openstack-configuring-vm/internal/client"
	"openstack-configuring-vm/internal/config"
	"openstack-configuring-vm/pkg/logger"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	// 1. Load config
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "config error: %v\n", err)
		os.Exit(1)
	}

	// 2. Init logger
	logLevel := slog.LevelInfo
	if os.Getenv("DEBUG") == "1" {
		logLevel = slog.LevelDebug
	}
	logger.Init(logLevel)

	// 3. Context with timeout + signal handling
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(cfg.TimeoutSec)*time.Second)
	defer cancel()

	// Graceful shutdown
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigCh
		logger.Log.Warn("signal received, shutting down...")
		cancel()
	}()

	// 4. Setup HTTP client
	httpClient := client.NewHTTPClient(time.Duration(cfg.TimeoutSec) * time.Second)

	// 5. Create service clients
	keystone := client.NewKeystoneClient(cfg, httpClient)
	nova := client.NewNovaClient(cfg, httpClient)

	// 6. Main flow
	logger.Log.InfoContext(ctx, "starting OpenStack VM creation")

	token, err := keystone.GetToken(ctx)
	if err != nil {
		logger.LogErrorWithCtx(ctx, "failed to get token", err)
		os.Exit(1)
	}

	server, err := nova.CreateServer(ctx, token)
	if err != nil {
		logger.LogErrorWithCtx(ctx, "failed to create server", err)
		os.Exit(1)
	}

	logger.Log.InfoContext(ctx, "success",
		slog.String("server_id", server.Server.ID),
	)
}
