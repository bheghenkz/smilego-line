package obs

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"mime"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"strings"
)

type UploadResult struct {
	ObjID   string
	ObjHash string
	Headers http.Header
}

func (c *Client) UploadProfileImage(
	ctx context.Context,
	mid string,
	data []byte,
	fileName string,
	accessToken string,
) (*UploadResult, error) {
	if c == nil || c.transport == nil {
		return nil, errors.New("OBS client is not initialized")
	}
	if !strings.HasPrefix(mid, "u") {
		return nil, errors.New("invalid profile MID")
	}
	if len(data) == 0 {
		return nil, errors.New("profile image is empty")
	}
	if ctx == nil {
		ctx = context.Background()
	}

	fileName = strings.TrimSpace(fileName)
	if fileName == "" {
		fileName = "profile.jpg"
	}

	params, err := json.Marshal(map[string]string{
		"oid": mid, "type": "image", "ver": "2.0",
		"cat": "original", "name": fileName,
	})
	if err != nil {
		return nil, fmt.Errorf("encode profile upload parameters: %w", err)
	}

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)

	if err := writer.WriteField("params", string(params)); err != nil {
		return nil, fmt.Errorf("write profile upload params: %w", err)
	}

	disposition := mime.FormatMediaType("form-data", map[string]string{
		"name": "file", "filename": fileName,
	})
	part, err := writer.CreatePart(textproto.MIMEHeader{
		"Content-Disposition": {disposition},
		"Content-Type":        {"image/jpeg"},
	})
	if err != nil {
		return nil, fmt.Errorf("create profile image part: %w", err)
	}
	if _, err := part.Write(data); err != nil {
		return nil, fmt.Errorf("write profile image: %w", err)
	}

	contentType := writer.FormDataContentType()
	if err := writer.Close(); err != nil {
		return nil, fmt.Errorf("finalize profile multipart: %w", err)
	}

	endpoints := c.profileUploadURLs
	if len(endpoints) == 0 {
		endpoints = []string{
			"https://obs-sg.line-apps.com/talk/p/upload.nhn",
			"https://obs-jp.line-apps.com/talk/p/upload.nhn",
		}
	}

	headers := make(http.Header)
	headers.Set("Content-Type", contentType)

	var lastErr error
	for _, endpoint := range endpoints {
		_, responseHeaders, _, requestErr := c.transport.PostURLWithStatus(
			ctx, endpoint, body.Bytes(), accessToken, headers,
		)
		if requestErr != nil {
			lastErr = requestErr
			continue
		}
		if responseHeaders == nil {
			responseHeaders = make(http.Header)
		}
		return &UploadResult{
			ObjID:   responseHeaders.Get("x-obs-oid"),
			ObjHash: responseHeaders.Get("x-obs-hash"),
			Headers: responseHeaders.Clone(),
		}, nil
	}

	if lastErr == nil {
		lastErr = errors.New("no profile upload endpoint configured")
	}
	return nil, fmt.Errorf("upload profile image to LINE OBS: %w", lastErr)
}
