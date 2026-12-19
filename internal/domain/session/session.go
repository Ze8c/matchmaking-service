package session

import "time"

type Status string

const (
	StatusActive Status = "active"
	StatusEnded  Status = "ended"
)

type Session struct {
	ID        string
	UserA     string
	UserB     string
	Status    Status
	CreatedAt time.Time
	Score     float32
	Reason    string
}