package progressbadge

import (
	"strings"
	"testing"
)

func TestBuildSVG_RendersPercentage(t *testing.T) {
	svg, err := BuildSVG(ProgressParams{Value: 76})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	body := string(svg)
	if !strings.Contains(body, "76%") {
		t.Fatalf("expected percentage text in SVG body, got %q", body)
	}
	if strings.Contains(body, "%%") {
		t.Fatalf("expected single percent symbol in SVG body, got %q", body)
	}

	if !strings.Contains(body, `width="68" height="20" fill="#5cb85c"`) {
		t.Fatalf("expected progress width/color in SVG body, got %q", body)
	}
}

func TestBuildSVG_SupportsFloatPercentages(t *testing.T) {
	svg, err := BuildSVG(ProgressParams{Value: 76.5})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	body := string(svg)
	if !strings.Contains(body, "76.5%") {
		t.Fatalf("expected decimal percentage in body, got %q", body)
	}
	if !strings.Contains(body, `width="68" height="20" fill="#5cb85c"`) {
		t.Fatalf("expected decimal percentage width/color in SVG body, got %q", body)
	}
}

func TestBuildSVG_DataBarMode(t *testing.T) {
	min := 0.0
	max := 241.0
	svg, err := BuildSVG(ProgressParams{
		Value:    186,
		Label:    "186",
		Min:      &min,
		Max:      &max,
		BarColor: "#4472c4",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	body := string(svg)
	if !strings.Contains(body, "186") {
		t.Fatalf("expected custom label in body, got %q", body)
	}
	if !strings.Contains(body, `width="69" height="20" fill="#4472c4"`) {
		t.Fatalf("expected scaled width/custom color in body, got %q", body)
	}
}

func TestBuildSVG_DataBarDefaultsLabelToRawValue(t *testing.T) {
	min := 0.0
	max := 200.0
	svg, err := BuildSVG(ProgressParams{
		Value: 50,
		Min:   &min,
		Max:   &max,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	body := string(svg)
	if !strings.Contains(body, "50\n") || strings.Contains(body, "50%") {
		t.Fatalf("expected raw value label in body, got %q", body)
	}
	if !strings.Contains(body, `width="22" height="20" fill="#d9534f"`) {
		t.Fatalf("expected scaled width and threshold color in body, got %q", body)
	}
}

func TestBuildSVG_ClampsPercentageToRange(t *testing.T) {
	high, err := BuildSVG(ProgressParams{Value: 150})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	highBody := string(high)
	if !strings.Contains(highBody, "100%") {
		t.Fatalf("expected clamped high percentage in body, got %q", highBody)
	}
	if !strings.Contains(highBody, `width="90" height="20" fill="#5cb85c"`) {
		t.Fatalf("expected full width for clamped high percentage, got %q", highBody)
	}

	low, err := BuildSVG(ProgressParams{Value: -10})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	lowBody := string(low)
	if !strings.Contains(lowBody, "0%") {
		t.Fatalf("expected clamped low percentage in body, got %q", lowBody)
	}
	if !strings.Contains(lowBody, `width="0" height="20" fill="#d9534f"`) {
		t.Fatalf("expected empty width for clamped low percentage, got %q", lowBody)
	}
}

func TestPickColorThresholds(t *testing.T) {
	if got := pickColor(10, "", "", ""); got != red {
		t.Fatalf("expected red for low percentage, got %q", got)
	}

	if got := pickColor(50, "", "", ""); got != yellow {
		t.Fatalf("expected yellow for medium percentage, got %q", got)
	}

	if got := pickColor(80, "", "", ""); got != green {
		t.Fatalf("expected green for high percentage, got %q", got)
	}
}

func TestPickColorWithCustomColors(t *testing.T) {
	if got := pickColor(10, "#00aa00", "#ffcc00", "#aa0000"); got != "#aa0000" {
		t.Fatalf("expected custom danger color, got %q", got)
	}

	if got := pickColor(50, "#00aa00", "#ffcc00", "#aa0000"); got != "#ffcc00" {
		t.Fatalf("expected custom warning color, got %q", got)
	}

	if got := pickColor(80, "#00aa00", "#ffcc00", "#aa0000"); got != "#00aa00" {
		t.Fatalf("expected custom success color, got %q", got)
	}
}

func TestFormatNumber(t *testing.T) {
	tests := []struct {
		input float64
		want  string
	}{
		{0, "0"},
		{1, "1"},
		{1.5, "1.5"},
		{1.50, "1.5"},
		{100, "100"},
		{100.0, "100"},
		{-0, "0"},
		{0.123, "0.12"},
		{0.001, "0"},
	}

	for _, tt := range tests {
		if got := formatNumber(tt.input); got != tt.want {
			t.Errorf("formatNumber(%v) = %q, want %q", tt.input, got, tt.want)
		}
	}
}
