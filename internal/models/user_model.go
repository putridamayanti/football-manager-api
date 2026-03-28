package models

import "github.com/google/uuid"

type UserRole string

const (
	AdminRole   UserRole = "ADMIN"
	PlayerRole  UserRole = "PLAYER"
	ManagerRole UserRole = "MANAGER"
)

type User struct {
	ID           uuid.UUID `json:"id" gorm:"type:uuid;primaryKey"`
	Name         string    `json:"name"`
	EmailAddress string    `json:"email_address"`
	Password     string    `json:"-"`
	Role         UserRole  `json:"role"`
	BasicDate
}
