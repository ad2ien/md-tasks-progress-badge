package mdprogress

import (
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"syscall"
	"time"
)

const maxMdSize = 1024 * 1024 * 1 // 1MB
const timeoutS = 5

var httpClient = &http.Client{
	Timeout: 10 * time.Second,
	Transport: &http.Transport{
		DialContext: (&net.Dialer{
			Timeout: 5 * time.Second,
			Control: blockPrivateIPs, // omit if using Option A
		}).DialContext,
		TLSHandshakeTimeout:   timeoutS * time.Second,
		ResponseHeaderTimeout: timeoutS * time.Second,
	},
	CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) >= 3 {
			return errors.New("too many redirects")
		}
		if req.URL.Scheme != "http" && req.URL.Scheme != "https" {
			return errors.New("forbidden redirect scheme")
		}
		return nil
	},
}

// MarkdownToPercentage fetches a markdown file from the given URL, counts
// checkbox lines ("- [ ]" unchecked and "- [x]" checked), and returns the
// completion percentage as an integer (e.g. 42 for 42%) or an error
func MarkdownToPercentage(url string) (int, error) {
	resp, err := httpClient.Get(url)
	if err != nil {
		return 0, fmt.Errorf("failed to fetch URL: %w", err)
	}
	//nolint:errcheck
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	limited := io.LimitReader(resp.Body, maxMdSize+1)
	body, err := io.ReadAll(limited)
	if err != nil {
		return 0, fmt.Errorf("failed to read response body: %w", err)
	}
	if len(body) > maxMdSize {
		return 0, fmt.Errorf("file size exceeds limit: %d bytes", maxMdSize)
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

func blockPrivateIPs(_ string, address string, _ syscall.RawConn) error {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return err
	}
	ip, err := netip.ParseAddr(host)
	if err != nil {
		return err
	}
	ip = ip.Unmap() // `::ffff:127.0.0.1` → `127.0.0.1`
	if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() ||
		ip.IsLinkLocalMulticast() || ip.IsMulticast() || ip.IsUnspecified() {
		return fmt.Errorf("blocked address: %s", ip)
	}
	return nil
}
