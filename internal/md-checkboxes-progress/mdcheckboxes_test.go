package mdprogress

import (
	"os"
	"testing"
)

func TestProcessBuffer(t *testing.T) {
	body, err := os.ReadFile("../../test-todo.md")
	if err != nil {
		t.Fatalf("failed to read test file: %v", err)
	}

	got, err := processBuffer(body)
	if err != nil {
		t.Fatalf("processBuffer() returned error: %v", err)
	}

	expected := 50
	if got != expected {
		t.Errorf("processBuffer() = %d, want %d", got, expected)
	}
}

func TestMarkdownToPercentage(t *testing.T) {
	// TODO change after release
	// url := "https://raw.githubusercontent.com/ad2ien/md-tasks-progress-badge/refs/heads/main/todo.md"
	url := "https://gitlab.com/meteo-fraise/infra/-/raw/main/todo.md?ref_type=heads"

	expected := 46

	got, err := MarkdownToPercentage(url)
	if err != nil {
		t.Fatalf("MarkdownToPerccentage(%q) returned error: %v", url, err)
	}

	if got != expected {
		t.Errorf("MarkdownToPerccentage(%q) = %d, want %d", url, got, expected)
	}
}

func TestProcessBufferMixed(t *testing.T) {
	content := `# Test

- [ ] unchecked task
- [x] checked task
- [ ] another unchecked
- [x] another checked
- [ ] yet another unchecked
`
	got, err := processBuffer([]byte(content))
	if err != nil {
		t.Fatalf("processBuffer() returned error: %v", err)
	}

	// 2 checked out of 5 total = 40%
	expected := 40
	if got != expected {
		t.Errorf("processBuffer() = %d, want %d", got, expected)
	}
}

func TestProcessBufferAllChecked(t *testing.T) {
	content := `# Done

- [x] task 1
- [x] task 2
- [x] task 3
`
	got, err := processBuffer([]byte(content))
	if err != nil {
		t.Fatalf("processBuffer() returned error: %v", err)
	}

	expected := 100
	if got != expected {
		t.Errorf("processBuffer() = %d, want %d", got, expected)
	}
}

func TestProcessBufferNoneChecked(t *testing.T) {
	content := `# Todo

- [ ] task 1
- [ ] task 2
- [ ] task 3
`
	got, err := processBuffer([]byte(content))
	if err != nil {
		t.Fatalf("processBuffer() returned error: %v", err)
	}

	expected := 0
	if got != expected {
		t.Errorf("processBuffer() = %d, want %d", got, expected)
	}
}

func TestProcessBufferNoCheckboxes(t *testing.T) {
	content := `# Just text

Just some regular markdown content with no checkboxes.

- a list item
- another item
`
	got, err := processBuffer([]byte(content))
	if err != nil {
		t.Fatalf("processBuffer() returned error: %v", err)
	}

	expected := 0
	if got != expected {
		t.Errorf("processBuffer() = %d, want %d", got, expected)
	}
}

func TestProcessBufferEmpty(t *testing.T) {
	got, err := processBuffer([]byte{})
	if err != nil {
		t.Fatalf("processBuffer() returned error: %v", err)
	}

	expected := 0
	if got != expected {
		t.Errorf("processBuffer() = %d, want %d", got, expected)
	}
}
