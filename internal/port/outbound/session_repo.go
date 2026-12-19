package outbound

import (
	"context"

	"matchmaking/internal/domain/session"
)

// SessionRepository — a store for created sessions (pairs).
//
// Contract:
//   - Create: Idempotency based on ID is not guaranteed (in an in-memory implementation, this results in an overwrite).
//   - Get: Returns (Session{}, nil) if not found — this is not considered an error.
//   - ByUser: Returns all sessions for a given user; the order is not significant.
type SessionRepository interface {
	Create(ctx context.Context, s session.Session) error
	Get(ctx context.Context, id string) (session.Session, error)
	ByUser(ctx context.Context, userID string) ([]session.Session, error)
}
