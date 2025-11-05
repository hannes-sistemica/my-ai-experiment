package main

import (
	"fmt"
	"log"
	"log/slog"
	"os"

	"github.com/hannes-sistemica/my-ai-experiment/internal/handler"
	"github.com/hannes-sistemica/my-ai-experiment/pkg/config"
	"github.com/labstack/echo/v4"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Setup logger
	logLevel := slog.LevelInfo
	if cfg.LogLevel == "debug" {
		logLevel = slog.LevelDebug
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: logLevel,
	}))

	slog.SetDefault(logger)

	logger.Info("Starting server", "port", cfg.Port, "host", cfg.Host)

	// Create models directory if it doesn't exist
	if err := os.MkdirAll(cfg.ModelsDir, 0755); err != nil {
		log.Fatal("Failed to create models directory:", err)
	}

	// Initialize Echo
	e := echo.New()
	e.HideBanner = true

	// Setup routes
	handler.SetupRouter(e, cfg.ModelsDir, logger)

	// Start server
	addr := fmt.Sprintf("%s:%s", cfg.Host, cfg.Port)
	logger.Info("Server listening", "address", addr)

	if err := e.Start(addr); err != nil {
		logger.Error("Server failed to start", "error", err)
		os.Exit(1)
	}
}
