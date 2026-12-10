package main

import (
	"flag"
	"log"

	"example.com/notes/internal/db"
	"example.com/notes/internal/search"
	"example.com/notes/internal/server"
)

func main() {
	verbose := flag.Bool("verbose", false, "log every request")
	flag.Parse()

	store, err := db.Open()
	if err != nil {
		log.Fatal(err)
	}
	idx := search.NewIndex()
	srv := server.New(store, idx, *verbose)
	log.Fatal(srv.ListenAndServe())
}
