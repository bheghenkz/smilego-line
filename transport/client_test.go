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

func TestGetURLWithHostOverridesOnlyHostHeader(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		if r.URL.Path != "/r/talk/session/object" {
			t.Errorf("path = %s", r.URL.Path)
		}
		if r.Host != "legy.line-apps.com" {
			t.Errorf("Host = %q, want legy.line-apps.com", r.Host)
		}
		if got := r.Header.Get("x-line-access"); got != "test-token" {
			t.Errorf("access token = %q", got)
		}
		_, _ = io.WriteString(w, "ok")
	}))
	defer server.Close()

	client, err := New(server.URL, "TestApp", "TestAgent", "ja_JP", 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer client.CloseIdleConnections()

	body, _, err := client.GetURLWithHost(
		context.Background(),
		server.URL+"/r/talk/session/object",
		"test-token",
		nil,
		"legy.line-apps.com",
	)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != "ok" {
		t.Fatalf("body = %q, want ok", body)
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

func TestPostURLUploadsRawBodyAndHeaders(t *testing.T) {
	const payload = "image-binary-data"
	const obsParams = "eyJ0eXBlIjoiaW1hZ2UifQ=="

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if got := r.Header.Get("Content-Type"); got != "application/octet-stream" {
			t.Errorf("content type = %q", got)
		}
		if got := r.Header.Get("X-Obs-Params"); got != obsParams {
			t.Errorf("OBS params = %q", got)
		}
		if got := r.Header.Get("x-line-access"); got != "test-token" {
			t.Errorf("access token = %q", got)
		}
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Error(err)
		}
		if string(body) != payload {
			t.Errorf("body = %q", body)
		}
		w.Header().Set("x-obs-oid", "uploaded-object-id")
		w.Header().Set("x-obs-hash", "uploaded-object-hash")
		_, _ = io.WriteString(w, "uploaded")
	}))
	defer server.Close()

	client, err := New(server.URL, "TestApp", "TestAgent", "en", 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer client.CloseIdleConnections()

	headers := make(http.Header)
	headers.Set("X-Obs-Params", obsParams)

	body, responseHeaders, err := client.PostURL(
		context.Background(), server.URL+"/r/talk/p/user-mid",
		[]byte(payload), "test-token", headers,
	)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != "uploaded" {
		t.Fatalf("response body = %q", body)
	}
	if got := responseHeaders.Get("x-obs-oid"); got != "uploaded-object-id" {
		t.Errorf("object ID = %q", got)
	}
	if got := responseHeaders.Get("x-obs-hash"); got != "uploaded-object-hash" {
		t.Errorf("object hash = %q", got)
	}
}
