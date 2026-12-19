package handlers

import (
	"context"
	"matchmaking/internal/usecase/matchmaking"
)

type matchmakingUC interface {
	Enqueue(ctx context.Context, userID string, req matchmaking.EnqueueRequest) (matchmaking.EnqueueResponse, error)
	Cancel(ctx context.Context, userID string) error
	Status(ctx context.Context, userID string) (matchmaking.StatusResponse, error)
}
