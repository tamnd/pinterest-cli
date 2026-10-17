package pinterest

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

// newTestClient returns a Client pointed at srv, with no pacing or caching.
func newTestClient(baseURL string) *Client {
	cfg := DefaultConfig()
	cfg.Delay = 0
	cfg.Retries = 2
	cfg.Timeout = 5
	cfg.NoCache = true
	c := NewClient(cfg)
	// Override the base URL the client appends paths to.
	// The client builds paths from the package-level BaseURL constant, so we
	// override the internal http base by patching the fetch method via a
	// wrapper that rewrites the host prefix. Instead we run tests against the
	// real BaseURL shape and stub at the HTTP transport level.
	_ = baseURL
	return c
}

// TestDo_OK checks that a plain 200 body is returned without error.
func TestDo_OK(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ua := r.Header.Get("User-Agent")
		if ua == "" {
			t.Error("request carried no User-Agent")
		}
		_, _ = w.Write([]byte(`{"resource_response":{"data":[],"status":"success"}}`))
	}))
	defer srv.Close()

	cfg := DefaultConfig()
	cfg.Delay = 0
	cfg.Retries = 1
	cfg.NoCache = true
	c := NewClient(cfg)

	body, retry, err := c.do(context.Background(), srv.URL, false, "")
	if err != nil {
		t.Fatalf("do: %v", err)
	}
	if retry {
		t.Error("retry = true on a clean 200")
	}
	if len(body) == 0 {
		t.Error("body is empty")
	}
}

// TestDo_Blocked403 checks that HTTP 403 returns ErrBlocked with retry=false.
func TestDo_Blocked403(t *testing.T) {
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		w.WriteHeader(http.StatusForbidden)
	}))
	defer srv.Close()

	cfg := DefaultConfig()
	cfg.Delay = 0
	cfg.Retries = 3
	cfg.NoCache = true
	c := NewClient(cfg)

	_, retry, err := c.do(context.Background(), srv.URL, false, "")
	if !errors.Is(err, ErrBlocked) {
		t.Errorf("want ErrBlocked for HTTP 403, got %v", err)
	}
	if retry {
		t.Error("retry = true on a 403: should not retry a blocked request")
	}
	if hits != 1 {
		t.Errorf("server hit %d times via do(), want 1", hits)
	}
}

// TestDo_RateLimited checks that HTTP 429 returns ErrRateLimited with
// retry=true so the caller's retry loop can back off.
func TestDo_RateLimited(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer srv.Close()

	cfg := DefaultConfig()
	cfg.Delay = 0
	cfg.Retries = 1
	cfg.NoCache = true
	c := NewClient(cfg)

	_, retry, err := c.do(context.Background(), srv.URL, false, "")
	if !errors.Is(err, ErrRateLimited) {
		t.Errorf("want ErrRateLimited for 429, got %v", err)
	}
	if !retry {
		t.Error("retry = false on 429: rate-limited requests should be retried")
	}
}

// TestDo_NotFound checks that HTTP 404 returns ErrNotFound with retry=false.
func TestDo_NotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	cfg := DefaultConfig()
	cfg.Delay = 0
	cfg.Retries = 1
	cfg.NoCache = true
	c := NewClient(cfg)

	_, retry, err := c.do(context.Background(), srv.URL, false, "")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("want ErrNotFound for 404, got %v", err)
	}
	if retry {
		t.Error("retry = true on a 404: not-found is not a transient error")
	}
}

// TestDo_ServerError checks that 5xx returns retry=true.
func TestDo_ServerError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	cfg := DefaultConfig()
	cfg.Delay = 0
	cfg.Retries = 1
	cfg.NoCache = true
	c := NewClient(cfg)

	_, retry, err := c.do(context.Background(), srv.URL, false, "")
	if err == nil {
		t.Fatal("expected error for 500, got nil")
	}
	if !retry {
		t.Error("retry = false on 500: server errors should be retried")
	}
}

// TestFetch_RetriesOn503 checks that the fetch loop retries 5xx and returns
// the successful body once the server recovers.
func TestFetch_RetriesOn503(t *testing.T) {
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if hits < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		_, _ = w.Write([]byte("ok"))
	}))
	defer srv.Close()

	cfg := DefaultConfig()
	cfg.Delay = 0
	cfg.Retries = 5
	cfg.NoCache = true
	c := NewClient(cfg)

	body, err := c.fetch(context.Background(), srv.URL, false, "")
	if err != nil {
		t.Fatalf("fetch after retries: %v", err)
	}
	if string(body) != "ok" {
		t.Errorf("body = %q, want ok", body)
	}
	if hits != 3 {
		t.Errorf("server hit %d times, want 3", hits)
	}
}

// TestFetch_NoRetryOn403 checks that the fetch loop does not retry after a 403.
func TestFetch_NoRetryOn403(t *testing.T) {
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		w.WriteHeader(http.StatusForbidden)
	}))
	defer srv.Close()

	cfg := DefaultConfig()
	cfg.Delay = 0
	cfg.Retries = 5
	cfg.NoCache = true
	c := NewClient(cfg)

	_, err := c.fetch(context.Background(), srv.URL, false, "")
	if !errors.Is(err, ErrBlocked) {
		t.Errorf("want ErrBlocked, got %v", err)
	}
	if hits != 1 {
		t.Errorf("server hit %d times, want 1 (no retry on 403)", hits)
	}
}
