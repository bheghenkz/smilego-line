package client

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/bheghenkz/smilego-line/storage"
	"github.com/bheghenkz/smilego-line/transport"
)

func TestDownloadMediaPrefersDownloadURL(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("X-Line-Access"); got != "" {
			t.Errorf("LINE access token unexpectedly sent: %q", got)
		}
		w.Header().Set("Content-Type", "image/jpeg")
		w.Header().Set("Content-Disposition", `attachment; filename="profile.jpg"`)
		_, _ = w.Write([]byte("image-data"))
	}))
	defer server.Close()

	httpClient, err := transport.New(server.URL, "TestApp", "TestAgent", "en", 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer httpClient.CloseIdleConnections()

	cl := &Client{Transport: httpClient}
	message := Message{
		ID:       "message-1",
		Chunks:   []any{"encrypted-chunk"},
		Metadata: map[any]any{"download_url": server.URL + "/media"},
	}

	media, err := cl.DownloadMedia(context.Background(), message)
	if err != nil {
		t.Fatal(err)
	}
	if string(media.Data) != "image-data" || media.FileName != "profile.jpg" || media.ContentType != "image/jpeg" {
		t.Fatalf("unexpected media: %+v", media)
	}
}

func TestDownloadMediaSelectsE2EEWhenChunksExist(t *testing.T) {
	httpClient, err := transport.New("https://example.invalid", "TestApp", "TestAgent", "en", 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer httpClient.CloseIdleConnections()

	cl := &Client{Transport: httpClient}
	_, err = cl.DownloadMedia(context.Background(), Message{
		ID:     "message-2",
		To:     "c123",
		Chunks: []any{"encrypted-chunk"},
	})
	if err == nil || err.Error() != "LINE client is not initialized" {
		t.Fatalf("error = %v, want E2EE initialization error", err)
	}
}

func TestDownloadMediaSelectsOBSWhenNoURLOrChunks(t *testing.T) {
	httpClient, err := transport.New("https://example.invalid", "TestApp", "TestAgent", "en", 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer httpClient.CloseIdleConnections()

	cl := &Client{
		Transport: httpClient,
		Session:   storage.Session{AccessToken: "test-token"},
	}
	_, err = cl.DownloadMedia(context.Background(), Message{})
	if err == nil || err.Error() != "message ID is missing" {
		t.Fatalf("error = %v, want missing message ID error", err)
	}
}
