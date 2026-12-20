package docs

import (
	"errors"
	"testing"
	"time"
)

type fakeClock struct{ t time.Time }

func (f *fakeClock) Now() time.Time { return f.t }

func TestLinkExpiresExactlyAtTTL(t *testing.T) {
	c := &fakeClock{t: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
	l := NewLinks(c, time.Hour)
	link := l.Create("d1")
	c.t = c.t.Add(time.Hour - time.Nanosecond)
	if id, err := l.Resolve(link.Token); err != nil || id != "d1" {
		t.Fatalf("before expiry: %q %v", id, err)
	}
	c.t = c.t.Add(time.Nanosecond)
	if _, err := l.Resolve(link.Token); !errors.Is(err, ErrExpired) {
		t.Fatalf("at expiry: %v", err)
	}
}
