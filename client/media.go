package client

import (
	"context"
	"fmt"

	"github.com/bheghenkz/smilego-line/obs"
)

// DownloadMediaByE2EE downloads and decrypts an E2EE media message.
func (c *Client) DownloadMediaByE2EE(ctx context.Context, message Message) (*obs.Media, error) {
	if c == nil || c.Transport == nil || c.E2EE == nil {
		return nil, fmt.Errorf("LINE client is not initialized")
	}

	mediaClient := obs.New(c.Transport, c.E2EE)
	return mediaClient.DownloadMediaByE2EE(ctx, obs.Message{
		ID:          message.ID,
		To:          message.To,
		From:        message.From,
		ToType:      message.ToType,
		ContentType: message.ContentType,
		Metadata:    message.Metadata,
		Chunks:      message.Chunks,
	}, c.accessToken())
}
