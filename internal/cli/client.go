package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const requestTimeout = 10 * time.Second

type Client struct {
	baseURL    string
	httpClient *http.Client
}

func NewClient(baseURL string) *Client {
	return &Client{
		baseURL:    strings.TrimRight(baseURL, "/"),
		httpClient: &http.Client{Timeout: requestTimeout},
	}
}

func (c *Client) List(ctx context.Context) ([]string, error) {
	respBody, statusCode, err := c.doRequest(ctx, http.MethodGet, c.buildURL("/dns"), nil)
	if err != nil {
		return nil, err
	}

	if statusCode != http.StatusOK {
		return nil, parseAPIError(statusCode, respBody)
	}

	var resp dnsResponse
	if err := json.Unmarshal(respBody, &resp); err != nil {
		return nil, fmt.Errorf("decode list response: %w", err)
	}

	return resp.Servers, nil
}

func (c *Client) Add(ctx context.Context, ip string) error {
	reqBody, err := json.Marshal(dnsRequest{IP: ip})
	if err != nil {
		return fmt.Errorf("encode add request: %w", err)
	}

	respBody, statusCode, err := c.doRequest(ctx, http.MethodPost, c.buildURL("/dns"), reqBody)
	if err != nil {
		return err
	}

	if statusCode != http.StatusOK {
		return parseAPIError(statusCode, respBody)
	}

	return nil
}

func (c *Client) Remove(ctx context.Context, ip string) error {
	escapedIP := url.PathEscape(ip)
	respBody, statusCode, err := c.doRequest(ctx, http.MethodDelete, c.buildURL("/dns/"+escapedIP), nil)
	if err != nil {
		return err
	}

	if statusCode != http.StatusOK {
		return parseAPIError(statusCode, respBody)
	}

	return nil
}

func (c *Client) doRequest(ctx context.Context, method, requestURL string, payload []byte) ([]byte, int, error) {
	var body io.Reader
	if payload != nil {
		body = bytes.NewReader(payload)
	}

	req, err := http.NewRequestWithContext(ctx, method, requestURL, body)
	if err != nil {
		return nil, 0, fmt.Errorf("build request: %w", err)
	}

	req.Header.Set("Accept", "application/json")
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf("request failed: %w", err)
	}

	defer func() {
		_ = resp.Body.Close()
	}()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, 0, fmt.Errorf("read response body: %w", err)
	}

	return respBody, resp.StatusCode, nil
}

func parseAPIError(statusCode int, respBody []byte) error {
	var resp dnsResponse
	if err := json.Unmarshal(respBody, &resp); err == nil && resp.Error != "" {
		return fmt.Errorf("api status %d: %s", statusCode, resp.Error)
	}

	if len(respBody) == 0 {
		return fmt.Errorf("api status %d", statusCode)
	}

	return fmt.Errorf("api status %d: %s", statusCode, string(respBody))
}

func (c *Client) buildURL(path string) string {
	return c.baseURL + path
}
