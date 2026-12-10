package server

import (
	"net/http"
	"os"

	"example.com/notes/internal/db"
	"example.com/notes/internal/search"
)

type Server struct {
	store   *db.Store
	idx     *search.Index
	verbose bool
}

func New(store *db.Store, idx *search.Index, verbose bool) *Server {
	return &Server{store: store, idx: idx, verbose: verbose}
}

func (s *Server) ListenAndServe() error {
	addr := os.Getenv("NOTES_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	return http.ListenAndServe(addr, http.NotFoundHandler())
}
