package services

import (
	"chat-platform-be/internal/models"
	"chat-platform-be/internal/repositories"
)

type UserService struct {
	repo repositories.UserRepository
}

func NewUserService(repo repositories.UserRepository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) CreateUser(email, username string) (*models.User, error) {
	return s.repo.Create(email, username)
}

func (s *UserService) GetUser(id string) (*models.User, error) {
	return s.repo.GetByID(id)
}

func (s *UserService) ListUsers() ([]*models.User, error) {
	return s.repo.List()
}




