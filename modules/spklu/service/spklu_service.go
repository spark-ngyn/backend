package service

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/spark-ngyn/backend/database/entities"
	"github.com/spark-ngyn/backend/modules/spklu/dto"
	"github.com/spark-ngyn/backend/modules/spklu/repository"
	"gorm.io/gorm"
)

type (
	SpkluService interface {
		GetDataset(ctx context.Context) (dto.DatasetResponse, error)
		GetWeights(ctx context.Context, userID string) (*entities.ScoreWeight, error)
		SaveWeights(ctx context.Context, userID string, req dto.WeightsRequest) (entities.ScoreWeight, error)
		ResetWeights(ctx context.Context, userID string) error
		GetScenarios(ctx context.Context, userID string) ([]entities.SimulationScenario, error)
		CreateScenario(ctx context.Context, userID string, req dto.ScenarioRequest) (entities.SimulationScenario, error)
		DeleteScenario(ctx context.Context, userID string, id string) error
	}

	spkluService struct {
		repository repository.SpkluRepository
	}
)

func NewSpkluService(repo repository.SpkluRepository) SpkluService {
	return &spkluService{repository: repo}
}

func (s *spkluService) GetDataset(ctx context.Context) (dto.DatasetResponse, error) {
	data, err := s.repository.GetDataset(ctx)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return dto.DatasetResponse{}, dto.ErrDatasetEmpty
	}
	return data, err
}

func (s *spkluService) GetWeights(ctx context.Context, userID string) (*entities.ScoreWeight, error) {
	return s.repository.GetWeights(ctx, userID)
}

func (s *spkluService) SaveWeights(ctx context.Context, userID string, req dto.WeightsRequest) (entities.ScoreWeight, error) {
	owner, err := uuid.Parse(userID)
	if err != nil {
		return entities.ScoreWeight{}, err
	}
	weights := entities.ScoreWeight{UserID: owner, Market: *req.Market, Invest: *req.Invest}
	return weights, s.repository.SaveWeights(ctx, weights)
}

func (s *spkluService) ResetWeights(ctx context.Context, userID string) error {
	return s.repository.DeleteWeights(ctx, userID)
}

func (s *spkluService) GetScenarios(ctx context.Context, userID string) ([]entities.SimulationScenario, error) {
	return s.repository.GetScenarios(ctx, userID)
}

func (s *spkluService) CreateScenario(ctx context.Context, userID string, req dto.ScenarioRequest) (entities.SimulationScenario, error) {
	owner, err := uuid.Parse(userID)
	if err != nil {
		return entities.SimulationScenario{}, err
	}
	exists, err := s.repository.RegionExists(ctx, req.RegionID)
	if err != nil {
		return entities.SimulationScenario{}, err
	}
	if !exists {
		return entities.SimulationScenario{}, dto.ErrRegionNotFound
	}
	return s.repository.CreateScenario(ctx, entities.SimulationScenario{
		UserID:        owner,
		RegionID:      req.RegionID,
		Name:          req.Name,
		StationType:   req.StationType,
		Lat:           req.Lat,
		Lng:           req.Lng,
		Dc:            req.Dc,
		Ac:            req.Ac,
		MarginRp:      req.MarginRp,
		InvestBillion: req.InvestBillion,
		Score:         req.Score,
		PaybackYears:  req.PaybackYears,
		Place:         req.Place,
	})
}

func (s *spkluService) DeleteScenario(ctx context.Context, userID string, id string) error {
	if _, err := uuid.Parse(id); err != nil {
		return dto.ErrScenarioNotFound
	}
	deleted, err := s.repository.DeleteScenario(ctx, userID, id)
	if err == nil && !deleted {
		return dto.ErrScenarioNotFound
	}
	return err
}
