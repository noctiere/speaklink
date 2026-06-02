package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"speaklink/internal/database"
	logger "speaklink/internal/platform/logger"
	http_server "speaklink/internal/platform/transport/http/server"
	"syscall"

	"go.uber.org/zap"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	log, err := logger.NewLogger(logger.LoadConfigOrPanic())
	if err != nil {
		fmt.Println("failed to initialize logger:", err)
		os.Exit(1)
	}

	db, err := database.InitPostgresDB(database.LoadPostgresConfigOrPanic())
	if err != nil {
		log.Error("failed to initialize database", zap.Error(err))
		os.Exit(1)
	}

	log.Debug("Starting Speak&Link application...")

	r := http_server.SetupRouter(db, log)
	httpServer := http_server.NewServer(
		http_server.LoadConfigOrPanic(),
		r,
		log,
	)

	if err := httpServer.Run(ctx); err != nil {
		log.Error("HTTP server error", zap.Error(err))
	}
}
