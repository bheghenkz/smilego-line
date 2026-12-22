package client

import (
	"errors"
	"reflect"
	"testing"

	"github.com/bheghenkz/smilego-line/storage"
)

func TestMergePrimaryTokenSessionPreservesSameMID(t *testing.T) {
	previous := storage.Session{
		AccessToken:    "old-access",
		RefreshToken:   "old-refresh",
		PrimaryToken:   "old-primary",
		TokenRefreshAt: 12345,
		Application:    "OLD-APP",
		UserAgent:      "OLD-UA",
		Certificate:    "certificate-data",
		MID:            "u-same",
		QRPrivateKey:   "private-key-data",
		E2EEMetadata:   map[string]any{"version": float64(1)},
		DeviceKeys: []storage.DeviceKey{
			{KeyID: 7, Version: 1, PrivateKey: "device-private", PublicKey: "device-public"},
		},
		SyncState: storage.SyncState{
			Revision: 10, GlobalRevision: 20, IndividualRevision: 30,
		},
	}

	got := mergePrimaryTokenSession(previous, "u-same", "new-primary", "NEW-APP", "NEW-UA", "15")

	if got.PrimaryToken != "new-primary" {
		t.Fatalf("PrimaryToken = %q", got.PrimaryToken)
	}
	if got.AccessToken != "" || got.RefreshToken != "" || got.TokenRefreshAt != 0 {
		t.Fatalf("old token fields were not cleared: %+v", got)
	}
	if got.MID != previous.MID ||
		got.Certificate != previous.Certificate ||
		got.QRPrivateKey != previous.QRPrivateKey ||
		!reflect.DeepEqual(got.E2EEMetadata, previous.E2EEMetadata) ||
		!reflect.DeepEqual(got.DeviceKeys, previous.DeviceKeys) ||
		got.SyncState != previous.SyncState {
		t.Fatalf("same-MID E2EE/session data was not preserved: %+v", got)
	}
	if got.Application != "NEW-APP" || got.UserAgent != "NEW-UA" || got.SystemVersion != "15" {
		t.Fatalf("application/user-agent not updated: %+v", got)
	}
}

func TestMergePrimaryTokenSessionDoesNotPreserveDifferentMID(t *testing.T) {
	previous := storage.Session{
		AccessToken:  "old-access",
		RefreshToken: "old-refresh",
		MID:          "u-old",
		Certificate:  "old-certificate",
		QRPrivateKey: "old-private-key",
		E2EEMetadata: map[string]any{"secret": "old"},
		DeviceKeys: []storage.DeviceKey{
			{KeyID: 9, PrivateKey: "old-device-private"},
		},
		SyncState: storage.SyncState{Revision: 999},
	}

	got := mergePrimaryTokenSession(previous, "u-new", "new-primary", "APP", "UA", "16")

	if got.MID != "u-new" || got.PrimaryToken != "new-primary" {
		t.Fatalf("new account identity/token not set: %+v", got)
	}
	if got.AccessToken != "" || got.RefreshToken != "" || got.TokenRefreshAt != 0 {
		t.Fatalf("old token fields were not cleared: %+v", got)
	}
	if got.Certificate != "" || got.QRPrivateKey != "" ||
		got.E2EEMetadata != nil || len(got.DeviceKeys) != 0 ||
		got.SyncState != (storage.SyncState{}) {
		t.Fatalf("old account E2EE/sync data leaked: %+v", got)
	}
}

func TestPersistDeviceKeyRetriesAfterSaveFailureWithoutDuplicate(t *testing.T) {
	key := storage.DeviceKey{
		KeyID:      42,
		Version:    1,
		PrivateKey: "private-key",
		PublicKey:  "public-key",
	}

	session := storage.Session{
		DeviceKeys: []storage.DeviceKey{{
			KeyID:      42,
			Version:    1,
			PrivateKey: "old-private-key",
			PublicKey:  "old-public-key",
		}},
	}

	saveFailure := errors.New("simulated disk failure")
	attempts := 0

	save := func(saved storage.Session) error {
		attempts++
		if attempts == 1 {
			return saveFailure
		}
		if len(saved.DeviceKeys) != 1 {
			t.Fatalf("saved DeviceKeys count = %d, want 1", len(saved.DeviceKeys))
		}
		if saved.DeviceKeys[0] != key {
			t.Fatalf("saved key = %+v, want %+v", saved.DeviceKeys[0], key)
		}
		return nil
	}

	if err := persistDeviceKey(&session, key, save); !errors.Is(err, saveFailure) {
		t.Fatalf("first save error = %v, want %v", err, saveFailure)
	}

	if err := persistDeviceKey(&session, key, save); err != nil {
		t.Fatalf("retry save failed: %v", err)
	}

	if attempts != 2 {
		t.Fatalf("save attempts = %d, want 2", attempts)
	}
	if len(session.DeviceKeys) != 1 {
		t.Fatalf("DeviceKeys count = %d, want 1", len(session.DeviceKeys))
	}
	if session.DeviceKeys[0] != key {
		t.Fatalf("persisted key = %+v, want %+v", session.DeviceKeys[0], key)
	}
}
