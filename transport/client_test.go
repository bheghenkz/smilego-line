package transport

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestGetURLHeadersAndResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		if r.URL.Path != "/r/talk/session/object" {
			t.Errorf("path = %s", r.URL.Path)
		}
		if got := r.Header.Get("x-line-access"); got != "test-token" {
			t.Errorf("access token = %q", got)
		}
		if got := r.Header.Get("x-line-application"); got != "TestApp" {
			t.Errorf("application = %q", got)
		}
		if got := r.Header.Get("X-Talk-Meta"); got != "test-talk-meta" {
			t.Errorf("talk meta = %q", got)
		}

		w.Header().Set("Content-Type", "application/octet-stream")
		_, _ = io.WriteString(w, "encrypted-media")
	}))
	defer server.Close()

	client, err := New(server.URL, "TestApp", "TestAgent", "en", 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer client.CloseIdleConnections()

	headers := make(http.Header)
	headers.Set("X-Talk-Meta", "test-talk-meta")

	body, responseHeaders, err := client.GetURL(
		context.Background(),
		server.URL+"/r/talk/session/object",
		"test-token",
		headers,
	)
	if err != nil {
		t.Fatal(err)
	}

	if string(body) != "encrypted-media" {
		t.Fatalf("body = %q", body)
	}
	if got := responseHeaders.Get("Content-Type"); got != "application/octet-stream" {
		t.Fatalf("content type = %q", got)
	}
}

func TestGetURLReturnsHTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "object unavailable", http.StatusNotFound)
	}))
	defer server.Close()

	client, err := New(server.URL, "TestApp", "TestAgent", "en", 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer client.CloseIdleConnections()

	_, _, err = client.GetURL(context.Background(), server.URL+"/missing", "", nil)
	if err == nil {
		t.Fatal("expected HTTP error")
	}

	httpErr, ok := err.(*HTTPError)
	if !ok {
		t.Fatalf("error type = %T, want *HTTPError", err)
	}
	if httpErr.Status != http.StatusNotFound {
		t.Fatalf("status = %d", httpErr.Status)
	}
}
