package handler

import (
	"log/slog"
	"net/http"

	"github.com/hannes-sistemica/my-ai-experiment/internal/service"
	"github.com/labstack/echo/v4"
)

type ModelHandler struct {
	service service.ModelService
	logger  *slog.Logger
}

func NewModelHandler(service service.ModelService, logger *slog.Logger) *ModelHandler {
	return &ModelHandler{
		service: service,
		logger:  logger,
	}
}

func (h *ModelHandler) ListModels(c echo.Context) error {
	h.logger.Info("Fetching models list")

	models, err := h.service.ListModels()
	if err != nil {
		h.logger.Error("Failed to fetch models", "error", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Failed to fetch models",
		})
	}

	return c.JSON(http.StatusOK, models)
}

func (h *ModelHandler) DownloadModel(c echo.Context) error {
	modelID := c.Param("id")
	h.logger.Info("Downloading model", "modelID", modelID)

	modelPath, err := h.service.GetModelPath(modelID)
	if err != nil {
		h.logger.Error("Failed to get model path", "error", err, "modelID", modelID)
		return c.JSON(http.StatusNotFound, map[string]string{
			"error": "Model not found",
		})
	}

	return c.File(modelPath)
}
