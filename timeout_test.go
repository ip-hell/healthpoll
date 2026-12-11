package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestPollerTimeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(100 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	poller := NewPoller(5 * time.Millisecond)
	result := poller.Check(context.Background(), Endpoint{Name: "slow", URL: server.URL})
	if result.Status != "down" {
		t.Fatalf("status = %q, want down", result.Status)
	}
}
