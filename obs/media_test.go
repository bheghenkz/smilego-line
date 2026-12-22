package obs

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"testing"
)

func TestBuildTalkMetaBinaryStruct(t *testing.T) {
	got, err := buildTalkMeta("abc")
	if err != nil {
		t.Fatal(err)
	}

	jsonBytes, err := base64.StdEncoding.DecodeString(got)
	if err != nil {
		t.Fatal(err)
	}

	var envelope map[string]string
	if err := json.Unmarshal(jsonBytes, &envelope); err != nil {
		t.Fatal(err)
	}

	structBytes, err := base64.StdEncoding.DecodeString(envelope["message"])
	if err != nil {
		t.Fatal(err)
	}

	want := []byte{
		0x0b, 0x00, 0x04, 0x00, 0x00, 0x00, 0x03, 'a', 'b', 'c',
		0x0f, 0x00, 0x1b, 0x0c, 0x00, 0x00, 0x00, 0x00,
		0x00,
	}

	if string(structBytes) != string(want) {
		t.Fatalf("Binary Thrift mismatch:\n got: % x\nwant: % x", structBytes, want)
	}
}

func TestBuildTalkMetaRejectsEmptyMessageID(t *testing.T) {
	if _, err := buildTalkMeta(""); err == nil {
		t.Fatal("expected empty message ID to be rejected")
	}
}

func TestMetadataString(t *testing.T) {
	metadata := map[any]any{
		"SID": "  session-id  ",
		"OID": "object-id",
		"bad": 123,
	}

	if got := metadataString(metadata, "SID"); got != "session-id" {
		t.Fatalf("SID = %q", got)
	}
	if got := metadataString(metadata, "OID"); got != "object-id" {
		t.Fatalf("OID = %q", got)
	}
	if got := metadataString(metadata, "bad"); got != "" {
		t.Fatalf("non-string metadata = %q", got)
	}
	if got := metadataString(nil, "SID"); got != "" {
		t.Fatalf("nil metadata = %q", got)
	}
}

func TestResolveMediaContentType(t *testing.T) {
	headers := make(http.Header)
	headers.Set("Content-Type", "image/jpeg")

	if got := resolveMediaContentType(map[any]any{
		"contentType": "image/png",
	}, headers); got != "image/png" {
		t.Fatalf("metadata content type = %q", got)
	}

	if got := resolveMediaContentType(nil, headers); got != "image/jpeg" {
		t.Fatalf("response content type = %q", got)
	}

	if got := resolveMediaContentType(nil, nil); got != "" {
		t.Fatalf("empty content type = %q", got)
	}
}
