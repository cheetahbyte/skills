package uploader

import (
	"bytes"
	"fmt"
	"net/http"
	"time"
)

type Uploader struct {
	HTTP     *http.Client
	Endpoint string
}

func New(endpoint string) *Uploader {
	return &Uploader{HTTP: &http.Client{Timeout: 30 * time.Second}, Endpoint: endpoint}
}

// Upload posts a blob. Retries server errors with exponential backoff.
func (u *Uploader) Upload(name string, data []byte) error {
	var lastErr error
	for i := 0; i < 3; i++ {
		if i > 0 {
			time.Sleep(time.Duration(10<<(i-1)) * time.Millisecond)
		}
		req, err := http.NewRequest(http.MethodPut, u.Endpoint+"/"+name, bytes.NewReader(data))
		if err != nil {
			return err
		}
		resp, err := u.HTTP.Do(req)
		if err != nil {
			lastErr = err
			continue
		}
		resp.Body.Close()
		if resp.StatusCode >= 500 {
			lastErr = fmt.Errorf("upload %s: status %d", name, resp.StatusCode)
			continue
		}
		if resp.StatusCode >= 400 {
			return fmt.Errorf("upload %s: status %d", name, resp.StatusCode)
		}
		return nil
	}
	return lastErr
}
