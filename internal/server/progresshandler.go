package server

import (
	"log"
	"math"
	"net/http"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/ad2ien/md-tasks-progress-badge/internal/badge-builder"
)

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

	// Read and validate badge customization parameters.
	bq, err := parseBadgeQuery(r.URL.Query())
	if err != nil {
		statusCode = http.StatusBadRequest
		http.Error(w, err.Error(), statusCode)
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
		Label:        bq.Label,
		SuccessColor: bq.SuccessColor,
		WarningColor: bq.WarningColor,
		DangerColor:  bq.DangerColor,
		BarColor:     bq.BarColor,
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


