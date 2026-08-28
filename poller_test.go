package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestLoadEndpoints(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "endpoints.ini")
	content := "# lab endpoints\napi = http://127.0.0.1:8080/health\n; worker\nworker = http://127.0.0.1:8081/health\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	endpoints, err := LoadEndpoints(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(endpoints) != 2 {
		t.Fatalf("got %d endpoints, want 2", len(endpoints))
	}
	if endpoints[1].Name != "worker" {
		t.Fatalf("unexpected second endpoint: %+v", endpoints[1])
	}
}

func TestLoadEndpointsRejectsDuplicate(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "endpoints.ini")
	content := "api = http://127.0.0.1:8080/health\napi = http://127.0.0.1:8081/health\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadEndpoints(path); err == nil {
		t.Fatal("expected duplicate endpoint error")
	}
}

func TestPollerCheck(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"status":"ok"}`)
	}))
	defer server.Close()

	poller := NewPoller(time.Second)
	result := poller.Check(context.Background(), Endpoint{Name: "api", URL: server.URL})
	if result.Status != "ok" {
		t.Fatalf("status = %q, want ok", result.Status)
	}
	if result.Code != http.StatusOK {
		t.Fatalf("code = %d, want 200", result.Code)
	}
}

func TestWriteTable(t *testing.T) {
	var builder strings.Builder
	writeTable(&builder, []Result{{Name: "api", Status: "ok", Code: 200, LatencyMS: 12}})
	out := builder.String()
	for _, want := range []string{"NAME", "STATUS", "api", "OK", "12ms"} {
		if !strings.Contains(out, want) {
			t.Fatalf("table output missing %q: %s", want, out)
		}
	}
}
