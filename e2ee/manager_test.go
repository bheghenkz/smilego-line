package e2ee

import (
	"context"
	"crypto/ecdh"
	"encoding/base64"
	"errors"
	"testing"
	"time"

	"github.com/bheghenkz/smilego-line/storage"
)

func TestOwnKeyWithoutSavedKeychain(t *testing.T) {
	manager := New(storage.Session{
		MID: "u0123456789abcdef",
	}, nil)

	_, err := manager.ownKey(0)
	if !errors.Is(err, ErrDeviceKeyNotFound) {
		t.Fatalf("ownKey error = %v, want ErrDeviceKeyNotFound", err)
	}
}

func TestOwnKeyRejectsInvalidSavedDeviceKey(t *testing.T) {
	manager := New(storage.Session{
		DeviceKeys: []storage.DeviceKey{
			{
				KeyID:      123,
				Version:    1,
				PrivateKey: "invalid-base64",
				PublicKey:  "invalid-base64",
			},
		},
	}, nil)

	_, err := manager.ownKey(123)
	if err == nil {
		t.Fatal("ownKey succeeded with an invalid saved device key")
	}
	if errors.Is(err, ErrDeviceKeyNotFound) {
		t.Fatalf("invalid key was incorrectly classified as missing: %v", err)
	}
}

func TestOwnKeyMissingIDIsSentinel(t *testing.T) {
	key := base64.StdEncoding.EncodeToString(make([]byte, 32))

	manager := New(storage.Session{
		DeviceKeys: []storage.DeviceKey{
			{
				KeyID:      123,
				Version:    1,
				PrivateKey: key,
				PublicKey:  key,
			},
		},
	}, nil)

	_, err := manager.ownKey(456)
	if !errors.Is(err, ErrDeviceKeyNotFound) {
		t.Fatalf("ownKey error = %v, want ErrDeviceKeyNotFound", err)
	}
}

func TestSyncSelfKeyReusesPersistedDeviceKey(t *testing.T) {
	privateBytes := make([]byte, 32)
	privateBytes[0] = 7

	privateKey, err := ecdh.X25519().NewPrivateKey(privateBytes)
	if err != nil {
		t.Fatal(err)
	}

	key := storage.DeviceKey{
		KeyID:      123,
		Version:    1,
		PrivateKey: base64.StdEncoding.EncodeToString(privateKey.Bytes()),
		PublicKey:  base64.StdEncoding.EncodeToString(privateKey.PublicKey().Bytes()),
	}

	manager := New(storage.Session{
		MID:        "u0123456789abcdef",
		DeviceKeys: []storage.DeviceKey{key},
	}, nil)

	manager.direct[manager.session.MID] = negotiatedKey{
		id:      key.KeyID,
		version: key.Version,
		expires: time.Now().Add(time.Minute),
	}

	got, changed, err := manager.SyncSelfKey(context.Background())
	if err != nil {
		t.Fatalf("SyncSelfKey returned error: %v", err)
	}
	if !changed {
		t.Fatal("SyncSelfKey changed = false, want true for persistence retry")
	}
	if got != key {
		t.Fatalf("returned key = %+v, want %+v", got, key)
	}
	if len(manager.session.DeviceKeys) != 1 {
		t.Fatalf("DeviceKeys count = %d, want 1", len(manager.session.DeviceKeys))
	}
}
