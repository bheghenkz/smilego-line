package obs

import (
	"context"
	"encoding/json"
	"fmt"
	"mime"
	"net/http"
	"net/url"
	"path"
	"strings"
)

func (c *Client) DownloadMediaByURL(ctx context.Context, rawURL string) (*Media, error) {
	if c == nil || c.transport == nil {
		return nil, fmt.Errorf("OBS client is not initialized")
	}
	if ctx == nil {
		ctx = context.Background()
	}

	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || u.Host == "" ||
		(u.Scheme != "https" && u.Scheme != "http") || u.User != nil {
		return nil, fmt.Errorf("invalid media download URL")
	}

	data, responseHeaders, err := c.transport.GetExternalURL(ctx, u.String())
	if err != nil {
		return nil, fmt.Errorf("download media URL: %w", err)
	}

	fileName := path.Base(u.Path)
	if fileName == "." || fileName == "/" || fileName == "" {
		fileName = "line-media"
	}
	if responseHeaders != nil {
		if disposition := responseHeaders.Get("Content-Disposition"); disposition != "" {
			if _, params, parseErr := mime.ParseMediaType(disposition); parseErr == nil {
				if name := strings.TrimSpace(params["filename"]); name != "" {
					fileName = name
				}
			}
		}
	}

	return &Media{
		FileName:    fileName,
		ContentType: resolveMediaContentType(nil, responseHeaders),
		Data:        data,
	}, nil
}

func (c *Client) DownloadMessageData(ctx context.Context, messageID, accessToken string) (*Media, error) {
	if c == nil || c.transport == nil {
		return nil, fmt.Errorf("OBS client is not initialized")
	}
	if strings.TrimSpace(messageID) == "" {
		return nil, fmt.Errorf("message ID is missing")
	}
	if strings.TrimSpace(accessToken) == "" {
		return nil, fmt.Errorf("LINE access token is empty")
	}
	if ctx == nil {
		ctx = context.Background()
	}

	headers := make(http.Header)
	headers.Set("Accept", "application/json, text/plain, */*")

	endpoint := c.host + "/r/talk/m/" + url.PathEscape(messageID)
	data, responseHeaders, err := c.transport.GetURL(ctx, endpoint, accessToken, headers)
	if err != nil {
		return nil, fmt.Errorf("download OBS message data: %w", err)
	}

	fileName := "line-media"
	metadataURL := c.host + "/r/talk/m/" + url.PathEscape(messageID) + "/object_info.obs"
	metadataBody, _, metadataErr := c.transport.GetURL(ctx, metadataURL, accessToken, headers)
	if metadataErr == nil {
		var info struct {
			Name string `json:"name"`
		}
		if json.Unmarshal(metadataBody, &info) == nil && strings.TrimSpace(info.Name) != "" {
			fileName = strings.TrimSpace(info.Name)
		}
	}

	if fileName == "line-media" && responseHeaders != nil {
		if disposition := responseHeaders.Get("Content-Disposition"); disposition != "" {
			if _, params, parseErr := mime.ParseMediaType(disposition); parseErr == nil {
				if name := strings.TrimSpace(params["filename"]); name != "" {
					fileName = name
				}
			}
		}
	}

	return &Media{
		FileName:    fileName,
		ContentType: resolveMediaContentType(nil, responseHeaders),
		Data:        data,
	}, nil
}
