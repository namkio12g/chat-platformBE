package repositories

import (
	"errors"
	"sync"
	"time"

	"chat-platform-be/internal/models"
	"github.com/google/uuid"
)

type UserRepository interface {
	Create(email, username string) (*models.User, error)
	GetByID(id string) (*models.User, error)
	List() ([]*models.User, error)
}

type InMemoryUserRepository struct {
	mu    sync.RWMutex
	users map[string]*models.User
}

func NewInMemoryUserRepository() *InMemoryUserRepository {
	return &InMemoryUserRepository{users: make(map[string]*models.User)}
}

func (r *InMemoryUserRepository) Create(email, username string) (*models.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	id := uuid.NewString()
	u := &models.User{ID: id, Email: email, Username: username, CreatedAt: time.Now().UTC()}
	r.users[id] = u
	return u, nil
}

func (r *InMemoryUserRepository) GetByID(id string) (*models.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if u, ok := r.users[id]; ok {
		return u, nil
	}
	return nil, errors.New("user not found")
}

func (r *InMemoryUserRepository) List() ([]*models.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	res := make([]*models.User, 0, len(r.users))
	for _, u := range r.users {
		res = append(res, u)
	}
	return res, nil
}




