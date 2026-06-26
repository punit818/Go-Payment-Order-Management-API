package service

import (
	"context"
	"strings"

	"payment-order-api/internal/auth"
	"payment-order-api/internal/model"
	"payment-order-api/internal/repository"
)

type AuthService struct {
	users repository.UserRepository
	auth  *auth.Service
}

func NewAuthService(users repository.UserRepository, authSvc *auth.Service) *AuthService {
	return &AuthService{users: users, auth: authSvc}
}

func (s *AuthService) Register(ctx context.Context, req model.RegisterRequest) (model.TokenResponse, error) {
	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		return model.TokenResponse{}, err
	}
	user, err := s.users.CreateUser(ctx, model.User{
		Name:         strings.TrimSpace(req.Name),
		Email:        strings.ToLower(strings.TrimSpace(req.Email)),
		PasswordHash: hash,
	})
	if err != nil {
		return model.TokenResponse{}, err
	}
	token, err := s.auth.GenerateToken(user.ID, user.Email)
	return model.TokenResponse{Token: token}, err
}

func (s *AuthService) Login(ctx context.Context, req model.LoginRequest) (model.TokenResponse, error) {
	user, err := s.users.GetUserByEmail(ctx, strings.ToLower(strings.TrimSpace(req.Email)))
	if err != nil {
		return model.TokenResponse{}, err
	}
	if !auth.CheckPassword(user.PasswordHash, req.Password) {
		return model.TokenResponse{}, repository.ErrNotFound
	}
	token, err := s.auth.GenerateToken(user.ID, user.Email)
	return model.TokenResponse{Token: token}, err
}
