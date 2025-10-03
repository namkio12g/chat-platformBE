package repositories

import (
	"errors"
	"sync"
	"time"

	"chat-platform-be/internal/models"
	"github.com/google/uuid"
)

type ChatRepository interface {
	CreateRoom(name string) (*models.Room, error)
	ListRooms() ([]*models.Room, error)
	CreateMessage(roomID, senderID, content string) (*models.Message, error)
	ListMessages(roomID string) ([]*models.Message, error)
}

type InMemoryChatRepository struct {
	mu       sync.RWMutex
	rooms    map[string]*models.Room
	messages map[string][]*models.Message // key: roomID
}

func NewInMemoryChatRepository() *InMemoryChatRepository {
	return &InMemoryChatRepository{
		rooms:    make(map[string]*models.Room),
		messages: make(map[string][]*models.Message),
	}
}

func (r *InMemoryChatRepository) CreateRoom(name string) (*models.Room, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	id := uuid.NewString()
	room := &models.Room{ID: id, Name: name, CreatedAt: time.Now().UTC()}
	r.rooms[id] = room
	return room, nil
}

func (r *InMemoryChatRepository) ListRooms() ([]*models.Room, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	res := make([]*models.Room, 0, len(r.rooms))
	for _, rm := range r.rooms {
		res = append(res, rm)
	}
	return res, nil
}

func (r *InMemoryChatRepository) CreateMessage(roomID, senderID, content string) (*models.Message, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.rooms[roomID]; !ok {
		return nil, errors.New("room not found")
	}
	m := &models.Message{ID: uuid.NewString(), RoomID: roomID, SenderID: senderID, Content: content, CreatedAt: time.Now().UTC()}
	r.messages[roomID] = append(r.messages[roomID], m)
	return m, nil
}

func (r *InMemoryChatRepository) ListMessages(roomID string) ([]*models.Message, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if _, ok := r.rooms[roomID]; !ok {
		return nil, errors.New("room not found")
	}
	msgs := r.messages[roomID]
	// Return a shallow copy to avoid external mutation
	out := make([]*models.Message, len(msgs))
	copy(out, msgs)
	return out, nil
}




