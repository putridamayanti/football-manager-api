package services

import (
	"context"
	"football-team-manager/internal/dtos"
	"football-team-manager/internal/models"
	"football-team-manager/internal/repositories"
	"time"

	"github.com/google/uuid"
)

type MatchEventService struct {
	repository repositories.MatchEventRepository
}

func NewMatchEventService(repo repositories.MatchEventRepository) *MatchEventService {
	return &MatchEventService{
		repository: repo,
	}
}

func (s *MatchEventService) FindAll(ctx context.Context, filter dtos.MatchEventQuery) ([]models.MatchEvent, error) {
	return s.repository.FindAll(ctx, filter)
}

func (s *MatchEventService) FindByID(ctx context.Context, idStr string) (*models.MatchEvent, error) {
	id, err := uuid.Parse(idStr)
	if err != nil {
		return nil, err
	}

	return s.repository.FindById(ctx, id)
}

func (s *MatchEventService) Create(ctx context.Context, request dtos.MatchEventRequest) (*models.MatchEvent, error) {
	event := models.MatchEvent{
		ID:          uuid.New(),
		MatchID:     request.MatchID,
		TeamID:      request.TeamID,
		PlayerID:    request.PlayerID,
		EventType:   request.EventType,
		Minute:      request.Minute,
		Description: request.Description,
		BasicDate: models.BasicDate{
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
	}

	err := s.repository.Create(ctx, event)
	if err != nil {
		return nil, err
	}

	return &event, nil
}

func (s *MatchEventService) Update(ctx context.Context, request models.MatchEvent) (models.MatchEvent, error) {
	return s.repository.Update(ctx, request)
}

func (s *MatchEventService) Delete(ctx context.Context, idStr string) error {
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
