package repository

import (
	"context"
	"database/sql"

	"github.com/spark-ngyn/backend/database/entities"
	"github.com/spark-ngyn/backend/modules/spklu/dto"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type (
	SpkluRepository interface {
		GetDataset(ctx context.Context) (dto.DatasetResponse, error)
		RegionExists(ctx context.Context, id string) (bool, error)
		// GetWeights returns nil when the user never changed the default weights.
		GetWeights(ctx context.Context, userID string) (*entities.ScoreWeight, error)
		SaveWeights(ctx context.Context, weights entities.ScoreWeight) error
		DeleteWeights(ctx context.Context, userID string) error
		GetScenarios(ctx context.Context, userID string) ([]entities.SimulationScenario, error)
		CreateScenario(ctx context.Context, scenario entities.SimulationScenario) (entities.SimulationScenario, error)
		// DeleteScenario only touches the user's own scenario and reports whether one was removed.
		DeleteScenario(ctx context.Context, userID string, id string) (bool, error)
	}

	spkluRepository struct {
		db *gorm.DB
	}
)

func NewSpkluRepository(db *gorm.DB) SpkluRepository {
	return &spkluRepository{db: db}
}

func (r *spkluRepository) GetDataset(ctx context.Context) (dto.DatasetResponse, error) {
	var data dto.DatasetResponse
	// One transaction, so a seeding run in between cannot mix old and new rows
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Order("as_of DESC").Take(&data.Snapshot).Error; err != nil {
			return err
		}
		queries := []struct {
			order string
			rows  any
		}{
			{"month", &data.MonthlyMetrics},
			{"sort_order", &data.Provinces},
			{"sort_order", &data.PriorityAreas},
			{"sort_order", &data.Regions},
			{"id", &data.Pois},
			{"id", &data.Roads},
			{"id", &data.Substations},
			{"id", &data.Feeders},
			{"id", &data.Candidates},
			{"id", &data.Stations},
		}
		for _, q := range queries {
			if err := tx.Order(q.order).Find(q.rows).Error; err != nil {
				return err
			}
		}
		return nil
	}, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	return data, err
}

func (r *spkluRepository) RegionExists(ctx context.Context, id string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&entities.Region{}).Where("id = ?", id).Count(&count).Error
	return count > 0, err
}

func (r *spkluRepository) GetWeights(ctx context.Context, userID string) (*entities.ScoreWeight, error) {
	var rows []entities.ScoreWeight
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).Limit(1).Find(&rows).Error
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	return &rows[0], nil
}

func (r *spkluRepository) SaveWeights(ctx context.Context, weights entities.ScoreWeight) error {
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "user_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"market", "invest", "updated_at"}),
	}).Create(&weights).Error
}

func (r *spkluRepository) DeleteWeights(ctx context.Context, userID string) error {
	return r.db.WithContext(ctx).Where("user_id = ?", userID).Delete(&entities.ScoreWeight{}).Error
}

func (r *spkluRepository) GetScenarios(ctx context.Context, userID string) ([]entities.SimulationScenario, error) {
	scenarios := []entities.SimulationScenario{}
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).Order("created_at DESC").Find(&scenarios).Error
	return scenarios, err
}

func (r *spkluRepository) CreateScenario(ctx context.Context, scenario entities.SimulationScenario) (entities.SimulationScenario, error) {
	err := r.db.WithContext(ctx).Create(&scenario).Error
	return scenario, err
}

func (r *spkluRepository) DeleteScenario(ctx context.Context, userID string, id string) (bool, error) {
	res := r.db.WithContext(ctx).Where("id = ? AND user_id = ?", id, userID).Delete(&entities.SimulationScenario{})
	return res.RowsAffected > 0, res.Error
}
