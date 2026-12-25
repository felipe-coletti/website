package admin

import (
	"testing"
	"time"
)

// Fixed clock that the test moves forward by hand
type fakeClock struct{ now time.Time }

func (c *fakeClock) Now() time.Time { return c.now }

func TestSessionExpiresAfterTTL(t *testing.T) {
	clock := &fakeClock{now: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)}
	s := newSessions(clock.Now)

	token, err := s.create()
	if err != nil {
		t.Fatal(err)
	}

	clock.now = clock.now.Add(sessionTTL - time.Second)
	if !s.valid(token) {
		t.Fatal("session expired before its TTL")
	}

	clock.now = clock.now.Add(2 * time.Second)
	if s.valid(token) {
		t.Fatal("session still valid after its TTL")
	}

	if s.valid(token) {
		t.Fatal("expired session was not removed")
	}
}

func TestPublishingWithoutDateUsesNow(t *testing.T) {
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	scheduled := now.Add(24 * time.Hour)

	cases := []struct {
		name  string
		input workInput
		want  *time.Time
	}{
		{"draft keeps no date", workInput{Title: "a"}, nil},
		{"published without date goes live now", workInput{Title: "a", IsPublished: true}, &now},
		{"published with date keeps it", workInput{Title: "a", IsPublished: true, PublishedAt: &scheduled}, &scheduled},
	}

	for _, c := range cases {
		input := c.input
		if err := input.normalize(now); err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}

		if (input.PublishedAt == nil) != (c.want == nil) || (c.want != nil && !input.PublishedAt.Equal(*c.want)) {
			t.Errorf("%s: got %v, want %v", c.name, input.PublishedAt, c.want)
		}
	}

	blank := workInput{Title: "   "}
	if blank.normalize(now) == nil {
		t.Error("blank title was accepted")
	}
}
