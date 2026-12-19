package profile

import (
	"errors"
	"fmt"
	"strings"
)

type Profile struct {
	UserID      string
	DisplayName string
	Bio         string
	Tags        []string
	Embedding   Embedding
}

// Summary — a compact version for an LLM scorer.
type Summary struct {
	DisplayName string
	Bio         string
	Tags        []string
}

func (p Profile) Summary() Summary {
	return Summary{DisplayName: p.DisplayName, Bio: p.Bio, Tags: p.Tags}
}

func (p Profile) Validate() error {
	if p.UserID == "" {
		return errors.New("profile: user_id required")
	}
	if len(p.Bio) > 2000 {
		return errors.New("profile: bio exceeds 2000 chars")
	}
	return p.Embedding.Validate()
}

func (p Profile) Text() string {
	bio := strings.TrimSpace(p.Bio)
	tags := strings.TrimSpace(strings.Join(p.Tags, " "))
	switch {
	case bio == "" && tags == "":
		return ""
	case bio == "":
		return tags
	case tags == "":
		return bio
	default:
		return bio + " " + tags
	}
}

type Embedding struct {
	Vec []float32
}

func (e Embedding) Dim() int { return len(e.Vec) }

func (e Embedding) Validate() error {
	if len(e.Vec) == 0 {
		return errors.New("embedding: empty")
	}
	for i, v := range e.Vec {
		if v != v { // NaN
			return fmt.Errorf("embedding: NaN at %d", i)
		}
	}
	return nil
}
