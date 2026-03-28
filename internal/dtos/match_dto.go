package dtos

import (
	"football-team-manager/internal/models"
	"time"

	"github.com/google/uuid"
)

type MatchRequest struct {
	HostTeamId   uuid.UUID           `json:"host_team_id"`
	GuessTeamId  uuid.UUID           `json:"guess_team_id"`
	Date         time.Time           `json:"date"`
	Status       models.MatchStatus  `json:"status"`
	HostScore    int                 `json:"host_score"`
	GuessScore   int                 `json:"guess_score"`
	ResultStatus models.ResultStatus `json:"result_status"`
	TotalMinutes int                 `json:"total_minutes"`
}

type MatchEventRequest struct {
	MatchID     uuid.UUID        `json:"match_id"`
	TeamID      uuid.UUID        `json:"team_id"`
	PlayerID    uuid.UUID        `json:"player_id"`
	EventType   models.EventType `json:"event_type"`
	Minute      int              `json:"minute"`
	Description string           `json:"description"`
}

type MatchResponse struct {
	ID           uuid.UUID           `json:"id" gorm:"type:uuid;primaryKey"`
	HostTeamId   uuid.UUID           `json:"host_team_id" gorm:"type:uuid;foreignKey:HostTeamId"`
	GuessTeamId  uuid.UUID           `json:"guess_team_id" gorm:"type:uuid;foreignKey:GuessTeamId"`
	Date         time.Time           `json:"date"`
	Status       models.MatchStatus  `json:"status"`
	HostScore    int                 `json:"host_score" gorm:"default:0"`
	GuessScore   int                 `json:"guess_score" gorm:"default:0"`
	ResultStatus models.ResultStatus `json:"result_status"`
	TotalMinutes int                 `json:"total_minutes" gorm:"default:0"`
	models.BasicDate

	HostTeam struct {
		models.Team
		TotalWins int `json:"total_wins"`
	} `json:"host_team"`
	GuessTeam struct {
		models.Team
		TotalWins int `json:"total_wins"`
	} `json:"guess_team"`
	Events    []models.MatchEvent    `json:"events"`
	TopPlayer models.TeamPlayerScore `json:"top_player"`
}

type MatchQuery struct {
	Status    string `form:"status"`
	StartDate string `form:"start_date"`
	EndDate   string `form:"end_date"`
}

type MatchEventQuery struct {
	Match     string `form:"match"`
	SortBy    string `form:"sort_by"`
	SortOrder string `form:"sort_order"`
}

func ToResponse(item models.Match, hostWins int, guessWins int, topScorer models.TeamPlayerScore) MatchResponse {
	result := MatchResponse{
		ID:           item.ID,
		HostTeamId:   item.HostTeamId,
		GuessTeamId:  item.GuessTeamId,
		Date:         item.Date,
		Status:       item.Status,
		HostScore:    item.HostScore,
		GuessScore:   item.GuessScore,
		ResultStatus: item.ResultStatus,
		TotalMinutes: item.TotalMinutes,
		BasicDate: models.BasicDate{
			CreatedAt: item.BasicDate.CreatedAt,
			UpdatedAt: item.BasicDate.UpdatedAt,
		},
		HostTeam: struct {
			models.Team
			TotalWins int `json:"total_wins"`
		}{Team: item.HostTeam, TotalWins: hostWins},
		GuessTeam: struct {
			models.Team
			TotalWins int `json:"total_wins"`
		}{Team: item.GuessTeam, TotalWins: guessWins},
		Events:    item.Events,
		TopPlayer: topScorer,
	}

	return result
}
