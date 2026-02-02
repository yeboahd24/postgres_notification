package service

import (
	"context"
	"fmt"

	"pg-notify-poc/internal/model"
	"pg-notify-poc/internal/repository"
)

type UserService interface {
	Create(ctx context.Context, req model.CreateUserRequest) (*model.User, error)
}

type userService struct {
	repo         repository.UserRepository
	notification NotificationService
}

func NewUser(repo repository.UserRepository, notification NotificationService) UserService {
	return &userService{
		repo:         repo,
		notification: notification,
	}
}

func (s *userService) Create(ctx context.Context, req model.CreateUserRequest) (*model.User, error) {
	user, err := s.repo.Create(ctx, req.Name, req.Email)
	if err != nil {
		return nil, fmt.Errorf("create user: %w", err)
	}

	return user, nil
}