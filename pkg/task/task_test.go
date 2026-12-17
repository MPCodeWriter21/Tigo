package task

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseAndSerialize(t *testing.T) {
	tempDir := t.TempDir()
	filePath := filepath.Join(tempDir, "TASK.md")

	initialContent := `# Example Task

- STATUS: OPEN
- PRIORITY: 75
- TAGS: feature, ui
- DUE: 2026-05-11

This is an example description.
With multiple lines.`

	err := os.WriteFile(filePath, []byte(initialContent), 0644)
	if err != nil {
		t.Fatalf("Failed to write initial file: %v", err)
	}

	task, err := Parse("123", filePath)
	if err != nil {
		t.Fatalf("Failed to parse: %v", err)
	}

	if task.Title != "Example Task" {
		t.Errorf("Expected title 'Example Task', got '%s'", task.Title)
	}
	if task.Status != "OPEN" {
		t.Errorf("Expected status 'OPEN', got '%s'", task.Status)
	}
	if task.Priority != 75 {
		t.Errorf("Expected priority 75, got %d", task.Priority)
	}
	if len(task.Tags) != 2 || task.Tags[0] != "feature" || task.Tags[1] != "ui" {
		t.Errorf("Expected tags [feature, ui], got %v", task.Tags)
	}
	if task.DueDate != "2026-05-11" {
		t.Errorf("Expected due date '2026-05-11', got '%s'", task.DueDate)
	}
	if task.Description != "This is an example description.\nWith multiple lines." {
		t.Errorf("Unexpected description: %s", task.Description)
	}

	// Modify and serialize
	task.Title = "Updated Task"
	task.Status = "WIP"
	task.Priority = 90
	task.Tags = []string{"backend"}
	task.DueDate = "2026-06-01"
	task.Description = "New description."

	err = Serialize(task, filePath)
	if err != nil {
		t.Fatalf("Failed to serialize: %v", err)
	}

	// Read back
	task2, err := Parse("123", filePath)
	if err != nil {
		t.Fatalf("Failed to parse after serialize: %v", err)
	}

	if task2.Title != "Updated Task" {
		t.Errorf("Expected title 'Updated Task', got '%s'", task2.Title)
	}
	if task2.Status != "WIP" {
		t.Errorf("Expected status 'WIP', got '%s'", task2.Status)
	}
	if task2.DueDate != "2026-06-01" {
		t.Errorf("Expected due date '2026-06-01', got '%s'", task2.DueDate)
	}
}

func TestValidate_EmptyTitle(t *testing.T) {
	err := Validate(&Task{Title: ""})
	if err != ErrEmptyTitle {
		t.Errorf("expected ErrEmptyTitle, got %v", err)
	}
}

func TestValidate_ValidTitle(t *testing.T) {
	err := Validate(&Task{Title: "Valid Task"})
	if err != nil {
		t.Errorf("expected nil, got %v", err)
	}
}

func TestValidate_TitleWithNewline(t *testing.T) {
	err := Validate(&Task{Title: "Task\nWithNewline"})
	if err != ErrInvalidTitle {
		t.Errorf("expected ErrInvalidTitle, got %v", err)
	}
}

func TestValidate_TitleWithCarriageReturn(t *testing.T) {
	err := Validate(&Task{Title: "Task\rWithCR"})
	if err != ErrInvalidTitle {
		t.Errorf("expected ErrInvalidTitle, got %v", err)
	}
}

func TestValidate_WhitespaceOnlyTitle(t *testing.T) {
	err := Validate(&Task{Title: "   "})
	if err != ErrEmptyTitle {
		t.Errorf("expected ErrEmptyTitle, got %v", err)
	}
}

func TestParse_MetadataLikeLinesInDescription(t *testing.T) {
	tempDir := t.TempDir()
	filePath := filepath.Join(tempDir, "TASK.md")

	desc := "Body line\n- STATUS: CLOSED\n- PRIORITY: 99\n- TAGS: fake\n- DUE: 2020-01-01\nMore text"
	initial := "# Meta test\n\n- STATUS: OPEN\n- PRIORITY: 50\n\n" + desc + "\n"
	if err := os.WriteFile(filePath, []byte(initial), 0644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	parsed, err := Parse("123", filePath)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if parsed.Status != "OPEN" {
		t.Errorf("Status = %q, want OPEN", parsed.Status)
	}
	if parsed.Priority != 50 {
		t.Errorf("Priority = %d, want 50", parsed.Priority)
	}
	if len(parsed.Tags) != 0 {
		t.Errorf("Tags = %v, want empty", parsed.Tags)
	}
	if parsed.DueDate != "" {
		t.Errorf("DueDate = %q, want empty", parsed.DueDate)
	}
	if parsed.Description != desc {
		t.Errorf("Description = %q, want %q", parsed.Description, desc)
	}

	parsed.Title = "Meta renamed"
	if err := Serialize(parsed, filePath); err != nil {
		t.Fatalf("Serialize: %v", err)
	}

	reparsed, err := Parse("123", filePath)
	if err != nil {
		t.Fatalf("re-Parse: %v", err)
	}
	if reparsed.Status != "OPEN" || reparsed.Priority != 50 {
		t.Errorf("metadata corrupted after serialize: status=%q priority=%d", reparsed.Status, reparsed.Priority)
	}
	if reparsed.Description != desc {
		t.Errorf("description lost after serialize: %q", reparsed.Description)
	}
}

func TestParse_DescriptionWithoutBlankLine(t *testing.T) {
	tempDir := t.TempDir()
	filePath := filepath.Join(tempDir, "TASK.md")

	initial := "# Title\n\n- STATUS: OPEN\n- PRIORITY: 50\nFirst description line\n- STATUS: CLOSED\n"
	if err := os.WriteFile(filePath, []byte(initial), 0644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	parsed, err := Parse("123", filePath)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if parsed.Status != "OPEN" {
		t.Errorf("Status = %q, want OPEN", parsed.Status)
	}
	want := "First description line\n- STATUS: CLOSED"
	if parsed.Description != want {
		t.Errorf("Description = %q, want %q", parsed.Description, want)
	}
}

func TestSerialize_AtomicReplaceLeavesNoTempFiles(t *testing.T) {
	tempDir := t.TempDir()
	filePath := filepath.Join(tempDir, "TASK.md")

	initial := "# Task\n\n- STATUS: OPEN\n- PRIORITY: 50\n\nOld description"
	if err := os.WriteFile(filePath, []byte(initial), 0644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	parsed, err := Parse("123", filePath)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	parsed.Title = "Updated"
	if err := Serialize(parsed, filePath); err != nil {
		t.Fatalf("Serialize: %v", err)
	}

	entries, err := os.ReadDir(tempDir)
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	if len(entries) != 1 || entries[0].Name() != "TASK.md" {
		t.Errorf("unexpected files after atomic serialize: %v", entries)
	}
	reparsed, err := Parse("123", filePath)
	if err != nil {
		t.Fatalf("re-Parse: %v", err)
	}
	if reparsed.Title != "Updated" {
		t.Errorf("Title = %q, want Updated", reparsed.Title)
	}
}
