package docs

import (
	"errors"
	"log/slog"
)

var ErrForbidden = errors.New("forbidden")

type Document struct {
	ID, Owner, Body string
	Shared          []string
}

type Repo interface {
	Get(id string) (Document, error)
	Put(doc Document) error
}

// Documents is the only way handlers reach the repo; it enforces access rules.
type Documents struct {
	repo  Repo
	audit *slog.Logger
}

func NewDocuments(repo Repo, audit *slog.Logger) *Documents {
	return &Documents{repo: repo, audit: audit}
}

func canRead(user string, d Document) bool {
	if d.Owner == user {
		return true
	}
	for _, u := range d.Shared {
		if u == user {
			return true
		}
	}
	return false
}

func (s *Documents) Get(user, id string) (Document, error) {
	d, err := s.repo.Get(id)
	if err != nil {
		return Document{}, err
	}
	if !canRead(user, d) {
		s.audit.Warn("denied read", "user", user, "doc", id)
		return Document{}, ErrForbidden
	}
	return d, nil
}

func (s *Documents) Put(user string, d Document) error {
	old, err := s.repo.Get(d.ID)
	if err == nil && old.Owner != user {
		s.audit.Warn("denied write", "user", user, "doc", d.ID)
		return ErrForbidden
	}
	if err == nil {
		d.Owner = old.Owner
	} else {
		d.Owner = user
	}
	s.audit.Info("write", "user", user, "doc", d.ID)
	return s.repo.Put(d)
}
