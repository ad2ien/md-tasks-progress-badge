package mdprogress

import (
	"testing"
)

func TestMarkdownToPercentage(t *testing.T) {
	url := "https://gitlab.com/meteo-fraise/infra/-/raw/main/todo.md?ref_type=heads"

	expected := 45

	got, err := MarkdownToPercentage(url)
	if err != nil {
		t.Fatalf("MarkdownToPerccentage(%q) returned error: %v", url, err)
	}

	if got != expected {
		t.Errorf("MarkdownToPerccentage(%q) = %d, want %d", url, got, expected)
	}
}
