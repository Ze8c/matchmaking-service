package matchmaking

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"matchmaking/internal/domain/matching"
	"matchmaking/internal/domain/profile"
	"matchmaking/internal/domain/queue"
	"matchmaking/internal/domain/session"
	"matchmaking/internal/platform/metrics"
	"matchmaking/internal/port/outbound"
)

type Service struct {
	queue    outbound.QueueRepository
	vector   outbound.VectorIndex
	embedder outbound.Embedder
	sessions outbound.SessionRepository
	notifier outbound.Notifier
	llm      outbound.LLMScorer
	policy   matching.Policy
	ttl      time.Duration
	log      *slog.Logger
	metrics  *metrics.Metrics
}

func NewService(
	q outbound.QueueRepository,
	v outbound.VectorIndex,
	e outbound.Embedder,
	s outbound.SessionRepository,
	n outbound.Notifier,
	l outbound.LLMScorer,
	p matching.Policy,
	ttl time.Duration,
	log *slog.Logger,
	m *metrics.Metrics,
) *Service {
	return &Service{
		queue:    q,
		vector:   v,
		embedder: e,
		sessions: s,
		notifier: n,
		llm:      l,
		policy:   p,
		ttl:      ttl,
		log:      log,
		metrics:  m,
	}
}

func (s *Service) Enqueue(ctx context.Context, userID string, req EnqueueRequest) (EnqueueResponse, error) {
	if userID == "" {
		return EnqueueResponse{}, fmt.Errorf("%w: user_id required", ErrInvalidInput)
	}
	if strings.TrimSpace(req.Bio) == "" && len(req.Tags) == 0 {
		return EnqueueResponse{}, fmt.Errorf("%w: bio or tags required", ErrInvalidInput)
	}

	prof := profile.Profile{
		UserID:      userID,
		DisplayName: req.DisplayName,
		Bio:         req.Bio,
		Tags:        req.Tags,
	}
	vec, err := s.embedder.Embed(ctx, prof.Text())
	if err != nil {
		return EnqueueResponse{}, fmt.Errorf("embed: %w", err)
	}
	prof.Embedding = profile.Embedding{Vec: vec}
	if err := prof.Validate(); err != nil {
		return EnqueueResponse{}, fmt.Errorf("%w: %w", ErrInvalidInput, err)
	}

	entry, err := queue.NewEntry(userID, prof, s.ttl)
	if err != nil {
		return EnqueueResponse{}, err
	}
	if err := s.queue.Enqueue(ctx, entry); err != nil {
		if errors.Is(err, queue.ErrAlreadyEnqueued) {
			return EnqueueResponse{}, ErrAlreadyEnqueued
		}
		return EnqueueResponse{}, err
	}
	if err := s.vector.Upsert(ctx, userID, vec); err != nil {
		return EnqueueResponse{}, fmt.Errorf("index: %w", err)
	}

	return EnqueueResponse{
		UserID:    userID,
		Status:    string(entry.Status),
		ExpiresAt: entry.ExpiresAt.Format(time.RFC3339),
	}, nil
}

func (s *Service) Cancel(ctx context.Context, userID string) error {
	ok, err := s.queue.Remove(ctx, userID)
	if err != nil {
		return err
	}
	if !ok {
		return ErrNotInQueue
	}
	// best-effort: a deletion error from the index should not break the undo
	if err := s.vector.Remove(ctx, userID); err != nil {
		s.log.Warn("vector remove failed", "user_id", userID, "err", err)
	}
	return nil
}

func (s *Service) Status(ctx context.Context, userID string) (StatusResponse, error) {
	st, ok := s.queue.Status(ctx, userID)
	if !ok {
		return StatusResponse{}, ErrNotInQueue
	}
	resp := StatusResponse{UserID: userID, Status: string(st)}
	if st == queue.StatusMatched {
		sessions, err := s.sessions.ByUser(ctx, userID)
		if err == nil {
			for _, sess := range sessions {
				if sess.Status == session.StatusActive {
					resp.SessionID = sess.ID
					break
				}
			}
		}
	}
	return resp, nil
}
