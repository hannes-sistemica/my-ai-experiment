package handler

import (
	"log/slog"

	"github.com/hannes-sistemica/my-ai-experiment/internal/repository"
	"github.com/hannes-sistemica/my-ai-experiment/internal/service"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func SetupRouter(e *echo.Echo, modelsDir string, logger *slog.Logger) {
	// Middleware
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORS())

	// Initialize layers
	modelRepo := repository.NewModelRepository(modelsDir)
	modelService := service.NewModelService(modelRepo)
	modelHandler := NewModelHandler(modelService, logger)

	// API routes
	api := e.Group("/api")

	// Model routes
	api.GET("/models", modelHandler.ListModels)
	api.GET("/models/:id/download", modelHandler.DownloadModel)

	// Health check
	e.GET("/health", func(c echo.Context) error {
		return c.JSON(200, map[string]string{"status": "ok"})
	})
}
