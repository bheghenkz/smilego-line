package service

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/bheghenkz/smilego-line/protocol"
	"github.com/bheghenkz/smilego-line/transport"
)

func TestCallRecognizesServiceErrorCode82(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response, err := protocol.EncodeCall("sendMessage", []protocol.Field{
			protocol.F(1, protocol.Struct, []protocol.Field{
				protocol.F(1, protocol.I64, int64(82)),
			}),
		}, 1)
		if err != nil {
			t.Errorf("encode response: %v", err)
			w.WriteHeader(500)
			return
		}

		// Thrift message type CALL -> REPLY.
		response[1] = 0x41
		w.Header().Set("Content-Type", "application/x-thrift")
		_, _ = w.Write(response)
	}))
	defer server.Close()

	httpClient, err := transport.New(server.URL, "test-app", "test-agent", "en", 0)
	if err != nil {
		t.Fatalf("create transport: %v", err)
	}

	svc := New(httpClient, "/talk")
	_, err = svc.Call(context.Background(), "sendMessage", nil, "test-token")
	if err == nil {
		t.Fatal("expected service error")
	}

	var serviceErr *Error
	if !errors.As(err, &serviceErr) {
		t.Fatalf("expected *service.Error, got %T: %v", err, err)
	}

	code, ok := serviceErr.Code()
	if !ok || code != 82 {
		t.Fatalf("expected error code 82, got code=%d ok=%v", code, ok)
	}
}
