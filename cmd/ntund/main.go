package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/dillybert/ntund/internal/config"
	"github.com/dillybert/ntund/internal/hub"
	"github.com/dillybert/ntund/internal/server"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})))

	cfg, configErr := config.NewConfig()
	if configErr != nil {
		slog.Error(fmt.Sprintf("failed to load config: %v", configErr))
		os.Exit(1)
	}

	slog.Info("ntund starting...",
		"host", cfg.Host,
		"port", cfg.Port,
		"rooms_ttl", cfg.RoomsTTL.String(),
	)

	ctx, cancel := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT,
		syscall.SIGTERM,
	)
	defer cancel()

	h := hub.NewHub(cfg)
	go h.Run(ctx)

	server := server.NewServer(h, cfg, ctx)

	serverErr := server.Start(ctx)
	if serverErr != nil {
		slog.Error("failed to start server", "error", serverErr)
		os.Exit(1)
	}

	slog.Info("ntund stopped")
}
