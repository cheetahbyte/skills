package api

import (
	"net/http"

	"example.com/docsvc/internal/docs"
)

type Handlers struct {
	Docs  *docs.DocService
	Links *docs.Links
}

func (h *Handlers) GetDoc(w http.ResponseWriter, r *http.Request) {
	d, err := h.Docs.Get(r.Header.Get("X-User"), r.PathValue("id"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusForbidden)
		return
	}
	w.Write([]byte(d.Body))
}

func (h *Handlers) OpenShare(w http.ResponseWriter, r *http.Request) {
	id, err := h.Links.Resolve(r.PathValue("token"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusGone)
		return
	}
	http.Redirect(w, r, "/docs/"+id, http.StatusFound)
}
