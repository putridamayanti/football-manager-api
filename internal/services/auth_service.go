package services

import (
	"context"
	"errors"
	"football-team-manager/internal/dtos"
	"football-team-manager/internal/lib"
	"football-team-manager/internal/repositories"
	"time"
)

type AuthService struct {
	repository repositories.UserRepository
}

func NewAuthService(repository repositories.UserRepository) *AuthService {
	return &AuthService{repository: repository}
}

func (s *AuthService) Login(ctx context.Context, request dtos.LoginRequest) (*string, error) {
	user, err := s.repository.FindByEmail(ctx, request.Email)
	if err != nil {
		return nil, errors.New("account not found")
	}

	verify := lib.ComparePassword(user.Password, request.Password)
	if !verify {
		return nil, errors.New("invalid password")
	}

	expiresAt := time.Now().Add(7 * 24 * time.Hour)
	token, err := lib.GenerateToken(user.EmailAddress, expiresAt)
	if err != nil || token == nil {
		return nil, errors.New("invalid token")
	}

	return token, nil
}
