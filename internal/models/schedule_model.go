package models

import (
	"time"

	"github.com/google/uuid"
)

type EventType string
type MatchStatus string
type ResultStatus string

const (
	GoalEvent       EventType = "GOAL"
	YellowCardEvent EventType = "YELLOW_CARD"
	RedCardEvent    EventType = "RED_CARD"

	ScheduledMatch MatchStatus = "SCHEDULED"
	FinishedMatch  MatchStatus = "FINISHED"
	CancelledMatch MatchStatus = "CANCELLED"

	DrawResultStatus     ResultStatus = "DRAW"
	HostWinResultStatus  ResultStatus = "HOST_WIN"
	GuessWinResultStatus ResultStatus = "GUESS_WIN"
)

type Match struct {
	ID           uuid.UUID    `json:"id" gorm:"type:uuid;primaryKey"`
	HostTeamId   uuid.UUID    `json:"host_team_id" gorm:"type:uuid;foreignKey:HostTeamId"`
	GuessTeamId  uuid.UUID    `json:"guess_team_id" gorm:"type:uuid;foreignKey:GuessTeamId"`
	Date         time.Time    `json:"date"`
	Status       MatchStatus  `json:"status"`
	HostScore    int          `json:"host_score" gorm:"default:0"`
	GuessScore   int          `json:"guess_score" gorm:"default:0"`
	ResultStatus ResultStatus `json:"result_status"`
	TotalMinutes int          `json:"total_minutes" gorm:"default:0"`
	BasicDate

	HostTeam  Team         `json:"host_team" gorm:"foreignKey:HostTeamId;references:ID" binding:"-"`
	GuessTeam Team         `json:"guess_team" gorm:"foreignKey:GuessTeamId;references:ID" binding:"-"`
	Events    []MatchEvent `json:"events" gorm:"foreignKey:MatchId;references:ID" binding:"-"`
}

type MatchEvent struct {
	ID          uuid.UUID `json:"id" gorm:"type:uuid;primaryKey"`
	MatchID     uuid.UUID `json:"match_id" gorm:"type:uuid;foreignKey:MatchID"`
	TeamID      uuid.UUID `json:"team_id" gorm:"type:uuid;foreignKey:TeamID"`
	PlayerID    uuid.UUID `json:"player_id" gorm:"type:uuid;foreignKey:PlayerID"`
	EventType   EventType `json:"event_type"`
	Minute      int       `json:"minute"`
	Description string    `json:"description"`
	BasicDate
}
