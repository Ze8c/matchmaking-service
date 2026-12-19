package outbound

import (
	"context"

	"matchmaking/internal/domain/queue"
)

// QueueRepository — a repository for the waiting queue.
//
// Contract:
//   - Enqueue: If the user is already in the 'waiting' state, return queue.ErrAlreadyEnqueued.
//     If the user is in a 'matched' or 'cancelled' state, overwrite the existing entry (reusing the ID).
//   - Remove: Transitions the user from 'waiting' to 'cancelled'. Returns false if the user is not in the 'waiting' state.
//   - ClaimPair: Atomically transitions both users from 'waiting' to 'matched'.
//     Returns false if at least one of the users is no longer in the 'waiting' state (due to a race condition or conflict).
//   - Release: Transitions a user from 'matched' back to 'waiting'. Used for compensation in the event of a session creation error.
//   - Snapshot: Returns only those users who are in the 'waiting' state and have not yet expired (based on TTL).
//   - Status: Returns the current status of a user, or false if no record exists.
type QueueRepository interface {
	Enqueue(ctx context.Context, e queue.Entry) error
	Remove(ctx context.Context, userID string) (bool, error)
	ClaimPair(ctx context.Context, a, b string) (bool, error)
	Release(ctx context.Context, a, b string) error
	Snapshot(ctx context.Context, limit int) ([]queue.Entry, error)
	Status(ctx context.Context, userID string) (queue.Status, bool)
}
