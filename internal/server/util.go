package server

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"unicode/utf8"
)

const (
	cacheControlValue = "public, max-age=300"
	maxLabelRunes     = 64
)

var hexColorPattern = regexp.MustCompile(`^[0-9a-fA-F]{6}$`)

// badgeQuery holds the parsed badge customization parameters from the query string.
type badgeQuery struct {
	SuccessColor string
	WarningColor string
	DangerColor  string
	BarColor     string
	Label        string
}

// parseBadgeQuery reads and validates the shared badge customization query parameters
// (colors and label). It returns an error with a user-facing message on the first
// invalid parameter found.
func parseBadgeQuery(q url.Values) (badgeQuery, error) {
	var bq badgeQuery

	successColor, ok := parseOptionalColor(q.Get("successColor"))
	if !ok {
		return bq, fmt.Errorf("successColor must be a 6-character hex value")
	}
	bq.SuccessColor = successColor

	warningColor, ok := parseOptionalColor(q.Get("warningColor"))
	if !ok {
		return bq, fmt.Errorf("warningColor must be a 6-character hex value")
	}
	bq.WarningColor = warningColor

	dangerColor, ok := parseOptionalColor(q.Get("dangerColor"))
	if !ok {
		return bq, fmt.Errorf("dangerColor must be a 6-character hex value")
	}
	bq.DangerColor = dangerColor

	barColor, ok := parseOptionalColor(q.Get("barColor"))
	if !ok {
		return bq, fmt.Errorf("barColor must be a 6-character hex value")
	}
	bq.BarColor = barColor

	label := q.Get("label")
	if utf8.RuneCountInString(label) > maxLabelRunes {
		return bq, fmt.Errorf("label is too long (max %d characters)", maxLabelRunes)
	}
	bq.Label = label

	return bq, nil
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
