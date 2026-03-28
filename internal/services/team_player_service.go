package services

import (
	"context"
	"errors"
	"football-team-manager/internal/dtos"
	"football-team-manager/internal/models"
	"football-team-manager/internal/repositories"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
)

type TeamPlayerService struct {
	repository repositories.TeamPlayerRepository
}

func NewTeamPlayerService(repo repositories.TeamPlayerRepository) *TeamPlayerService {
	return &TeamPlayerService{
		repository: repo,
	}
}

func (s *TeamPlayerService) FindAll(ctx context.Context) ([]models.TeamPlayer, error) {
	return s.repository.FindAll(ctx)
}

func (s *TeamPlayerService) FindByID(ctx context.Context, idStr string) (*models.TeamPlayer, error) {
	id, err := uuid.Parse(idStr)
	if err != nil {
		return nil, err
	}

	return s.repository.FindById(ctx, id)
}

func (s *TeamPlayerService) Create(ctx context.Context, request dtos.TeamPlayerRequest) (*models.TeamPlayer, error) {
	TeamPlayer := models.TeamPlayer{
		ID:           uuid.New(),
		TeamId:       request.TeamId,
		Name:         request.Name,
		Height:       request.Height,
		Weight:       request.Weight,
		Position:     request.Position,
		PlayerNumber: request.PlayerNumber,
		BasicDate: models.BasicDate{
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
	}

	err := s.repository.Create(ctx, TeamPlayer)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, errors.New("Player Number already exists in the team")
		}
		return nil, err
	}

	return &TeamPlayer, nil
}

func (s *TeamPlayerService) Update(ctx context.Context, request models.TeamPlayer) (models.TeamPlayer, error) {
	return s.repository.Update(ctx, request)
}

func (s *TeamPlayerService) Delete(ctx context.Context, idStr string) error {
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
