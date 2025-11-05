package repository

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/hannes-sistemica/my-ai-experiment/internal/model"
)

type ModelRepository interface {
	GetModels() ([]model.Model, error)
	GetModelPath(modelID string) (string, error)
}

type modelRepository struct {
	modelsDir string
}

func NewModelRepository(modelsDir string) ModelRepository {
	return &modelRepository{
		modelsDir: modelsDir,
	}
}

func (r *modelRepository) GetModels() ([]model.Model, error) {
	models := []model.Model{}

	// For now, return some mock models
	// In a real implementation, this would scan the models directory
	models = append(models, model.Model{
		ID:          "phi-2",
		Name:        "Phi-2",
		Size:        2700000000, // ~2.7GB
		Description: "Small language model by Microsoft",
		URL:         "/api/models/phi-2/download",
	})

	models = append(models, model.Model{
		ID:          "tinyllama",
		Name:        "TinyLlama",
		Size:        1100000000, // ~1.1GB
		Description: "Compact language model",
		URL:         "/api/models/tinyllama/download",
	})

	return models, nil
}

func (r *modelRepository) GetModelPath(modelID string) (string, error) {
	modelPath := filepath.Join(r.modelsDir, modelID+".onnx")

	// Check if file exists
	if _, err := os.Stat(modelPath); err != nil {
		if os.IsNotExist(err) {
			return "", fmt.Errorf("model not found: %s", modelID)
		}
		return "", err
	}

	return modelPath, nil
}

func (r *modelRepository) ensureModelsDir() error {
	return os.MkdirAll(r.modelsDir, fs.ModePerm)
}
