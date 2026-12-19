package outbound

import (
	"context"

	"matchmaking/internal/domain/session"
)

// Notifier — delivers a "match found" event to both participants.
//
// Contract:
//   - Notify is called after a session is successfully created.
//   - A delivery failure does not roll back the session (logged and tracked via metrics; no error returned).
//   - Implementations: memory/log (slog); future support for WebSocket push.
type Notifier interface {
	Notify(ctx context.Context, s session.Session) error
}
