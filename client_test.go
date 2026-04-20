package timecrowdgo

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func newTestClient(t *testing.T, handler http.HandlerFunc) (*client, *httptest.Server) {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	return &client{c: srv.Client(), url: srv.URL, token: "test-token"}, srv
}

func TestGet(t *testing.T) {
	var gotReq *http.Request
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotReq = r
		w.WriteHeader(http.StatusOK)
	})

	resp, err := c.Get(context.Background(), "/tasks")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}
	if gotReq.Method != http.MethodGet {
		t.Errorf("method = %s, want GET", gotReq.Method)
	}
	if gotReq.URL.Path != "/tasks" {
		t.Errorf("path = %s, want /tasks", gotReq.URL.Path)
	}
	if got := gotReq.Header.Get("Authorization"); got != "Bearer test-token" {
		t.Errorf("Authorization = %q, want %q", got, "Bearer test-token")
	}
}

func TestPost(t *testing.T) {
	var gotReq *http.Request
	var gotBody []byte
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotReq = r
		gotBody, _ = io.ReadAll(r.Body)
		w.WriteHeader(http.StatusCreated)
	})

	body := []byte(`{"name":"task1"}`)
	resp, err := c.Post(context.Background(), "/tasks", body)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		t.Errorf("status = %d, want %d", resp.StatusCode, http.StatusCreated)
	}
	if gotReq.Method != http.MethodPost {
		t.Errorf("method = %s, want POST", gotReq.Method)
	}
	if got := gotReq.Header.Get("Authorization"); got != "Bearer test-token" {
		t.Errorf("Authorization = %q, want %q", got, "Bearer test-token")
	}
	if got := gotReq.Header.Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", got)
	}

	// Post marshals the body via json.Marshal([]byte), which base64-encodes it.
	var decoded []byte
	if err := json.Unmarshal(gotBody, &decoded); err != nil {
		t.Fatalf("failed to unmarshal body: %v", err)
	}
	if string(decoded) != string(body) {
		t.Errorf("body = %q, want %q", decoded, body)
	}
}

func TestPatch(t *testing.T) {
	var gotReq *http.Request
	var gotBody []byte
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotReq = r
		gotBody, _ = io.ReadAll(r.Body)
		w.WriteHeader(http.StatusOK)
	})

	body := []byte(`{"name":"updated"}`)
	resp, err := c.Patch(context.Background(), "/tasks/1", body)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}
	if gotReq.Method != http.MethodPatch {
		t.Errorf("method = %s, want PATCH", gotReq.Method)
	}
	if got := gotReq.Header.Get("Authorization"); got != "Bearer test-token" {
		t.Errorf("Authorization = %q, want %q", got, "Bearer test-token")
	}
	if got := gotReq.Header.Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", got)
	}

	var decoded []byte
	if err := json.Unmarshal(gotBody, &decoded); err != nil {
		t.Fatalf("failed to unmarshal body: %v", err)
	}
	if string(decoded) != string(body) {
		t.Errorf("body = %q, want %q", decoded, body)
	}
}

func TestGetCancelledContext(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := c.Get(ctx, "/tasks")
	if err == nil {
		t.Fatal("expected error for cancelled context, got nil")
	}
}

func TestNewClient(t *testing.T) {
	c := NewClient("https://example.com", "my-token")
	if c == nil {
		t.Fatal("NewClient returned nil")
	}
}
