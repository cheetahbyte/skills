package webhook

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNotifyRetries(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if calls == 1 {
			w.WriteHeader(500)
		}
	}))
	defer srv.Close()
	n := &Notifier{HTTP: srv.Client(), URL: srv.URL}
	if err := n.Notify("e", 1); err != nil || calls != 2 {
		t.Fatalf("err=%v calls=%d", err, calls)
	}
}
