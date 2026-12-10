package docs

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"time"
)

var ErrExpired = errors.New("share link expired")

type ShareLink struct {
	Token   string
	DocID   string
	Expires time.Time
}

type Links struct {
	clock Clock
	ttl   time.Duration
	byTok map[string]ShareLink
}

func NewLinks(clock Clock, ttl time.Duration) *Links {
	if clock == nil {
		clock = systemClock{}
	}
	return &Links{clock: clock, ttl: ttl, byTok: map[string]ShareLink{}}
}

func (l *Links) Create(docID string) ShareLink {
	b := make([]byte, 16)
	rand.Read(b)
	link := ShareLink{Token: hex.EncodeToString(b), DocID: docID, Expires: l.clock.Now().Add(l.ttl)}
	l.byTok[link.Token] = link
	return link
}

func (l *Links) Resolve(token string) (string, error) {
	link, ok := l.byTok[token]
	if !ok {
		return "", errors.New("unknown share link")
	}
	if !l.clock.Now().Before(link.Expires) {
		delete(l.byTok, token)
		return "", ErrExpired
	}
	return link.DocID, nil
}
