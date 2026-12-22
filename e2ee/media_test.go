package e2ee

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"io"
	"testing"

	"golang.org/x/crypto/hkdf"
)

func makeTestEncryptedMedia(t *testing.T, plain []byte, chunked bool) ([]byte, string) {
	t.Helper()

	keyMaterial := []byte("obs-media-test-key-material-0123456789")
	reader := hkdf.New(sha256.New, keyMaterial, nil, []byte("FileEncryption"))

	derived := make([]byte, 76)
	if _, err := io.ReadFull(reader, derived); err != nil {
		t.Fatal(err)
	}

	block, err := aes.NewCipher(derived[:32])
	if err != nil {
		t.Fatal(err)
	}

	nonce := make([]byte, aes.BlockSize)
	copy(nonce, derived[64:76])

	encrypted := make([]byte, len(plain))
	cipher.NewCTR(block, nonce).XORKeyStream(encrypted, plain)

	macInput := encrypted
	if chunked {
		macInput = mediaChunkDigests(encrypted)
	}

	mac := hmac.New(sha256.New, derived[32:64])
	_, _ = mac.Write(macInput)

	raw := append(append([]byte(nil), encrypted...), mac.Sum(nil)...)
	return raw, base64.StdEncoding.EncodeToString(keyMaterial)
}

func TestDecryptByKeyMaterialWholeCiphertextHMAC(t *testing.T) {
	plain := []byte("SmileGo OBS E2EE media test")
	raw, key := makeTestEncryptedMedia(t, plain, false)

	got, err := (&Manager{}).DecryptByKeyMaterial(raw, key)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, plain) {
		t.Fatalf("decrypted data mismatch: got %q, want %q", got, plain)
	}
}

func TestDecryptByKeyMaterialChunkDigestHMAC(t *testing.T) {
	plain := bytes.Repeat([]byte("smilego-obs-media-"), 20000)
	raw, key := makeTestEncryptedMedia(t, plain, true)

	got, err := (&Manager{}).DecryptByKeyMaterial(raw, key)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, plain) {
		t.Fatal("decrypted chunked media does not match original")
	}
}

func TestDecryptByKeyMaterialRejectsTamperedData(t *testing.T) {
	plain := bytes.Repeat([]byte("integrity-check-"), 1000)
	raw, key := makeTestEncryptedMedia(t, plain, false)

	raw[0] ^= 0xff

	if _, err := (&Manager{}).DecryptByKeyMaterial(raw, key); err == nil {
		t.Fatal("expected HMAC verification failure for modified media")
	}
}
