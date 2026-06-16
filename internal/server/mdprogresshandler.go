package server

import (
	"log"
	"net/http"
	"net/url"
	"time"

	"github.com/ad2ien/md-tasks-progress-badge/internal/badge-builder"
	"github.com/ad2ien/md-tasks-progress-badge/internal/md-checkboxes-progress"
)

// MdProgressHandler handles HTTP requests for markdown checkbox progress badges.
// It accepts a "url" query parameter pointing to a markdown file, fetches it,
// counts checked/unchecked checkboxes, and renders a progress badge SVG.
// GET and HEAD methods are supported.
func MdProgressHandler(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	statusCode := http.StatusOK
	defer func() {
		log.Printf(
			"method=%s path=%s status=%d duration_ms=%d",
			r.Method,
			r.URL.Path,
			statusCode,
			time.Since(start).Milliseconds(),
		)
	}()

	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		statusCode = http.StatusMethodNotAllowed
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "method not allowed", statusCode)
		return
	}

	// Require and validate the url query parameter
	markdownURL := r.URL.Query().Get("url")
	if markdownURL == "" {
		statusCode = http.StatusBadRequest
		http.Error(w, "missing required query parameter: url", statusCode)
		return
	}

	parsedURL, err := url.Parse(markdownURL)
	if err != nil || (parsedURL.Scheme != "http" && parsedURL.Scheme != "https") {
		statusCode = http.StatusBadRequest
		http.Error(w, "url must be a valid http or https URL", statusCode)
		return
	}

	// Read and validate badge customization parameters.
	bq, err := parseBadgeQuery(r.URL.Query())
	if err != nil {
		statusCode = http.StatusBadRequest
		http.Error(w, err.Error(), statusCode)
		return
	}

	// Fetch the markdown file and compute the checkbox progress percentage
	percentage, err := mdprogress.MarkdownToPercentage(markdownURL)
	if err != nil {
		statusCode = http.StatusInternalServerError
		log.Printf("failed to fetch or parse markdown from %q: %v", markdownURL, err)
		http.Error(w, "failed to process markdown file", statusCode)
		return
	}

	params := progressbadge.ProgressParams{
		Value:        float64(percentage),
		Label:        bq.Label,
		SuccessColor: bq.SuccessColor,
		WarningColor: bq.WarningColor,
		DangerColor:  bq.DangerColor,
		BarColor:     bq.BarColor,
	}

	svgBytes, err := progressbadge.BuildSVG(params)
	if err != nil {
		statusCode = http.StatusInternalServerError
		log.Printf("failed to build badge: %v", err)
		http.Error(w, "failed to render SVG", statusCode)
		return
	}

	w.Header().Set("Content-Type", "image/svg+xml")
	w.Header().Set("Cache-Control", cacheControlValue)

	if r.Method == http.MethodHead {
		return
	}

	_, _ = w.Write(svgBytes)
}
