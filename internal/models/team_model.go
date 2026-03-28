package models

import (
	"github.com/google/uuid"
)

type PlayerPosition string

const (
	GoalKeeperPosition PlayerPosition = "GOAL_KEEPER"
	DefenderPosition   PlayerPosition = "DEFENDER"
	ForwardsPosition   PlayerPosition = "FORWARDS"
)

type Team struct {
	ID              uuid.UUID `json:"id" gorm:"type:uuid;primaryKey"`
	Name            string    `json:"name" binding:"required"`
	Logo            string    `json:"logo"`
	EstablishedYear int       `json:"established_year"`
	Address         string    `json:"address"`
	City            string    `json:"city"`
	BasicDate

	Players []TeamPlayer `json:"players" gorm:"foreignKey:TeamId;references:ID"`
}

type TeamPlayer struct {
	ID           uuid.UUID      `json:"id" gorm:"type:uuid;primaryKey"`
	TeamId       uuid.UUID      `json:"team_id" gorm:"type:uuid;not null;foreignKey:TeamId;uniqueIndex:idx_team_player_number"`
	Name         string         `json:"name"`
	Height       int            `json:"height"`
	Weight       int            `json:"weight"`
	Position     PlayerPosition `json:"position"`
	PlayerNumber int            `json:"player_number" gorm:"type:integer;not null;uniqueIndex:idx_team_player_number"`
	BasicDate
}

type TeamPlayerScore struct {
	PlayerId   uuid.UUID `json:"player_id"`
	PlayerName string    `json:"player_name"`
	TotalGoals int64     `json:"total_goals"`
}
