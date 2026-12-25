package client

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"
)

const obsGeneralFeatureType int32 = 2

func parseOBSGeneralAccessToken(result any) (string, time.Duration, error) {
	var raw string

	switch value := result.(type) {
	case string:
		raw = value
	case []byte:
		raw = string(value)
	default:
		return "", 0, fmt.Errorf("unexpected RPC result type %T", result)
	}

	ttlText, token, ok := strings.Cut(raw, "\x1e")
	if !ok {
		return "", 0, fmt.Errorf("response is missing TTL separator")
	}

	ttlSeconds, err := strconv.ParseInt(strings.TrimSpace(ttlText), 10, 64)
	if err != nil || ttlSeconds <= 0 {
		return "", 0, fmt.Errorf("response contains an invalid TTL")
	}

	maxTTL := int64((1<<63 - 1) / int64(time.Second))
	if ttlSeconds > maxTTL {
		return "", 0, fmt.Errorf("response TTL is out of range")
	}

	token = strings.TrimSpace(token)
	if token == "" {
		return "", 0, fmt.Errorf("response contains an empty encrypted token")
	}

	return token, time.Duration(ttlSeconds) * time.Second, nil
}

func (c *Client) obsGeneralAccessToken(ctx context.Context) (string, error) {
	if c == nil || c.Talk == nil {
		return "", fmt.Errorf("LINE client is not initialized")
	}
	if ctx == nil {
		ctx = context.Background()
	}

	c.obsTokenMu.Lock()
	defer c.obsTokenMu.Unlock()

	now := time.Now()
	if c.obsToken != "" && now.Before(c.obsTokenUntil) {
		return c.obsToken, nil
	}

	c.obsToken = ""
	c.obsTokenUntil = time.Time{}

	result, err := c.AcquireEncryptedAccessToken(ctx, obsGeneralFeatureType)
	if err != nil {
		return "", fmt.Errorf("acquireEncryptedAccessToken: %w", err)
	}

	token, ttl, err := parseOBSGeneralAccessToken(result)
	if err != nil {
		return "", fmt.Errorf("parse OBS_GENERAL token response: %w", err)
	}

	// Refresh before server-side expiry; use at most a 60-second buffer.
	buffer := ttl / 10
	if buffer > 60*time.Second {
		buffer = 60 * time.Second
	}
	cacheTTL := ttl - buffer
	if cacheTTL <= 0 {
		cacheTTL = ttl
	}

	c.obsToken = token
	c.obsTokenUntil = time.Now().Add(cacheTTL)

	return token, nil
}
