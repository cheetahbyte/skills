package client

import (
	"fmt"
	"io"
	"net/http"
	"time"
)

type Client struct {
	HTTP    *http.Client
	BaseURL string
}

func New(baseURL string) *Client {
	return &Client{HTTP: &http.Client{Timeout: 5 * time.Second}, BaseURL: baseURL}
}

// Get fetches a path, retrying transient failures.
func (c *Client) Get(path string) ([]byte, error) {
	var lastErr error
	delay := 10 * time.Millisecond
	for attempt := 0; attempt < 3; attempt++ {
		if attempt > 0 {
			time.Sleep(delay)
			delay *= 2
		}
		resp, err := c.HTTP.Get(c.BaseURL + path)
		if err != nil {
			lastErr = err
			continue
		}
		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode >= 500 || resp.StatusCode == http.StatusTooManyRequests {
			lastErr = fmt.Errorf("get %s: status %d", path, resp.StatusCode)
			continue
		}
		if resp.StatusCode >= 400 {
			return nil, fmt.Errorf("get %s: status %d", path, resp.StatusCode)
		}
		return body, err
	}
	return nil, lastErr
}
