package services

import (
	"context"
	"football-team-manager/internal/dtos"
	"football-team-manager/internal/models"
	"football-team-manager/internal/repositories"
	"time"

	"github.com/google/uuid"
)

type MatchService struct {
	repository repositories.MatchRepository
}

func NewMatchService(repo repositories.MatchRepository) *MatchService {
	return &MatchService{
		repository: repo,
	}
}

func (s *MatchService) FindAll(ctx context.Context, filter *dtos.MatchQuery) ([]models.Match, error) {
	return s.repository.FindAll(ctx, *filter)
}

func (s *MatchService) FindByID(ctx context.Context, idStr string) (*models.Match, error) {
	id, err := uuid.Parse(idStr)
	if err != nil {
		return nil, err
	}

	return s.repository.FindById(ctx, id)
}

func (s *MatchService) FindWithReport(ctx context.Context, idStr string) (*dtos.MatchResponse, error) {
	id, err := uuid.Parse(idStr)
	if err != nil {
		return nil, err
	}

	item, err := s.repository.FindById(ctx, id)
	if err != nil {
		return nil, err
	}

	hostWins, _ := s.repository.FindHostTeamWinMatches(ctx, item.HostTeamId)
	guessWins, _ := s.repository.FindGuessTeamWinMatches(ctx, item.GuessTeamId)

	topScorer, _ := s.repository.FindTopScorer(ctx, item.ID)

	result := dtos.ToResponse(*item, len(hostWins), len(guessWins), *topScorer)

	return &result, nil
}

func (s *MatchService) Create(ctx context.Context, request dtos.MatchRequest) (*models.Match, error) {
	payload := models.Match{
		ID:           uuid.New(),
		HostTeamId:   request.HostTeamId,
		GuessTeamId:  request.GuessTeamId,
		Date:         request.Date,
		Status:       request.Status,
		HostScore:    request.HostScore,
		GuessScore:   request.GuessScore,
		ResultStatus: request.ResultStatus,
		TotalMinutes: request.TotalMinutes,
		BasicDate: models.BasicDate{
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
	}

	err := s.repository.Create(ctx, payload)
	if err != nil {
		return nil, err
	}

	match, err := s.repository.FindById(ctx, payload.ID)
	if err != nil {
		return nil, err
	}

	return match, nil
}

func (s *MatchService) Update(ctx context.Context, request models.Match) (models.Match, error) {
	return s.repository.Update(ctx, request)
}

func (s *MatchService) Delete(ctx context.Context, idStr string) error {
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
