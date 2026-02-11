package service

import (
	"context"
	"telegram-bot-service/internal/repository"
)

type UserService struct {
	repo *repository.UserRepository
}

func NewUserService(repo *repository.UserRepository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) RegisterUser(
	ctx context.Context,
	telegramID,
	telegramChatID int64,
) (*repository.User, error) {

	return s.repo.Create(ctx, telegramID, telegramChatID)
}
