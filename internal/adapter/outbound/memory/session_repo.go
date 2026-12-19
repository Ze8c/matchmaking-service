package memory

import (
	"context"
	"sync"

	"matchmaking/internal/domain/session"
)

type SessionRepo struct {
	mu     sync.RWMutex
	byID   map[string]session.Session
	byUser map[string][]string
}

func NewSessionRepo() *SessionRepo {
	return &SessionRepo{
		byID:   make(map[string]session.Session),
		byUser: make(map[string][]string),
	}
}

func (r *SessionRepo) Create(ctx context.Context, s session.Session) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.byID[s.ID] = s
	r.byUser[s.UserA] = append(r.byUser[s.UserA], s.ID)
	r.byUser[s.UserB] = append(r.byUser[s.UserB], s.ID)
	return nil
}

func (r *SessionRepo) Get(ctx context.Context, id string) (session.Session, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	s, ok := r.byID[id]
	if !ok {
		return session.Session{}, nil
	}
	return s, nil
}

func (r *SessionRepo) ByUser(ctx context.Context, userID string) ([]session.Session, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	ids := r.byUser[userID]
	out := make([]session.Session, 0, len(ids))
	for _, id := range ids {
		if s, ok := r.byID[id]; ok {
			out = append(out, s)
		}
	}
	return out, nil
}