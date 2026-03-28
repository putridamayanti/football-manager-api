package repositories

import (
	"context"
	"football-team-manager/internal/dtos"
	"football-team-manager/internal/models"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type MatchEventRepository struct {
	db *gorm.DB
}

func NewMatchEventRepository(db *gorm.DB) *MatchEventRepository {
	return &MatchEventRepository{
		db: db,
	}
}

func (r *MatchEventRepository) FindAll(ctx context.Context, filter dtos.MatchEventQuery) ([]models.MatchEvent, error) {
	var results []models.MatchEvent

	query := r.db.WithContext(ctx).
		Where("deleted_at is NULL")

	if filter.Match != "" {
		query = query.Where("match_id = ?", filter.Match)
	}

	if filter.SortBy != "" && filter.SortOrder != "" {
		query = query.Order(filter.SortBy + " " + filter.SortOrder)
	}

	err := query.Find(&results).Error

	return results, err
}

func (r *MatchEventRepository) FindById(ctx context.Context, id uuid.UUID) (*models.MatchEvent, error) {
	var item models.MatchEvent

	query := r.db.WithContext(ctx)

	err := query.First(&item, id).Error
	return &item, err
}

func (r *MatchEventRepository) Create(ctx context.Context, request models.MatchEvent) error {
	err := r.db.WithContext(ctx).Create(&request).Error
	return err
}

func (r *MatchEventRepository) Update(ctx context.Context, request models.MatchEvent) (models.MatchEvent, error) {
	err := r.db.WithContext(ctx).Save(&request).Error
	return request, err
}

func (r *MatchEventRepository) Delete(ctx context.Context, request models.MatchEvent) error {
	now := time.Now()
	request.DeletedAt = &now
	err := r.db.WithContext(ctx).Save(&request).Error
	return err
}
