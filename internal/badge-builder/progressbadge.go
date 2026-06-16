package progressbadge

import (
	"bytes"
	"embed"
	"fmt"
	"strings"
	"text/template"
	"unicode/utf8"
)

//go:embed progress-badge.html
var progressTemplateFS embed.FS

// ProgressParams holds all parameters needed to build a progress badge.
type ProgressParams struct {
	Value        float64
	Label        string  // empty = auto-generate based on Value and Min/Max
	SuccessColor string  // "#rrggbb" or empty for default green
	WarningColor string  // "#rrggbb" or empty for default yellow
	DangerColor  string  // "#rrggbb" or empty for default red
	BarColor     string  // "#rrggbb" or empty to use threshold-based color
	Min          *float64 // nil = percentage mode; must be set together with Max
	Max          *float64 // nil = percentage mode; must be set together with Min
}

const (
	minPercentage     = 0.0
	maxPercentage     = 100.0
	totalBarWidth     = 90.0
	maxLabelRunes     = 64
)

var (
	grey   = "#555"
	red    = "#d9534f"
	yellow = "#f0ad4e"
	green  = "#5cb85c"

	progressTemplate    *template.Template
	progressTemplateErr error
)

// badgeTmplData ... is the collection of inputs we need to fill our template
type badgeTmplData struct {
	BackgroundColor string
	Label           string
	Progress        int
	PickedColor     string
}

func init() {
	progressTemplate, progressTemplateErr = template.ParseFS(progressTemplateFS, "progress-badge.html")
}

// BuildSVG computes badge parameters and renders the SVG template.
// It returns the rendered SVG bytes, or an error if the template is unavailable or rendering fails.
func BuildSVG(params ProgressParams) ([]byte, error) {
	if progressTemplateErr != nil {
		return nil, fmt.Errorf("progress template unavailable: %w", progressTemplateErr)
	}

	percentage := clampPercentage(params.Value)
	if params.Min != nil && params.Max != nil {
		normalized := ((params.Value - *params.Min) / (*params.Max - *params.Min)) * maxPercentage
		percentage = clampPercentage(normalized)
	}

	pickedColor := pickColor(percentage, params.SuccessColor, params.WarningColor, params.DangerColor)
	if params.BarColor != "" {
		pickedColor = params.BarColor
	}

	label := params.Label
	if label == "" {
		if params.Min != nil && params.Max != nil {
			label = formatNumber(params.Value)
		} else {
			label = formatPercentLabel(percentage)
		}
	}

	data := badgeTmplData{
		BackgroundColor: grey,
		Label:           label,
		Progress:        percentageToWidth(percentage),
		PickedColor:     pickedColor,
	}

	buf := new(bytes.Buffer)
	if err := progressTemplate.Execute(buf, data); err != nil {
		return nil, fmt.Errorf("failed to render progress template: %w", err)
	}

	return buf.Bytes(), nil
}

func clampPercentage(percentage float64) float64 {
	if percentage < minPercentage {
		return minPercentage
	}

	if percentage > maxPercentage {
		return maxPercentage
	}

	return percentage
}

func percentageToWidth(percentage float64) int {
	return int((totalBarWidth * percentage) / maxPercentage)
}

func pickColor(percentage float64, successColor string, warningColor string, dangerColor string) string {
	pickedColor := green
	if successColor != "" {
		pickedColor = successColor
	}

	if percentage >= 0 && percentage < 33 {
		if dangerColor != "" {
			pickedColor = dangerColor
		} else {
			pickedColor = red
		}
	} else if percentage >= 33 && percentage < 70 {
		if warningColor != "" {
			pickedColor = warningColor
		} else {
			pickedColor = yellow
		}
	}

	return pickedColor
}

func formatNumber(value float64) string {
	formatted := formatFloat(value)
	if formatted == "-0" || formatted == "" {
		return "0"
	}

	return formatted
}

func formatPercentLabel(value float64) string {
	return formatNumber(value) + "%"
}

func formatFloat(value float64) string {
	formatted := fmt.Sprintf("%.2f", value)
	formatted = strings.TrimRight(formatted, "0")
	formatted = strings.TrimRight(formatted, ".")
	return formatted
}

func ValidateLabel(label string) error {
	if utf8.RuneCountInString(label) > maxLabelRunes {
		return fmt.Errorf("label is too long (max %d characters)", maxLabelRunes)
	}
	return nil
}
