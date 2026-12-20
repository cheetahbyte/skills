package webhook

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

const maxTries = 3

type Notifier struct {
	HTTP *http.Client
	URL  string
}

func (n *Notifier) Notify(event string, payload any) error {
	body, err := json.Marshal(map[string]any{"event": event, "payload": payload})
	if err != nil {
		return err
	}
	wait := 10 * time.Millisecond
	var lastErr error
	for try := 1; try <= maxTries; try++ {
		resp, err := n.HTTP.Post(n.URL, "application/json", bytes.NewReader(body))
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode < 300 {
				return nil
			}
			lastErr = fmt.Errorf("notify %s: status %d", event, resp.StatusCode)
			if resp.StatusCode < 500 && resp.StatusCode != http.StatusTooManyRequests {
				return lastErr
			}
		} else {
			lastErr = err
		}
		if try < maxTries {
			time.Sleep(wait)
			wait *= 2
		}
	}
	return lastErr
}
