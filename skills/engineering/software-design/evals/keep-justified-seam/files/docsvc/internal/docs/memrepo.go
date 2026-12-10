package docs

import "errors"

type MemRepo map[string]Document

func (m MemRepo) Get(id string) (Document, error) {
	d, ok := m[id]
	if !ok {
		return Document{}, errors.New("not found")
	}
	return d, nil
}

func (m MemRepo) Put(d Document) error { m[d.ID] = d; return nil }
