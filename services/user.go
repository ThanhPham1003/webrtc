package services

import (
	"chat-app-webrtc/models"
	"chat-app-webrtc/repositories"
	"context"
)

type UserService interface {
	Register(ctx context.Context, user *models.User) error
}

type userService struct {
	userRepository repositories.UserRepository
}

func ProvideUserService(userRepository repositories.UserRepository) UserService {
	return &userService{
		userRepository: userRepository,
	}
}

func (s *userService) Register(ctx context.Context, user *models.User) error {
	err := s.userRepository.Save(ctx, user)
	return err
}
