package profile

import (
	"strings"
	"testing"
)

func TestProfile_Validate(t *testing.T) {
	valid := Embedding{Vec: []float32{1, 0}}
	tests := []struct {
		name    string
		p       Profile
		wantErr bool
	}{
		{"ok", Profile{UserID: "u1", Embedding: valid}, false},
		{"no user id", Profile{Embedding: valid}, true},
		{"bio too long", Profile{UserID: "u1", Bio: strings.Repeat("a", 2001), Embedding: valid}, true},
		{"bio at limit", Profile{UserID: "u1", Bio: strings.Repeat("a", 2000), Embedding: valid}, false},
		{"empty embedding", Profile{UserID: "u1"}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.p.Validate()
			if (err != nil) != tt.wantErr {
				t.Fatalf("got err=%v, wantErr=%v", err, tt.wantErr)
			}
		})
	}
}

func TestProfile_Text(t *testing.T) {
	p := Profile{Bio: "  loves go  ", Tags: []string{"backend", "rust"}}
	got := p.Text()
	want := "loves go backend rust"
	if got != want {
		t.Fatalf("Text = %q, want %q", got, want)
	}
}

func TestProfile_Text_Empty(t *testing.T) {
	if got := (Profile{}).Text(); got != "" {
		t.Fatalf("empty profile: %q, want empty", got)
	}
	if got := (Profile{Bio: "hi"}).Text(); got != "hi" {
		t.Fatalf("bio only: %q, want hi", got)
	}
	if got := (Profile{Tags: []string{"a", "b"}}).Text(); got != "a b" {
		t.Fatalf("tags only: %q, want a b", got)
	}
}
