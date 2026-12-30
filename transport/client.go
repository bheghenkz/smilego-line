package transport

import (
	"bytes"
	"compress/gzip"
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type HTTPError struct {
	Status int
	Body   []byte
}

func (e *HTTPError) Error() string {
	preview := e.Body
	if len(preview) > 300 {
		preview = preview[:300]
	}
	return fmt.Sprintf("LINE HTTP %d: %q", e.Status, preview)
}

type Client struct {
	host        *url.URL
	application string
	userAgent   string
	language    string
	timeout     time.Duration
	http        *http.Client
}

func New(host, application, userAgent, language string, timeout time.Duration) (*Client, error) {
	baseURL, err := url.Parse(strings.TrimRight(host, "/"))
	if err != nil {
		return nil, fmt.Errorf("LINE host adresi: %w", err)
	}
	if baseURL.Scheme != "https" && baseURL.Scheme != "http" {
		return nil, fmt.Errorf("LINE host scheme must be http or https")
	}
	dialer := &net.Dialer{Timeout: 10 * time.Second, KeepAlive: 30 * time.Second}
	httpTransport := &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		DialContext:           dialer.DialContext,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          128,
		MaxIdleConnsPerHost:   64,
		MaxConnsPerHost:       128,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: time.Second,
	}
	return &Client{
		host:        baseURL,
		application: application,
		userAgent:   userAgent,
		language:    language,
		timeout:     timeout,
		http:        &http.Client{Transport: httpTransport},
	}, nil
}

func (c *Client) Post(ctx context.Context, path string, payload []byte, accessToken string) ([]byte, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	isLongPoll := strings.Trim(strings.ToUpper(path), "/") == "SYNC4"
	if _, hasDeadline := ctx.Deadline(); !hasDeadline && c.timeout > 0 && !isLongPoll {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, c.timeout)
		defer cancel()
	}
	endpoint := *c.host
	endpoint.Path = strings.TrimRight(endpoint.Path, "/") + "/" + strings.TrimLeft(path, "/")
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint.String(), bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("LINE request: %w", err)
	}
	request.Header.Set("accept", "application/x-thrift")
	request.Header.Set("content-type", "application/x-thrift; protocol=TCOMPACT")
	request.Header.Set("user-agent", c.userAgent)
	request.Header.Set("x-line-application", c.application)
	request.Header.Set("x-lal", c.language)
	request.Header.Set("x-lpv", "1")
	request.Header.Set("x-lhm", http.MethodPost)
	if accessToken != "" {
		request.Header.Set("x-line-access", accessToken)
	}

	response, err := c.http.Do(request)
	if err != nil {
		return nil, fmt.Errorf("LINE connection error: %w", err)
	}
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, fmt.Errorf("LINE response could not be read: %w", err)
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return nil, &HTTPError{Status: response.StatusCode, Body: body}
	}
	return body, nil
}

// PostURL uploads a raw body to an absolute URL using the LINE HTTP client.
func (c *Client) PostURL(
	ctx context.Context,
	rawURL string,
	body []byte,
	accessToken string,
	headers http.Header,
) ([]byte, http.Header, error) {
	responseBody, responseHeaders, _, err := c.postURL(
		ctx, rawURL, body, accessToken, headers,
	)
	return responseBody, responseHeaders, err
}

// PostURLWithStatus performs an authenticated POST and returns the HTTP status.
func (c *Client) PostURLWithStatus(
	ctx context.Context,
	rawURL string,
	body []byte,
	accessToken string,
	headers http.Header,
) ([]byte, http.Header, int, error) {
	return c.postURL(ctx, rawURL, body, accessToken, headers)
}

func (c *Client) postURL(
	ctx context.Context,
	rawURL string,
	body []byte,
	accessToken string,
	headers http.Header,
) ([]byte, http.Header, int, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if _, hasDeadline := ctx.Deadline(); !hasDeadline && c.timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, c.timeout)
		defer cancel()
	}

	request, err := http.NewRequestWithContext(
		ctx, http.MethodPost, rawURL, bytes.NewReader(body),
	)
	if err != nil {
		return nil, nil, 0, fmt.Errorf("LINE POST request: %w", err)
	}

	request.Header.Set("accept", "*/*")
	request.Header.Set("content-type", "application/octet-stream")
	request.Header.Set("user-agent", c.userAgent)
	request.Header.Set("x-line-application", c.application)
	request.Header.Set("x-lal", c.language)
	request.Header.Set("x-lpv", "1")
	request.Header.Set("x-lhm", http.MethodPost)
	if accessToken != "" {
		request.Header.Set("x-line-access", accessToken)
	}
	for key, values := range headers {
		request.Header.Del(key)
		for _, value := range values {
			request.Header.Add(key, value)
		}
	}

	response, err := c.http.Do(request)
	if err != nil {
		return nil, nil, 0, fmt.Errorf("LINE POST connection error: %w", err)
	}
	defer response.Body.Close()

	responseBody, err := io.ReadAll(io.LimitReader(response.Body, maxURLResponseBytes+1))
	if err != nil {
		return nil, response.Header, 0, fmt.Errorf("LINE POST response read: %w", err)
	}
	if int64(len(responseBody)) > maxURLResponseBytes {
		return nil, response.Header, 0, fmt.Errorf(
			"LINE POST response exceeds maximum size of %d bytes",
			maxURLResponseBytes,
		)
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return nil, response.Header, response.StatusCode, &HTTPError{Status: response.StatusCode, Body: responseBody}
	}
	return responseBody, response.Header, response.StatusCode, nil
}

func (c *Client) CloseIdleConnections() { c.http.CloseIdleConnections() }

// GetURL performs an authenticated GET against an absolute URL using the
// existing LINE HTTP client and connection pool.
const maxURLResponseBytes int64 = 100 << 20

func (c *Client) GetURL(
	ctx context.Context,
	rawURL, accessToken string,
	headers http.Header,
) ([]byte, http.Header, error) {
	body, responseHeaders, _, err := c.GetURLWithStatus(
		ctx, rawURL, accessToken, headers,
	)
	return body, responseHeaders, err
}

// GetURLWithStatus performs an authenticated GET and also returns its HTTP status.
func (c *Client) GetURLWithStatus(
	ctx context.Context,
	rawURL, accessToken string,
	headers http.Header,
) ([]byte, http.Header, int, error) {
	return c.getURLWithStatus(ctx, rawURL, accessToken, headers, "")
}

// GetURLWithHost performs an authenticated GET with an explicit HTTP Host header.
func (c *Client) GetURLWithHost(
	ctx context.Context,
	rawURL, accessToken string,
	headers http.Header,
	host string,
) ([]byte, http.Header, error) {
	body, responseHeaders, _, err := c.getURLWithStatus(
		ctx, rawURL, accessToken, headers, host,
	)
	return body, responseHeaders, err
}

// GetURLWithHostAndStatus performs an authenticated GET with an explicit Host header.
func (c *Client) GetURLWithHostAndStatus(
	ctx context.Context,
	rawURL, accessToken string,
	headers http.Header,
	host string,
) ([]byte, http.Header, int, error) {
	return c.getURLWithStatus(ctx, rawURL, accessToken, headers, host)
}

func (c *Client) getURLWithStatus(
	ctx context.Context,
	rawURL, accessToken string,
	headers http.Header,
	host string,
) ([]byte, http.Header, int, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if _, hasDeadline := ctx.Deadline(); !hasDeadline && c.timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, c.timeout)
		defer cancel()
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, nil, 0, fmt.Errorf("LINE GET request: %w", err)
	}
	if host != "" {
		request.Host = host
	}
	request.Header.Set("accept", "application/x-thrift")
	request.Header.Set("content-type", "application/x-thrift")
	request.Header.Set("user-agent", c.userAgent)
	request.Header.Set("x-line-application", c.application)
	language := c.language
	if language == "" {
		language = "ja_JP"
	}
	request.Header.Set("x-lal", language)
	request.Header.Set("x-lpv", "1")
	request.Header.Set("x-lhm", http.MethodGet)
	request.Header.Set("accept-encoding", "gzip")
	if accessToken != "" {
		request.Header.Set("x-line-access", accessToken)
	}
	for key, values := range headers {
		request.Header.Del(key)
		for _, value := range values {
			request.Header.Add(key, value)
		}
	}
	response, err := c.http.Do(request)
	if err != nil {
		return nil, nil, 0, fmt.Errorf("LINE GET connection error: %w", err)
	}
	defer response.Body.Close()

	responseHeaders := response.Header.Clone()
	var bodyReader io.Reader = response.Body
	if strings.EqualFold(strings.TrimSpace(response.Header.Get("Content-Encoding")), "gzip") {
		gzipReader, gzipErr := gzip.NewReader(response.Body)
		if gzipErr != nil {
			return nil, responseHeaders, response.StatusCode,
				fmt.Errorf("LINE GET gzip response: %w", gzipErr)
		}
		defer gzipReader.Close()
		bodyReader = gzipReader
		responseHeaders.Del("Content-Encoding")
		responseHeaders.Del("Content-Length")
	}

	body, err := io.ReadAll(io.LimitReader(bodyReader, maxURLResponseBytes+1))
	if err != nil {
		return nil, responseHeaders, response.StatusCode,
			fmt.Errorf("LINE GET response read: %w", err)
	}

	if int64(len(body)) > maxURLResponseBytes {
		return nil, responseHeaders, response.StatusCode, fmt.Errorf(
			"LINE GET response exceeds maximum size of %d bytes",
			maxURLResponseBytes,
		)
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return body, responseHeaders, response.StatusCode,
			&HTTPError{Status: response.StatusCode, Body: body}
	}
	return body, responseHeaders, response.StatusCode, nil
}

// GetExternalURL downloads a public media URL without LINE-specific headers
// or authentication. It still uses the configured HTTP transport and limits.
func (c *Client) GetExternalURL(ctx context.Context, rawURL string) ([]byte, http.Header, error) {
	if c == nil || c.http == nil {
		return nil, nil, fmt.Errorf("HTTP client is not initialized")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if _, hasDeadline := ctx.Deadline(); !hasDeadline && c.timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, c.timeout)
		defer cancel()
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, nil, fmt.Errorf("external media GET request: %w", err)
	}
	request.Header.Set("Accept", "application/json, text/plain, */*")
	request.Header.Set("Accept-Encoding", "gzip")

	response, err := c.http.Do(request)
	if err != nil {
		return nil, nil, fmt.Errorf("external media GET connection error: %w", err)
	}
	defer response.Body.Close()

	responseHeaders := response.Header.Clone()
	var bodyReader io.Reader = response.Body
	if strings.EqualFold(strings.TrimSpace(response.Header.Get("Content-Encoding")), "gzip") {
		gzipReader, gzipErr := gzip.NewReader(response.Body)
		if gzipErr != nil {
			return nil, responseHeaders, fmt.Errorf("external media gzip response: %w", gzipErr)
		}
		defer gzipReader.Close()
		bodyReader = gzipReader
		responseHeaders.Del("Content-Encoding")
		responseHeaders.Del("Content-Length")
	}

	body, err := io.ReadAll(io.LimitReader(bodyReader, maxURLResponseBytes+1))
	if err != nil {
		return nil, responseHeaders, fmt.Errorf("external media response read: %w", err)
	}
	if int64(len(body)) > maxURLResponseBytes {
		return nil, responseHeaders, fmt.Errorf(
			"external media response exceeds maximum size of %d bytes",
			maxURLResponseBytes,
		)
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return body, responseHeaders, &HTTPError{Status: response.StatusCode, Body: body}
	}
	return body, responseHeaders, nil
}
