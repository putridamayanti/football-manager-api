package repositories

import (
	"context"
	"football-team-manager/internal/dtos"
	"football-team-manager/internal/models"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type MatchRepository struct {
	db *gorm.DB
}

func NewMatchRepository(db *gorm.DB) *MatchRepository {
	return &MatchRepository{
		db: db,
	}
}

func (r *MatchRepository) FindAll(ctx context.Context, filter dtos.MatchQuery) ([]models.Match, error) {
	var results []models.Match

	query := r.db.WithContext(ctx).
		Preload("Events").
		Preload("HostTeam").
		Preload("GuessTeam").
		Where("deleted_at is NULL")

	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}

	var startDate, endDate *time.Time
	if filter.StartDate != "" {
		t, err := time.Parse("2006-01-02", filter.StartDate)
		if err == nil {
			startDate = &t
		}
	}

	if filter.EndDate != "" {
		t, err := time.Parse("2006-01-02", filter.EndDate)
		if err == nil {
			t = t.Add(23*time.Hour + 59*time.Minute + 59*time.Second)
			endDate = &t
		}
	}

	if startDate != nil && endDate != nil {
		query = query.Where("date BETWEEN ? AND ?", *startDate, *endDate)
	}

	err := query.Find(&results).Error

	return results, err
}

func (r *MatchRepository) FindHostTeamWinMatches(ctx context.Context, teamId uuid.UUID) ([]models.Match, error) {
	var results []models.Match
	err := r.db.WithContext(ctx).
		Where("host_team_id = ?", teamId).
		Where("result_status = ?", models.HostWinResultStatus).
		Find(&results).Error

	return results, err
}

func (r *MatchRepository) FindGuessTeamWinMatches(ctx context.Context, teamId uuid.UUID) ([]models.Match, error) {
	var results []models.Match
	err := r.db.WithContext(ctx).
		Or("guess_team_id = ?", teamId).
		Where("result_status = ?", models.GuessWinResultStatus).
		Find(&results).Error

	return results, err
}

func (r *MatchRepository) FindTopScorer(ctx context.Context, matchId uuid.UUID) (*models.TeamPlayerScore, error) {
	var result models.TeamPlayerScore

	err := r.db.WithContext(ctx).
		Table("match_events").
		Select(`
			match_events.player_id,
			team_players.name as player_name,
			COUNT(*) as total_goals
		`).
		Joins("JOIN team_players ON match_events.player_id = team_players.id").
		Where("match_events.event_type = ? AND match_events.match_id = ?", "GOAL", matchId).
		Group("match_events.player_id, team_players.name").
		Order("total_goals DESC").
		Limit(1).
		Scan(&result).Error
	if err != nil {
		return nil, err
	}

	return &result, err
}

func (r *MatchRepository) FindById(ctx context.Context, id uuid.UUID) (*models.Match, error) {
	var item models.Match

	query := r.db.WithContext(ctx)

	err := query.
		Preload("Events").
		Preload("HostTeam").
		Preload("GuessTeam").
		First(&item, id).Error
	return &item, err
}

func (r *MatchRepository) Create(ctx context.Context, request models.Match) error {
	err := r.db.WithContext(ctx).Create(&request).Error
	return err
}

func (r *MatchRepository) Update(ctx context.Context, request models.Match) (models.Match, error) {
	err := r.db.WithContext(ctx).Save(&request).Error
	return request, err
}

func (r *MatchRepository) Delete(ctx context.Context, request models.Match) error {
	now := time.Now()
	request.DeletedAt = &now
	err := r.db.WithContext(ctx).Save(&request).Error
	return err
}
