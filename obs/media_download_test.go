package obs

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/bheghenkz/smilego-line/transport"
)

func TestDownloadMessageDataNonE2EE(t *testing.T) {
	const token = "test-line-token"
	const messageID = "message-123"

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("X-Line-Access"); got != token {
			t.Errorf("access token = %q, want %q", got, token)
		}

		switch r.URL.Path {
		case "/r/talk/m/" + messageID:
			if r.Method != http.MethodGet {
				t.Errorf("data method = %s", r.Method)
			}
			w.Header().Set("Content-Type", "image/jpeg")
			w.Header().Set("Content-Disposition", `inline; filename="fallback.jpg"`)
			_, _ = w.Write([]byte("image-data"))

		case "/r/talk/m/" + messageID + "/object_info.obs":
			_, _ = w.Write([]byte(`{"name":"original-photo.jpg"}`))

		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	httpClient, err := transport.New(server.URL, "TestApp", "TestAgent", "en", 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer httpClient.CloseIdleConnections()

	client := &Client{
		transport: httpClient,
		host:      server.URL,
	}

	media, err := client.DownloadMessageData(context.Background(), messageID, token)
	if err != nil {
		t.Fatal(err)
	}
	if string(media.Data) != "image-data" {
		t.Errorf("data = %q", media.Data)
	}
	if media.FileName != "original-photo.jpg" {
		t.Errorf("filename = %q", media.FileName)
	}
	if media.ContentType != "image/jpeg" {
		t.Errorf("content type = %q", media.ContentType)
	}
}

func TestDownloadMediaByURL(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for _, name := range []string{
			"X-Line-Access",
			"X-Line-Application",
			"X-LAL",
			"X-LPV",
			"X-LHM",
		} {
			if got := r.Header.Get(name); got != "" {
				t.Errorf("%s unexpectedly sent: %q", name, got)
			}
		}
		w.Header().Set("Content-Type", "image/png")
		w.Header().Set("Content-Disposition", `attachment; filename="external.png"`)
		_, _ = w.Write([]byte("external-image"))
	}))
	defer server.Close()

	httpClient, err := transport.New(server.URL, "TestApp", "TestAgent", "en", 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer httpClient.CloseIdleConnections()

	client := &Client{transport: httpClient, host: server.URL}
	media, err := client.DownloadMediaByURL(context.Background(), server.URL+"/download")
	if err != nil {
		t.Fatal(err)
	}
	if string(media.Data) != "external-image" {
		t.Errorf("data = %q", media.Data)
	}
	if media.FileName != "external.png" {
		t.Errorf("filename = %q", media.FileName)
	}
	if media.ContentType != "image/png" {
		t.Errorf("content type = %q", media.ContentType)
	}
}

func TestDownloadMediaByURLRejectsInvalidURL(t *testing.T) {
	httpClient, err := transport.New("https://example.com", "TestApp", "TestAgent", "en", 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer httpClient.CloseIdleConnections()

	client := &Client{transport: httpClient}
	for _, rawURL := range []string{
		"",
		"file:///etc/passwd",
		"ftp://example.com/image.jpg",
		"https://user:password@example.com/image.jpg",
	} {
		if _, err := client.DownloadMediaByURL(context.Background(), rawURL); err == nil {
			t.Errorf("expected invalid URL error for %q", rawURL)
		}
	}
}
