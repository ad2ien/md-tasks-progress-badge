package server

import (
	"log"
	"math"
	"net/http"
	"path"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/ad2ien/md-tasks-progress-badge/internal/badge-builder"
)

const (
	cacheControlValue = "public, max-age=300"
	maxLabelRunes     = 64
)

var hexColorPattern = regexp.MustCompile(`^[0-9a-fA-F]{6}$`)

// ProgressHandler handles HTTP requests for progress badges.
// GET and HEAD methods are supported. The percentage or raw value is taken from the URL path.
func ProgressHandler(w http.ResponseWriter, r *http.Request) {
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

	// Parse value from URL path
	id := path.Base(strings.TrimSuffix(r.URL.Path, "/"))
	value, err := strconv.ParseFloat(id, 64)
	if err != nil || math.IsNaN(value) || math.IsInf(value, 0) {
		statusCode = http.StatusBadRequest
		http.Error(w, "percentage must be a number", statusCode)
		return
	}

	// Read and validate colors if provided.
	successColor, ok := parseOptionalColor(r.URL.Query().Get("successColor"))
	if !ok {
		statusCode = http.StatusBadRequest
		http.Error(w, "successColor must be a 6-character hex value", statusCode)
		return
	}

	warningColor, ok := parseOptionalColor(r.URL.Query().Get("warningColor"))
	if !ok {
		statusCode = http.StatusBadRequest
		http.Error(w, "warningColor must be a 6-character hex value", statusCode)
		return
	}

	dangerColor, ok := parseOptionalColor(r.URL.Query().Get("dangerColor"))
	if !ok {
		statusCode = http.StatusBadRequest
		http.Error(w, "dangerColor must be a 6-character hex value", statusCode)
		return
	}

	barColor, ok := parseOptionalColor(r.URL.Query().Get("barColor"))
	if !ok {
		statusCode = http.StatusBadRequest
		http.Error(w, "barColor must be a 6-character hex value", statusCode)
		return
	}

	customLabel := r.URL.Query().Get("label")
	if utf8.RuneCountInString(customLabel) > maxLabelRunes {
		statusCode = http.StatusBadRequest
		http.Error(w, "label is too long (max 64 characters)", statusCode)
		return
	}

	// Parse optional min/max range
	minRaw := r.URL.Query().Get("min")
	maxRaw := r.URL.Query().Get("max")
	hasMin := minRaw != ""
	hasMax := maxRaw != ""

	if hasMin != hasMax {
		statusCode = http.StatusBadRequest
		http.Error(w, "min and max must be provided together", statusCode)
		return
	}

	var minPtr, maxPtr *float64
	if hasMin {
		minValue, minErr := strconv.ParseFloat(minRaw, 64)
		maxValue, maxErr := strconv.ParseFloat(maxRaw, 64)
		if minErr != nil || maxErr != nil || math.IsNaN(minValue) || math.IsNaN(maxValue) || math.IsInf(minValue, 0) || math.IsInf(maxValue, 0) {
			statusCode = http.StatusBadRequest
			http.Error(w, "min and max must be numeric values", statusCode)
			return
		}

		if maxValue <= minValue {
			statusCode = http.StatusBadRequest
			http.Error(w, "max must be greater than min", statusCode)
			return
		}

		minPtr = &minValue
		maxPtr = &maxValue
	}

	params := progressbadge.ProgressParams{
		Value:        value,
		Label:        customLabel,
		SuccessColor: successColor,
		WarningColor: warningColor,
		DangerColor:  dangerColor,
		BarColor:     barColor,
		Min:          minPtr,
		Max:          maxPtr,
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

// parseOptionalColor validates an optional hex color string.
// If raw is empty, it returns ("", true).
// If raw is a valid 6-character hex code, it returns the "#"-prefixed lowercase version.
// Otherwise, it returns ("", false).
func parseOptionalColor(raw string) (string, bool) {
	if raw == "" {
		return "", true
	}

	if !hexColorPattern.MatchString(raw) {
		return "", false
	}

	return "#" + strings.ToLower(raw), true
}
