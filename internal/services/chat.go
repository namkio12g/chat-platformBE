package services

import (
	"chat-platform-be/internal/models"
	"chat-platform-be/internal/repositories"
)

type ChatService struct {
	repo repositories.ChatRepository
}

func NewChatService(repo repositories.ChatRepository) *ChatService {
	return &ChatService{repo: repo}
}

func (s *ChatService) CreateRoom(name string) (*models.Room, error) {
	return s.repo.CreateRoom(name)
}

func (s *ChatService) ListRooms() ([]*models.Room, error) {
	return s.repo.ListRooms()
}

func (s *ChatService) CreateMessage(roomID, senderID, content string) (*models.Message, error) {
	return s.repo.CreateMessage(roomID, senderID, content)
}

func (s *ChatService) ListMessages(roomID string) ([]*models.Message, error) {
	return s.repo.ListMessages(roomID)
}




