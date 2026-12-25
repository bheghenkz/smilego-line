package client

import (
	"testing"
	"time"
)

func TestParseOBSGeneralAccessToken(t *testing.T) {
	token, ttl, err := parseOBSGeneralAccessToken("3600\x1eencrypted-token")
	if err != nil {
		t.Fatal(err)
	}
	if token != "encrypted-token" {
		t.Fatalf("unexpected token: %q", token)
	}
	if ttl != time.Hour {
		t.Fatalf("unexpected TTL: %s", ttl)
	}
}

func TestParseOBSGeneralAccessTokenBytes(t *testing.T) {
	token, ttl, err := parseOBSGeneralAccessToken([]byte("120\x1etoken-bytes"))
	if err != nil {
		t.Fatal(err)
	}
	if token != "token-bytes" || ttl != 2*time.Minute {
		t.Fatalf("unexpected result: token=%q ttl=%s", token, ttl)
	}
}

func TestParseOBSGeneralAccessTokenRejectsInvalidResponses(t *testing.T) {
	tests := []struct {
		name   string
		result any
	}{
		{name: "wrong type", result: map[string]any{}},
		{name: "missing separator", result: "3600-token"},
		{name: "invalid TTL", result: "invalid\x1etoken"},
		{name: "zero TTL", result: "0\x1etoken"},
		{name: "empty token", result: "3600\x1e"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, _, err := parseOBSGeneralAccessToken(tt.result); err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}
