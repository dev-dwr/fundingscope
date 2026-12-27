package exchange

import (
	"context"
	"fmt"
	"io"
	"net/http"
)

// get sends a GET request and returns the response body.
func get(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	return send(req)
}

// send runs a request and returns the response body.
func send(req *http.Request) ([]byte, error) {
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: status %s", req.URL.Host, resp.Status)
	}
	return io.ReadAll(resp.Body)
}
