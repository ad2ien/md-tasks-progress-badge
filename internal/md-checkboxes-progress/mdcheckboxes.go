package mdprogress

import (
	"fmt"
	"io"
	"net/http"
	"strings"
)

const maxMdSize = 1024 * 1024 * 1 // 1MB

// MarkdownToPercentage fetches a markdown file from the given URL, counts
// checkbox lines ("- [ ]" unchecked and "- [x]" checked), and returns the
// completion percentage as an integer (e.g. 42 for 42%) or an error
func MarkdownToPercentage(url string) (int, error) {
	size, err := ResponseSize(url)
	if err != nil {
		return 0, fmt.Errorf("failed to get response size: %w", err)
	}
	if size > maxMdSize {
		return 0, fmt.Errorf("file size exceeds limit: %d bytes", size)
	}
	fmt.Println("file size:", size, "bytes")

	resp, err := http.Get(url)
	if err != nil {
		return 0, fmt.Errorf("failed to fetch URL: %w", err)
	}
	//nolint:errcheck
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, fmt.Errorf("failed to read response body: %w", err)
	}

	return processBuffer(body)
}

func processBuffer(body []byte) (int, error) {

	lines := strings.Split(string(body), "\n")

	var checked, unchecked int
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(trimmed, "- [x]"):
			checked++
		case strings.HasPrefix(trimmed, "- [ ]"):
			unchecked++
		}
	}

	total := checked + unchecked
	if total == 0 {
		return 0, nil
	}

	percentage := int(float64(checked) / float64(total) * 100)
	return percentage, nil
}

// ResponseSize sends a HEAD request and returns the Content-Length header value.
// Returns -1 if the header is missing.
func ResponseSize(url string) (int64, error) {
	resp, err := http.Head(url)
	if err != nil {
		return 0, fmt.Errorf("failed to HEAD URL: %w", err)
	}
	//nolint:errcheck
	resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("unexpected status code from HEAD: %d", resp.StatusCode)
	}

	return resp.ContentLength, nil
}
