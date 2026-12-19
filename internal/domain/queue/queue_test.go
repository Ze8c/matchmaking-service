package queue

import (
	"testing"
	"time"

	"matchmaking/internal/domain/profile"
)

func validProfile() profile.Profile {
	return profile.Profile{Embedding: profile.Embedding{Vec: []float32{1}}}
}

func TestNewEntry(t *testing.T) {
	p := validProfile()
	tests := []struct {
		name    string
		uid     string
		ttl     time.Duration
		wantErr bool
	}{
		{"ok", "u1", time.Minute, false},
		{"empty uid", "", time.Minute, true},
		{"zero ttl", "u1", 0, true},
		{"negative ttl", "u1", -time.Second, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e, err := NewEntry(tt.uid, p, tt.ttl)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err=%v, wantErr=%v", err, tt.wantErr)
			}
			if err == nil {
				if e.UserID() != tt.uid {
					t.Errorf("UserID = %q, want %q", e.UserID(), tt.uid)
				}
				if e.Status != StatusWaiting {
					t.Errorf("Status = %q, want waiting", e.Status)
				}
				if !e.ExpiresAt.After(e.EnqueuedAt) {
					t.Errorf("ExpiresAt %v not after EnqueuedAt %v", e.ExpiresAt, e.EnqueuedAt)
				}
			}
		})
	}
}

func TestEntry_IsExpired(t *testing.T) {
	e := Entry{ExpiresAt: time.Now().Add(-time.Second)}
	if !e.IsExpired(time.Now()) {
		t.Fatal("want expired")
	}
	e.ExpiresAt = time.Now().Add(time.Minute)
	if e.IsExpired(time.Now()) {
		t.Fatal("want not expired")
	}
}
