package client

import (
	"context"
	"fmt"
	"strings"

	"github.com/bheghenkz/smilego-line/service"
)

func (c *Client) UpdateDisplayName(ctx context.Context, value string) error {
	value = strings.TrimSpace(value)
	if value == "" {
		return fmt.Errorf("display name cannot be empty")
	}
	return c.Talk.UpdateProfileAttribute(
		ctx, c.accessToken(), service.ProfileAttributeDisplayName, value,
	)
}

func (c *Client) UpdateStatusMessage(ctx context.Context, value string) error {
	value = strings.TrimSpace(value)
	if value == "" {
		return fmt.Errorf("status message cannot be empty")
	}
	return c.Talk.UpdateProfileAttribute(
		ctx, c.accessToken(), service.ProfileAttributeStatusMessage, value,
	)
}
