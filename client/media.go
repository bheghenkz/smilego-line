package client

import (
	"context"
	"fmt"
	"strings"

	"github.com/bheghenkz/smilego-line/obs"
)

// DownloadMediaByE2EE downloads and decrypts an E2EE media message.
func (c *Client) DownloadMediaByE2EE(ctx context.Context, message Message) (*obs.Media, error) {
	if c == nil || c.Transport == nil || c.E2EE == nil {
		return nil, fmt.Errorf("LINE client is not initialized")
	}
	if ctx == nil {
		ctx = context.Background()
	}

	if c.accessToken() == "" {
		return nil, fmt.Errorf("LINE access token is empty")
	}

	obsToken, err := c.obsGeneralAccessToken(ctx)
	if err != nil {
		return nil, fmt.Errorf("acquire OBS_GENERAL access token: %w", err)
	}

	mediaClient := obs.New(c.Transport, c.E2EE)
	obsMessage := obs.Message{
		ID:          message.ID,
		To:          message.To,
		From:        message.From,
		ToType:      message.ToType,
		ContentType: message.ContentType,
		Metadata:    message.Metadata,
		Chunks:      message.Chunks,
	}

	return mediaClient.DownloadMediaByE2EE(ctx, obsMessage, obsToken)
}

// DownloadMedia automatically selects the appropriate LINE media download flow.
func (c *Client) DownloadMedia(ctx context.Context, message Message) (*obs.Media, error) {
	if c == nil || c.Transport == nil {
		return nil, fmt.Errorf("LINE client is not initialized")
	}

	mediaClient := obs.New(c.Transport, c.E2EE)

	if downloadURL := clientMediaMetadataString(message.Metadata, "DOWNLOAD_URL"); downloadURL != "" {
		return mediaClient.DownloadMediaByURL(ctx, downloadURL)
	}

	if len(message.Chunks) > 0 {
		return c.DownloadMediaByE2EE(ctx, message)
	}

	return mediaClient.DownloadMessageData(ctx, message.ID, c.accessToken())
}

func clientMediaMetadataString(metadata map[any]any, key string) string {
	if metadata == nil {
		return ""
	}

	wanted := strings.ToUpper(strings.TrimSpace(key))
	for rawKey, value := range metadata {
		name, ok := rawKey.(string)
		if !ok || strings.ToUpper(strings.TrimSpace(name)) != wanted {
			continue
		}

		result, ok := value.(string)
		if !ok {
			return ""
		}
		return strings.TrimSpace(result)
	}
	return ""
}
