package queue

import (
	"errors"
	"time"

	"matchmaking/internal/domain/profile"
)

var (
	ErrAlreadyEnqueued = errors.New("queue: user already enqueued")
	ErrNotWaiting      = errors.New("queue: user not in waiting state")
)

func NewEntry(userID string, prof profile.Profile, ttl time.Duration) (Entry, error) {
	if userID == "" {
		return Entry{}, errors.New("queue: user_id required")
	}
	if ttl <= 0 {
		return Entry{}, errors.New("queue: ttl must be positive")
	}
	now := time.Now()
	prof.UserID = userID
	return Entry{
		Profile:    prof,
		Status:     StatusWaiting,
		EnqueuedAt: now,
		ExpiresAt:  now.Add(ttl),
	}, nil
}
