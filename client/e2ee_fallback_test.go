package client

import (
	"errors"
	"fmt"
	"reflect"
	"testing"

	"github.com/bheghenkz/smilego-line/service"
)

func TestSendWithE2EEFallback(t *testing.T) {
	err82 := &service.Error{
		Method:  "sendMessage",
		Details: map[int16]any{1: int64(82)},
	}
	err98 := &service.Error{
		Method: "sendMessage",
		Details: map[int16]any{
			1: int64(98),
			2: "member settings off",
		},
	}
	err98Other := &service.Error{
		Method: "sendMessage",
		Details: map[int16]any{
			1: int64(98),
			2: "other reason",
		},
	}

	errOther := errors.New("network timeout")
	encryptedFailure := errors.New("encrypted send failed")

	tests := []struct {
		name           string
		knownEncrypted bool
		plainErr       error
		encryptedErr   error
		wantCalls      []string
		wantMark       bool
		wantUnmark     bool
		wantErr        error
		wantResult     any
	}{
		{
			name:       "plain succeeds",
			wantCalls:  []string{"plain"},
			wantResult: "plain-result",
		},
		{
			name:       "code 82 retries encrypted",
			plainErr:   fmt.Errorf("wrapped: %w", err82),
			wantCalls:  []string{"plain", "encrypted"},
			wantMark:   true,
			wantResult: "encrypted-result",
		},
		{
			name:       "plain code 98 does not retry encrypted",
			plainErr:   err98,
			wantCalls:  []string{"plain"},
			wantErr:    err98,
			wantResult: "plain-result",
		},
		{
			name:       "code 98 other reason does not retry",
			plainErr:   err98Other,
			wantCalls:  []string{"plain"},
			wantErr:    err98Other,
			wantResult: "plain-result",
		},
		{
			name:       "network error does not retry",
			plainErr:   errOther,
			wantCalls:  []string{"plain"},
			wantErr:    errOther,
			wantResult: "plain-result",
		},
		{
			name:           "known encrypted sends encrypted",
			knownEncrypted: true,
			wantCalls:      []string{"encrypted"},
			wantMark:       true,
			wantResult:     "encrypted-result",
		},
		{
			name:           "known encrypted generic failure",
			knownEncrypted: true,
			encryptedErr:   encryptedFailure,
			wantCalls:      []string{"encrypted"},
			wantErr:        encryptedFailure,
			wantResult:     "encrypted-result",
		},
		{
			name:           "known encrypted code 98 falls back to plain",
			knownEncrypted: true,
			encryptedErr:   fmt.Errorf("wrapped: %w", err98),
			wantCalls:      []string{"encrypted", "plain"},
			wantUnmark:     true,
			wantResult:     "plain-result",
		},
		{
			name:           "known encrypted code 98 plain fallback fails",
			knownEncrypted: true,
			encryptedErr:   err98,
			plainErr:       errOther,
			wantCalls:      []string{"encrypted", "plain"},
			wantUnmark:     true,
			wantErr:        errOther,
			wantResult:     "plain-result",
		},
		{
			name:         "encrypted retry failure",
			plainErr:     err82,
			encryptedErr: encryptedFailure,
			wantCalls:    []string{"plain", "encrypted"},
			wantErr:      encryptedFailure,
			wantResult:   "encrypted-result",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var calls []string
			marked := false
			unmarked := false

			result, err := sendWithE2EEFallback(
				tt.knownEncrypted,
				func() (any, error) {
					calls = append(calls, "plain")
					return "plain-result", tt.plainErr
				},
				func() (any, error) {
					calls = append(calls, "encrypted")
					return "encrypted-result", tt.encryptedErr
				},
				func() {
					marked = true
				},
				func() {
					unmarked = true
				},
			)

			if !reflect.DeepEqual(calls, tt.wantCalls) {
				t.Fatalf("calls = %v, want %v", calls, tt.wantCalls)
			}
			if marked != tt.wantMark {
				t.Fatalf("marked = %v, want %v", marked, tt.wantMark)
			}
			if unmarked != tt.wantUnmark {
				t.Fatalf("unmarked = %v, want %v", unmarked, tt.wantUnmark)
			}
			if tt.wantErr == nil {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
			} else if err == nil || !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want wrapped error %v", err, tt.wantErr)
			}
			if result != tt.wantResult {
				t.Fatalf("result = %v, want %v", result, tt.wantResult)
			}
		})
	}
}
