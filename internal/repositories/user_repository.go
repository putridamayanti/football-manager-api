package repositories

import (
	"context"
	"football-team-manager/internal/models"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{
		db: db,
	}
}

func (r *UserRepository) FindAll(ctx context.Context) ([]models.User, error) {
	var users []models.User
	err := r.db.WithContext(ctx).
		Where("deleted_at is NULL").
		Find(&users).Error

	return users, err
}

func (r *UserRepository) FindById(ctx context.Context, id uuid.UUID) (*models.User, error) {
	var user models.User
	err := r.db.WithContext(ctx).
		Where("deleted_at is NULL").
		First(&user, id).Error
	return &user, err
}

func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*models.User, error) {
	var user models.User
	err := r.db.WithContext(ctx).
		Where("email_address = ?", email).
		Where("deleted_at is NULL").
		First(&user).Error
	return &user, err
}

func (r *UserRepository) Create(ctx context.Context, request models.User) error {
	err := r.db.WithContext(ctx).Create(&request).Error
	return err
}

func (r *UserRepository) Update(ctx context.Context, request models.User) (models.User, error) {
	err := r.db.WithContext(ctx).Save(&request).Error
	return request, err
}

func (r *UserRepository) Delete(ctx context.Context, request models.User) error {
	now := time.Now()
	request.DeletedAt = &now
	err := r.db.WithContext(ctx).Save(&request).Error
	return err
}
