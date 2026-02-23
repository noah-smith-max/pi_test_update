package utils

import (
	"fmt"
	"io"
	"net/http"
	"time"
)

// HTTPGet sends HTTP GET request and returns response content
// url: Request URL
// timeout: Timeout duration (seconds)
// Returns: Response content and possible error
func HTTPGet(url string, timeout int) (string, error) {
	client := &http.Client{
		Timeout: time.Duration(timeout) * time.Second,
	}

	resp, err := client.Get(url)
	if err != nil {
		return "", fmt.Errorf("HTTP GET request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("HTTP GET request failed, status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response: %v", err)
	}

	return string(body), nil
}
