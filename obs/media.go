package obs

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/bheghenkz/smilego-line/e2ee"
	"github.com/bheghenkz/smilego-line/protocol"
	"github.com/bheghenkz/smilego-line/transport"
)

const defaultHost = "https://obs.line-apps.com"

type Message struct {
	ID          string
	To          string
	From        string
	ToType      int32
	ContentType int32
	Metadata    map[any]any
	Chunks      []any
}

type Media struct {
	FileName    string
	ContentType string
	Data        []byte
}

type Client struct {
	transport         *transport.Client
	e2ee              *e2ee.Manager
	host              string
	coverUploadURL    string
	coverReadURLs     []string
	coverApplyURL     string
	profileUploadURLs []string
}

func New(httpClient *transport.Client, manager *e2ee.Manager) *Client {
	return &Client{
		transport: httpClient,
		e2ee:      manager,
		host:      defaultHost,
	}
}

func (c *Client) DownloadMediaByE2EE(
	ctx context.Context,
	message Message,
	accessToken string,
) (*Media, error) {
	if c == nil || c.transport == nil || c.e2ee == nil {
		return nil, fmt.Errorf("OBS client is not initialized")
	}
	if message.ID == "" {
		return nil, fmt.Errorf("message ID is missing")
	}
	if len(message.To) == 0 || (message.To[0] != 'u' && message.To[0] != 'c') {
		return nil, fmt.Errorf("invalid E2EE media destination MID")
	}
	if len(message.Chunks) == 0 {
		return nil, fmt.Errorf("E2EE media message has no encrypted chunks")
	}

	sid := metadataString(message.Metadata, "SID")
	oid := metadataString(message.Metadata, "OID")
	if sid == "" || oid == "" {
		return nil, fmt.Errorf("E2EE media metadata SID or OID is missing")
	}

	payload, err := c.e2ee.DecryptDataMessage(ctx, e2ee.Message{
		To:          message.To,
		From:        message.From,
		ToType:      message.ToType,
		ContentType: message.ContentType,
		Metadata:    message.Metadata,
		Chunks:      message.Chunks,
	})
	if err != nil {
		return nil, fmt.Errorf("decrypt E2EE media message: %w", err)
	}

	keyMaterial, _ := payload["keyMaterial"].(string)
	fileName, _ := payload["fileName"].(string)
	if keyMaterial == "" {
		return nil, fmt.Errorf("E2EE media keyMaterial is missing")
	}
	if fileName == "" {
		fileName = "line-media"
	}

	talkMeta, err := buildTalkMeta(message.ID)
	if err != nil {
		return nil, fmt.Errorf("encode OBS talk metadata: %w", err)
	}

	endpoint := c.host + "/r/talk/" +
		url.PathEscape(sid) + "/" + url.PathEscape(oid)

	headers := make(http.Header)
	headers.Set("X-Talk-Meta", talkMeta)

	var encryptedData []byte
	var responseHeaders http.Header
	encryptedData, responseHeaders, err = c.transport.GetURLWithHost(ctx, endpoint, accessToken, headers, "obs.line-apps.com")
	if err != nil {
		return nil, fmt.Errorf("download OBS media object: %w", err)
	}

	plainData, err := c.e2ee.DecryptByKeyMaterial(encryptedData, keyMaterial)
	if err != nil {
		return nil, fmt.Errorf("decrypt OBS media object: %w", err)
	}

	contentType := resolveMediaContentType(message.Metadata, responseHeaders)

	return &Media{
		FileName:    fileName,
		ContentType: contentType,
		Data:        plainData,
	}, nil
}

func resolveMediaContentType(metadata map[any]any, responseHeaders http.Header) string {
	contentType := metadataString(metadata, "CONTENTTYPE")
	if contentType == "" {
		contentType = metadataString(metadata, "contentType")
	}
	if contentType == "" {
		contentType = metadataString(metadata, "CONTENT_TYPE")
	}
	if contentType == "" && responseHeaders != nil {
		contentType = strings.TrimSpace(responseHeaders.Get("Content-Type"))
	}
	return contentType
}

func metadataString(metadata map[any]any, key string) string {
	if metadata == nil {
		return ""
	}
	value, _ := metadata[key].(string)
	return strings.TrimSpace(value)
}

// buildTalkMeta encodes Base64(JSON({message: Base64(TBinaryStruct)})).
func buildTalkMeta(messageID string) (string, error) {
	if messageID == "" {
		return "", fmt.Errorf("message ID is empty")
	}

	talkStruct, err := protocol.EncodeBinaryStruct([]protocol.Field{
		protocol.F(4, protocol.String, messageID),
		protocol.ListField(27, protocol.Struct, []any{}),
	})
	if err != nil {
		return "", err
	}

	talkJSON, err := json.Marshal(map[string]string{
		"message": base64.StdEncoding.EncodeToString(talkStruct),
	})
	if err != nil {
		return "", err
	}

	return base64.StdEncoding.EncodeToString(talkJSON), nil
}
