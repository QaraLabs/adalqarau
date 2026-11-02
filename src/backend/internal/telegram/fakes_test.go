package telegram_test

import (
	"context"
	"errors"
	"sync"
	"time"

	telegrammodel "github.com/QaraLabs/adalqarau/src/backend/internal/model/telegram"
)

// fakeKeyValueStore keeps values in memory. Like the PostgreSQL store, a missing
// key reads as an empty string rather than an error. It does not expire entries:
// the connect code carries its own expiry.
type fakeKeyValueStore struct {
	mu      sync.Mutex
	values  map[string]string
	ttls    map[string]time.Duration
	failSet error
}

func newFakeKeyValueStore() *fakeKeyValueStore {
	return &fakeKeyValueStore{values: map[string]string{}, ttls: map[string]time.Duration{}}
}

func (s *fakeKeyValueStore) Set(_ context.Context, key string, value any, expiration time.Duration) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.failSet != nil {
		return s.failSet
	}
	text, ok := value.(string)
	if !ok {
		return errors.New("fake key-value store holds strings")
	}
	s.values[key] = text
	s.ttls[key] = expiration
	return nil
}

func (s *fakeKeyValueStore) Get(_ context.Context, key string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.values[key], nil
}

func (s *fakeKeyValueStore) Delete(_ context.Context, key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.values, key)
	delete(s.ttls, key)
	return nil
}

func (s *fakeKeyValueStore) ttl(key string) (time.Duration, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	ttl, found := s.ttls[key]
	return ttl, found
}

// fakeRepository is the telegram columns of the users table.
type fakeRepository struct {
	mu    sync.Mutex
	users map[string]*telegrammodel.PersistedUser
}

func newFakeRepository(users ...telegrammodel.PersistedUser) *fakeRepository {
	repo := &fakeRepository{users: map[string]*telegrammodel.PersistedUser{}}
	for _, user := range users {
		repo.users[user.Username] = &user
	}
	return repo
}

func (r *fakeRepository) GetUserByUsername(_ context.Context, username string) (*telegrammodel.PersistedUser, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	user, found := r.users[username]
	if !found {
		return nil, errors.New("no such user")
	}
	stored := *user
	return &stored, nil
}

func (r *fakeRepository) UpdateUserTelegramID(_ context.Context, username string, telegramID int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if user, found := r.users[username]; found {
		user.TelegramID = &telegramID
	}
	return nil
}
