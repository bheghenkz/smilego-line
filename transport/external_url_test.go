package transport

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestGetExternalURLDoesNotSendLINEHeaders(t *testing.T) {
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
		if got := r.Header.Get("Accept"); got != "application/json, text/plain, */*" {
			t.Errorf("Accept = %q", got)
		}
		_, _ = w.Write([]byte("external-image"))
	}))
	defer server.Close()

	client, err := New(server.URL, "TestApp", "TestAgent", "en", 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer client.CloseIdleConnections()

	body, _, err := client.GetExternalURL(context.Background(), server.URL)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != "external-image" {
		t.Fatalf("body = %q", body)
	}
}
