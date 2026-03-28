package repositories

import (
	"context"
	"football-team-manager/internal/models"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type TeamRepository struct {
	db *gorm.DB
}

func NewTeamRepository(db *gorm.DB) *TeamRepository {
	return &TeamRepository{
		db: db,
	}
}

func (r *TeamRepository) FindAll(ctx context.Context) ([]models.Team, error) {
	var results []models.Team
	err := r.db.WithContext(ctx).
		Preload("Players").
		Where("deleted_at is NULL").
		Find(&results).Error

	return results, err
}

func (r *TeamRepository) FindById(ctx context.Context, id uuid.UUID) (*models.Team, error) {
	var item models.Team
	err := r.db.WithContext(ctx).
		Preload("Players").
		Where("deleted_at is NULL").
		First(&item, id).Error
	return &item, err
}

func (r *TeamRepository) Create(ctx context.Context, request models.Team) error {
	err := r.db.WithContext(ctx).Create(&request).Error
	return err
}

func (r *TeamRepository) Update(ctx context.Context, request models.Team) (models.Team, error) {
	err := r.db.WithContext(ctx).Save(&request).Error
	return request, err
}

func (r *TeamRepository) Delete(ctx context.Context, request models.Team) error {
	now := time.Now()
	request.DeletedAt = &now
	err := r.db.WithContext(ctx).Save(&request).Error
	return err
}
