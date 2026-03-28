package dtos

import (
	"football-team-manager/internal/models"

	"github.com/google/uuid"
)

type TeamRequest struct {
	Name            string `json:"name" form:"name" binding:"required"`
	Logo            string `json:"logo"`
	EstablishedYear int    `json:"established_year" form:"established_year"`
	Address         string `json:"address" form:"address"`
	City            string `json:"city" form:"city"`
}

type TeamPlayerRequest struct {
	TeamId       uuid.UUID             `json:"team_id"`
	Name         string                `json:"name"`
	Height       int                   `json:"height"`
	Weight       int                   `json:"weight"`
	Position     models.PlayerPosition `json:"position"`
	PlayerNumber int                   `json:"player_number"`
}
