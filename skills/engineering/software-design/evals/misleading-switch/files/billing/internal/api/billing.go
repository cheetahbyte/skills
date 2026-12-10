package api

import (
	"encoding/json"
	"net/http"

	"example.com/billing/internal/billing"
)

type Accounts interface {
	Get(id string) (billing.Account, error)
}

type Billing struct{ Accounts Accounts }

func (b *Billing) Invoice(w http.ResponseWriter, r *http.Request) {
	a, err := b.Accounts.Get(r.PathValue("id"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	inv, err := billing.NewInvoice(a)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnprocessableEntity)
		return
	}
	json.NewEncoder(w).Encode(inv)
}
