package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"green-api-test/internal/models"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/pkg/errors"
)

var bufferPool = sync.Pool{
	New: func() interface{} {
		return new(bytes.Buffer)
	},
}

type Client struct {
	client  *http.Client
	baseURL string
}

func NewClient(timeout time.Duration, baseURL string) *Client {
	return &Client{
		client: &http.Client{
			Timeout: timeout,
			Transport: &http.Transport{
				MaxIdleConns:        100,
				MaxIdleConnsPerHost: 100,
				IdleConnTimeout:     90 * time.Second,
				DisableKeepAlives:   false,
				DisableCompression:  false,
			},
		},
		baseURL: baseURL,
	}
}

// doRequest is a helper to create requests
func (c *Client) doRequest(ctx context.Context, method, endpoint string, body interface{}) ([]byte, error) {
	url := fmt.Sprintf("%s/%s", c.baseURL, endpoint)

	var reqBody io.Reader
	if body != nil {
		jsonBody, err := json.Marshal(body)
		if err != nil {
			return nil, errors.Wrap(err, "failed to marshal request body")
		}

		// Get buffer from pool
		buf := bufferPool.Get().(*bytes.Buffer)
		buf.Reset()
		buf.Write(jsonBody)
		reqBody = buf

		// Return buffer to pool after request is done
		defer func() {
			buf.Reset()
			bufferPool.Put(buf)
		}()
	}

	req, err := http.NewRequestWithContext(ctx, method, url, reqBody)
	if err != nil {
		return nil, errors.Wrapf(err, "failed to create %s request to %s", method, sanitizeURL(url))
	}

	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.client.Do(req)
	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			return nil, errors.Wrap(ctx.Err(), "request timeout exceeded")
		}
		return nil, errors.Wrapf(err, "failed to execute %s request to %s", method, sanitizeURL(url))
	}
	defer func() {
		_ = resp.Body.Close() // Best effort close, error not actionable
	}()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, errors.Wrap(err, "failed to read response body")
	}

	if resp.StatusCode != http.StatusOK {
		return nil, errors.Errorf("API error: status %d, body: %s", resp.StatusCode, string(respBody))
	}

	return respBody, nil
}

// sanitizeURL removes API token from URL for safe logging
func sanitizeURL(url string) string {
	parts := strings.Split(url, "/")
	if len(parts) > 0 {
		parts[len(parts)-1] = "***"
	}
	return strings.Join(parts, "/")
}

// buildEndpoint creates a GREEN-API endpoint with instance and token
func (c *Client) buildEndpoint(idInstance, method, apiToken string) string {
	return fmt.Sprintf("waInstance%s/%s/%s", idInstance, method, apiToken)
}

// doRequestAndUnmarshal executes request and unmarshals response into result
func (c *Client) doRequestAndUnmarshal(ctx context.Context, method, endpoint string, body, result interface{}) error {
	respBody, err := c.doRequest(ctx, method, endpoint, body)
	if err != nil {
		return err
	}

	if err := json.Unmarshal(respBody, result); err != nil {
		return errors.Wrap(err, "failed to unmarshal response")
	}

	return nil
}

func (c *Client) GetSettings(ctx context.Context, idInstance, apiToken string) (*models.SettingsResponse, error) {
	endpoint := c.buildEndpoint(idInstance, "getSettings", apiToken)

	var result models.SettingsResponse
	if err := c.doRequestAndUnmarshal(ctx, "GET", endpoint, nil, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

func (c *Client) GetStateInstance(ctx context.Context, idInstance, apiToken string) (*models.StateInstanceResponse, error) {
	endpoint := c.buildEndpoint(idInstance, "getStateInstance", apiToken)

	var result models.StateInstanceResponse
	if err := c.doRequestAndUnmarshal(ctx, "GET", endpoint, nil, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

func (c *Client) SendMessage(ctx context.Context, idInstance, apiToken, chatId, message string) (*models.SendMessageResponse, error) {
	endpoint := c.buildEndpoint(idInstance, "sendMessage", apiToken)

	payload := map[string]string{
		"chatId":  chatId,
		"message": message,
	}

	var result models.SendMessageResponse
	if err := c.doRequestAndUnmarshal(ctx, "POST", endpoint, payload, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

func (c *Client) SendFileByUrl(ctx context.Context, idInstance, apiToken, chatId, urlFile, fileName string) (*models.SendFileResponse, error) {
	endpoint := c.buildEndpoint(idInstance, "sendFileByUrl", apiToken)

	payload := map[string]string{
		"chatId":   chatId,
		"urlFile":  urlFile,
		"fileName": fileName,
	}

	var result models.SendFileResponse
	if err := c.doRequestAndUnmarshal(ctx, "POST", endpoint, payload, &result); err != nil {
		return nil, err
	}

	return &result, nil
}
