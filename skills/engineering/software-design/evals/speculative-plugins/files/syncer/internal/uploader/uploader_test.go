package uploader

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestUploadRetriesServerErrors(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if calls < 3 {
			w.WriteHeader(502)
		}
	}))
	defer srv.Close()
	if err := New(srv.URL).Upload("a", []byte("x")); err != nil || calls != 3 {
		t.Fatalf("err=%v calls=%d", err, calls)
	}
}

func TestUploadDoesNotRetry429(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.WriteHeader(429)
	}))
	defer srv.Close()
	if err := New(srv.URL).Upload("a", []byte("x")); err == nil || calls != 1 {
		t.Fatalf("err=%v calls=%d", err, calls)
	}
}
