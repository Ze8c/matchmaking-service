package matchmaking

import "errors"

var (
	ErrInvalidInput    = errors.New("invalid input")
	ErrAlreadyEnqueued = errors.New("already enqueued")
	ErrNotInQueue      = errors.New("not in queue")
)

type EnqueueRequest struct {
	DisplayName string   `json:"display_name"`
	Bio         string   `json:"bio"`
	Tags        []string `json:"tags"`
}

type EnqueueResponse struct {
	UserID    string `json:"user_id"`
	Status    string `json:"status"`
	ExpiresAt string `json:"expires_at"`
}

type StatusResponse struct {
	UserID    string `json:"user_id"`
	Status    string `json:"status"`
	SessionID string `json:"session_id,omitempty"`
}