package store

import "example.com/syncer/internal/client"

// Store gives the rest of the app access to remote records.
type Store struct {
	c *client.Client
}

func New(c *client.Client) *Store { return &Store{c: c} }

func (s *Store) Fetch(path string) ([]byte, error) { return s.c.Get(path) }
