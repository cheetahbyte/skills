package search

import (
	"os"
	"strconv"
)

type Index struct {
	maxResults int
	fuzzy      bool
}

func NewIndex() *Index {
	max := 20
	if v, err := strconv.Atoi(os.Getenv("NOTES_SEARCH_MAX")); err == nil {
		max = v
	}
	return &Index{maxResults: max, fuzzy: os.Getenv("NOTES_SEARCH_FUZZY") == "1"}
}
