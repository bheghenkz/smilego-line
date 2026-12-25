package obs

import (
	"context"
	"crypto/md5"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

const (
	coverUploadEndpoint = "https://obs-jp.line-apps.com/myhome/c/upload.nhn"
	coverReadJP         = "https://obs-jp.line-apps.com/r/myhome/c/"
	coverReadSG         = "https://obs-sg.line-apps.com/r/myhome/c/"
	coverApplyEndpoint  = "https://ga2.line.naver.jp/hm/api/v1/home/cover.json"
)

type CoverResult struct {
	ObjectID     string
	UploadStatus int
	ApplyStatus  int
	Response     []byte
}

func (c *Client) UpdateProfileCover(
	ctx context.Context,
	mid string,
	data []byte,
	accessToken string,
	channelToken string,
	application string,
	userAgent string,
) (*CoverResult, error) {
	if c == nil || c.transport == nil {
		return nil, errors.New("OBS client is not initialized")
	}
	if !strings.HasPrefix(mid, "u") {
		return nil, errors.New("invalid profile MID")
	}
	if len(data) == 0 {
		return nil, errors.New("profile cover image is empty")
	}
	if accessToken == "" || channelToken == "" {
		return nil, errors.New("LINE access token or Timeline channel token is empty")
	}
	if application == "" || userAgent == "" {
		return nil, errors.New("LINE application or user-agent is empty")
	}
	if ctx == nil {
		ctx = context.Background()
	}

	now := fmt.Sprintf("%d", time.Now().UnixMilli())
	hash := md5.Sum([]byte("Linepoll-Client_" + now))
	objectID := hex.EncodeToString(hash[:])

	params, err := json.Marshal(map[string]string{
		"name": now, "userid": mid, "oid": objectID,
		"type": "image", "ver": "1.0",
	})
	if err != nil {
		return nil, fmt.Errorf("encode cover OBS parameters: %w", err)
	}

	uploadURL := c.coverUploadURL
	if uploadURL == "" {
		uploadURL = coverUploadEndpoint
	}
	headers := make(http.Header)
	headers.Set("User-Agent", userAgent)
	headers.Set("X-Line-Mid", mid)
	headers.Set("X-Line-Application", application)
	headers.Set("X-Line-ChannelToken", channelToken)
	headers.Set("Content-Type", "image/jpeg")
	headers.Set("x-obs-params", base64.StdEncoding.EncodeToString(params))

	_, _, uploadStatus, err := c.transport.PostURLWithStatus(
		ctx, uploadURL, data, accessToken, headers,
	)
	if err != nil {
		return nil, fmt.Errorf("upload profile cover to OBS: %w", err)
	}
	if uploadStatus != http.StatusCreated {
		return nil, fmt.Errorf("upload profile cover: expected HTTP 201, got %d", uploadStatus)
	}

	readURLs := c.coverReadURLs
	if len(readURLs) == 0 {
		readURLs = []string{coverReadJP, coverReadSG}
	}
	verified := false
	for _, baseURL := range readURLs {
		_, _, status, _ := c.transport.GetURLWithStatus(
			ctx,
			strings.TrimRight(baseURL, "/")+"/"+objectID,
			"",
			http.Header{"Range": []string{"bytes=0-0"}},
		)
		if status == http.StatusPartialContent ||
			status == http.StatusOK ||
			status == http.StatusForbidden {
			verified = true
			break
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
	}
	if !verified {
		return nil, fmt.Errorf("uploaded cover object %s could not be verified", objectID)
	}

	applyURL := c.coverApplyURL
	if applyURL == "" {
		applyURL = coverApplyEndpoint
	}
	body, err := json.Marshal(map[string]any{
		"homeId": mid, "coverObjectId": objectID,
		"storyShare": false, "meta": map[string]any{},
	})
	if err != nil {
		return nil, fmt.Errorf("encode cover apply request: %w", err)
	}

	applyHeaders := make(http.Header)
	applyHeaders.Set("Content-Type", "application/json")
	applyHeaders.Set("User-Agent", userAgent)
	applyHeaders.Set("X-Line-Mid", mid)
	applyHeaders.Set("X-Line-Application", application)
	applyHeaders.Set("X-Line-ChannelToken", channelToken)
	applyHeaders.Set("X-LHM", http.MethodPost)

	response, _, status, err := c.transport.PostURLWithStatus(
		ctx, applyURL, body, accessToken, applyHeaders,
	)
	if err != nil {
		return nil, fmt.Errorf("apply profile cover: %w", err)
	}
	return &CoverResult{
		ObjectID: objectID, UploadStatus: uploadStatus,
		ApplyStatus: status, Response: response,
	}, nil
}
