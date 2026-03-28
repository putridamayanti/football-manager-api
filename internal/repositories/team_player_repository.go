package repositories

import (
	"context"
	"football-team-manager/internal/models"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type TeamPlayerRepository struct {
	db *gorm.DB
}

func NewTeamPlayerRepository(db *gorm.DB) *TeamPlayerRepository {
	return &TeamPlayerRepository{
		db: db,
	}
}

func (r *TeamPlayerRepository) FindAll(ctx context.Context) ([]models.TeamPlayer, error) {
	var results []models.TeamPlayer
	err := r.db.WithContext(ctx).
		Where("deleted_at is NULL").
		Find(&results).Error

	return results, err
}

func (r *TeamPlayerRepository) FindById(ctx context.Context, id uuid.UUID) (*models.TeamPlayer, error) {
	var item models.TeamPlayer
	err := r.db.WithContext(ctx).First(&item, id).Error
	return &item, err
}

func (r *TeamPlayerRepository) Create(ctx context.Context, request models.TeamPlayer) error {
	err := r.db.WithContext(ctx).Create(&request).Error
	return err
}

func (r *TeamPlayerRepository) Update(ctx context.Context, request models.TeamPlayer) (models.TeamPlayer, error) {
	err := r.db.WithContext(ctx).Save(&request).Error
	return request, err
}

func (r *TeamPlayerRepository) Delete(ctx context.Context, request models.TeamPlayer) error {
	now := time.Now()
	request.DeletedAt = &now
	err := r.db.WithContext(ctx).Save(&request).Error
	return err
}
