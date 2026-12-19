package queue

import (
	"time"

	"matchmaking/internal/domain/profile"
)

type Status string

const (
	StatusWaiting   Status = "waiting"
	StatusMatched   Status = "matched"
	StatusCancelled Status = "cancelled"
)

type Entry struct {
	Profile    profile.Profile
	Status     Status
	EnqueuedAt time.Time
	ExpiresAt  time.Time
}

func (e Entry) UserID() string       { return e.Profile.UserID }
func (e Entry) Embedding() []float32 { return e.Profile.Embedding.Vec }

func (e Entry) IsExpired(now time.Time) bool {
	return !e.ExpiresAt.IsZero() && now.After(e.ExpiresAt)
}