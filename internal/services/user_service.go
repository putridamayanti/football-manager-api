package services

import (
	"context"
	"football-team-manager/internal/dtos"
	"football-team-manager/internal/lib"
	"football-team-manager/internal/models"
	"football-team-manager/internal/repositories"
	"time"

	"github.com/google/uuid"
)

type UserService struct {
	repository repositories.UserRepository
}

func NewUserService(repo repositories.UserRepository) *UserService {
	return &UserService{
		repository: repo,
	}
}

func (s *UserService) FindAll(ctx context.Context) ([]models.User, error) {
	return s.repository.FindAll(ctx)
}

func (s *UserService) FindByID(ctx context.Context, idStr string) (*models.User, error) {
	id, err := uuid.Parse(idStr)
	if err != nil {
		return nil, err
	}

	return s.repository.FindById(ctx, id)
}

func (s *UserService) FindByEmail(ctx context.Context, email string) (*models.User, error) {
	return s.repository.FindByEmail(ctx, email)
}

func (s *UserService) Create(ctx context.Context, request dtos.UserRequest) (*models.User, error) {
	user := models.User{
		ID:           uuid.New(),
		Name:         request.Name,
		EmailAddress: request.Email,
		Password:     lib.HashAndSalt(request.Password),
		BasicDate: models.BasicDate{
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
	}

	err := s.repository.Create(ctx, user)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (s *UserService) Update(ctx context.Context, request models.User) (models.User, error) {
	return s.repository.Update(ctx, request)
}

func (s *UserService) Delete(ctx context.Context, idStr string) error {
	id, err := uuid.Parse(idStr)
	if err != nil {
		return err
	}

	item, err := s.repository.FindById(ctx, id)
	if err != nil {
		return err
	}

	return s.repository.Delete(ctx, *item)
}
