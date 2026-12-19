package memory

import (
	"context"
	"log/slog"

	"matchmaking/internal/domain/session"
)

// LogNotifier - MVP: Logs the event to slog.
// You will add real WS-push with a separate adapter when there is transport.
type LogNotifier struct {
	log *slog.Logger
}

func NewLogNotifier(log *slog.Logger) *LogNotifier { return &LogNotifier{log: log} }

func (n *LogNotifier) Notify(ctx context.Context, s session.Session) error {
	n.log.Info("match notified",
		"session", s.ID, "user_a", s.UserA, "user_b", s.UserB, "score", s.Score)
	return nil
}
