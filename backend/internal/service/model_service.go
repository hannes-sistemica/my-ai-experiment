package service

import (
	"github.com/hannes-sistemica/my-ai-experiment/internal/model"
	"github.com/hannes-sistemica/my-ai-experiment/internal/repository"
)

type ModelService interface {
	ListModels() ([]model.Model, error)
	GetModelPath(modelID string) (string, error)
}

type modelService struct {
	repo repository.ModelRepository
}

func NewModelService(repo repository.ModelRepository) ModelService {
	return &modelService{
		repo: repo,
	}
}

func (s *modelService) ListModels() ([]model.Model, error) {
	return s.repo.GetModels()
}

func (s *modelService) GetModelPath(modelID string) (string, error) {
	return s.repo.GetModelPath(modelID)
}
