package obs

import (
	"context"
	"encoding/json"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/bheghenkz/smilego-line/transport"
)

func newUploadTestClient(t *testing.T, endpoint string) *Client {
	t.Helper()
	httpClient, err := transport.New(endpoint, "TestApp", "TestAgent", "en", 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(httpClient.CloseIdleConnections)
	return &Client{
		transport:         httpClient,
		profileUploadURLs: []string{endpoint + "/talk/p/upload.nhn"},
	}
}

func TestUploadProfileImageMultipart(t *testing.T) {
	const imageData = "test-image-binary"
	const fileName = "profile.jpg"
	const userMID = "u123456"

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/talk/p/upload.nhn" {
			t.Errorf("request = %s %s", r.Method, r.URL.Path)
		}
		if got := r.Header.Get("X-Line-Access"); got != "test-token" {
			t.Errorf("access token = %q", got)
		}

		mediaType, params, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if err != nil || mediaType != "multipart/form-data" || params["boundary"] == "" {
			t.Errorf("invalid multipart content type: %q (%v)", r.Header.Get("Content-Type"), err)
			return
		}

		reader := multipart.NewReader(r.Body, params["boundary"])
		form, err := reader.ReadForm(1 << 20)
		if err != nil {
			t.Errorf("parse multipart: %v", err)
			return
		}
		defer form.RemoveAll()

		var uploadParams map[string]string
		if err := json.Unmarshal([]byte(firstValue(form.Value["params"])), &uploadParams); err != nil {
			t.Errorf("decode params: %v", err)
		}
		if uploadParams["oid"] != userMID ||
			uploadParams["type"] != "image" ||
			uploadParams["ver"] != "2.0" ||
			uploadParams["cat"] != "original" ||
			uploadParams["name"] != fileName {
			t.Errorf("unexpected params: %#v", uploadParams)
		}

		files := form.File["file"]
		if len(files) != 1 {
			t.Errorf("file parts = %d, want 1", len(files))
			return
		}
		if files[0].Filename != fileName {
			t.Errorf("filename = %q", files[0].Filename)
		}
		file, err := files[0].Open()
		if err != nil {
			t.Errorf("open uploaded file: %v", err)
			return
		}
		defer file.Close()
		got, err := io.ReadAll(file)
		if err != nil || string(got) != imageData {
			t.Errorf("uploaded file data = %q, err = %v", got, err)
		}

		w.Header().Set("x-obs-oid", "uploaded-object-id")
		w.Header().Set("x-obs-hash", "uploaded-object-hash")
		w.WriteHeader(http.StatusCreated)
	}))
	defer server.Close()

	client := newUploadTestClient(t, server.URL)
	result, err := client.UploadProfileImage(
		context.Background(), userMID, []byte(imageData), fileName, "test-token",
	)
	if err != nil {
		t.Fatal(err)
	}
	if result.ObjID != "uploaded-object-id" || result.ObjHash != "uploaded-object-hash" {
		t.Errorf("unexpected result: %#v", result)
	}
}

func firstValue(values []string) string {
	if len(values) == 0 {
		return ""
	}
	return values[0]
}

func TestUploadProfileImageAcceptsHTTP200(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := newUploadTestClient(t, server.URL)
	if _, err := client.UploadProfileImage(
		context.Background(), "u123", []byte("image"), "profile.jpg", "test-token",
	); err != nil {
		t.Fatalf("HTTP 200 should be accepted: %v", err)
	}
}

func TestUploadProfileImageRejectsInvalidInput(t *testing.T) {
	client := &Client{}
	if _, err := client.UploadProfileImage(
		context.Background(), "u123", []byte("image"), "a.jpg", "",
	); err == nil {
		t.Fatal("expected uninitialized client error")
	}
}
