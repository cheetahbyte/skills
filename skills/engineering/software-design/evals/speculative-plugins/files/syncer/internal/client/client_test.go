package client

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func flaky(failures int, failStatus int) (*httptest.Server, *int) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if calls <= failures {
			w.WriteHeader(failStatus)
			return
		}
		w.Write([]byte("ok"))
	}))
	return srv, &calls
}

func TestGetRetriesServerErrors(t *testing.T) {
	srv, calls := flaky(2, 503)
	defer srv.Close()
	body, err := New(srv.URL).Get("/x")
	if err != nil || string(body) != "ok" || *calls != 3 {
		t.Fatalf("body=%q err=%v calls=%d", body, err, *calls)
	}
}

func TestGetRetries429(t *testing.T) {
	srv, calls := flaky(1, 429)
	defer srv.Close()
	if _, err := New(srv.URL).Get("/x"); err != nil || *calls != 2 {
		t.Fatalf("err=%v calls=%d", err, *calls)
	}
}

func TestGetGivesUpAfterThree(t *testing.T) {
	srv, calls := flaky(5, 500)
	defer srv.Close()
	if _, err := New(srv.URL).Get("/x"); err == nil || *calls != 3 {
		t.Fatalf("err=%v calls=%d", err, *calls)
	}
}

func TestGetDoesNotRetryClientErrors(t *testing.T) {
	srv, calls := flaky(5, 404)
	defer srv.Close()
	if _, err := New(srv.URL).Get("/x"); err == nil || *calls != 1 {
		t.Fatalf("err=%v calls=%d", err, *calls)
	}
}
