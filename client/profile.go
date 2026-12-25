package client

import (
	"context"
	"fmt"
	"strings"

	"github.com/bheghenkz/smilego-line/obs"
	"github.com/bheghenkz/smilego-line/protocol"
	"github.com/bheghenkz/smilego-line/service"
)

// UploadProfileImage uploads an image to the current account's profile.
func (c *Client) UploadProfileImage(
	ctx context.Context,
	data []byte,
	fileName string,
) (*obs.UploadResult, error) {
	if c == nil || c.Transport == nil {
		return nil, fmt.Errorf("LINE client is not initialized")
	}

	c.sessionMu.RLock()
	mid := strings.TrimSpace(c.Session.MID)
	c.sessionMu.RUnlock()

	if mid == "" {
		return nil, fmt.Errorf("LINE profile MID is unavailable")
	}

	mediaClient := obs.New(c.Transport, c.E2EE)
	return mediaClient.UploadProfileImage(
		ctx,
		mid,
		data,
		fileName,
		c.accessToken(),
	)
}

// UpdateProfileCover uploads and applies an image as the current LINE home cover.
func (c *Client) UpdateProfileCover(ctx context.Context, data []byte) (*obs.CoverResult, error) {
	if c == nil || c.Transport == nil {
		return nil, fmt.Errorf("LINE client is not initialized")
	}
	if ctx == nil {
		ctx = context.Background()
	}

	c.sessionMu.RLock()
	mid := strings.TrimSpace(c.Session.MID)
	primaryToken := c.Session.PrimaryToken
	application := strings.TrimSpace(c.Config.Application)
	userAgent := strings.TrimSpace(c.Config.UserAgent)
	c.sessionMu.RUnlock()

	if !strings.HasPrefix(mid, "u") {
		return nil, fmt.Errorf("invalid profile MID")
	}
	if application == "" || userAgent == "" {
		return nil, fmt.Errorf("LINE application or user-agent is empty")
	}

	channelService := service.New(c.Transport, "/CH4")
	channelService.SetAccessToken(c.accessToken())
	if primaryToken == "" {
		channelService.SetTokenRefresher(c.refreshExpiredAccessToken)
	}
	result, err := channelService.Call(
		ctx,
		"approveChannelAndIssueChannelToken",
		[]protocol.Field{protocol.F(1, protocol.String, "1341209850")},
		c.accessToken(),
	)
	if err != nil {
		return nil, fmt.Errorf("issue Timeline channel token: %w", err)
	}

	fields, ok := result.(map[int16]any)
	if !ok {
		return nil, fmt.Errorf("unexpected Timeline channel-token response: %T", result)
	}
	channelToken, ok := fields[5].(string)
	if !ok || strings.TrimSpace(channelToken) == "" {
		return nil, fmt.Errorf("Timeline channel access token is missing")
	}

	mediaClient := obs.New(c.Transport, c.E2EE)
	return mediaClient.UpdateProfileCover(
		ctx, mid, data, c.accessToken(), channelToken, application, userAgent,
	)
}
