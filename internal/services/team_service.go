package services

import (
	"context"
	"football-team-manager/internal/dtos"
	"football-team-manager/internal/models"
	"football-team-manager/internal/repositories"
	"time"

	"github.com/google/uuid"
)

type TeamService struct {
	repository repositories.TeamRepository
}

func NewTeamService(repo repositories.TeamRepository) *TeamService {
	return &TeamService{
		repository: repo,
	}
}

func (s *TeamService) FindAll(ctx context.Context) ([]models.Team, error) {
	return s.repository.FindAll(ctx)
}

func (s *TeamService) FindByID(ctx context.Context, idStr string) (*models.Team, error) {
	id, err := uuid.Parse(idStr)
	if err != nil {
		return nil, err
	}

	return s.repository.FindById(ctx, id)
}

func (s *TeamService) Create(ctx context.Context, request dtos.TeamRequest) (*models.Team, error) {
	Team := models.Team{
		ID:              uuid.New(),
		Name:            request.Name,
		Logo:            request.Logo,
		EstablishedYear: request.EstablishedYear,
		Address:         request.Address,
		City:            request.City,
		BasicDate: models.BasicDate{
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
	}

	err := s.repository.Create(ctx, Team)
	if err != nil {
		return nil, err
	}

	return &Team, nil
}

func (s *TeamService) Update(ctx context.Context, request models.Team) (models.Team, error) {
	return s.repository.Update(ctx, request)
}

func (s *TeamService) Delete(ctx context.Context, idStr string) error {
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
