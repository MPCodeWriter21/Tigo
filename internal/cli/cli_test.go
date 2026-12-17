package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/MPCodeWriter21/Tigo/internal/config"
	"github.com/MPCodeWriter21/Tigo/pkg/db"
	"github.com/MPCodeWriter21/Tigo/pkg/task"
)

// setupTest creates a fresh tigo root in a temp directory with optional seed tasks.
func setupTest(t *testing.T) (root string, cfg *config.TigoConfig) {
	t.Helper()
	root = filepath.Join(t.TempDir(), ".tigo")
	if err := db.Init(root); err != nil {
		t.Fatalf("Init: %v", err)
	}
	cfg = config.DefaultConfig()
	return root, cfg
}

// createTestTask creates a task and returns its ID.
func createTestTask(t *testing.T, root, title string, priority int, tags []string) string {
	t.Helper()
	id, err := db.CreateNewTask(root, title, priority, tags, "", "")
	if err != nil {
		t.Fatalf("CreateNewTask: %v", err)
	}
	return id
}

// TestRun_UnknownCommand tests that an unknown command returns an error.
func TestRun_UnknownCommand(t *testing.T) {
	root, cfg := setupTest(t)
	err := Run(root, cfg, []string{"nonexistent"})
	if err == nil || !strings.Contains(err.Error(), "unknown command") {
		t.Errorf("expected unknown command error, got: %v", err)
	}
}

// TestRun_EmptyCommand tests that an empty command returns an error.
func TestRun_EmptyCommand(t *testing.T) {
	root, cfg := setupTest(t)
	err := Run(root, cfg, nil)
	if err == nil || !strings.Contains(err.Error(), "no command specified") {
		t.Errorf("expected 'no command specified' error, got: %v", err)
	}

	err = Run(root, cfg, []string{})
	if err == nil || !strings.Contains(err.Error(), "no command specified") {
		t.Errorf("expected 'no command specified' error, got: %v", err)
	}
}

// TestHelp tests the help command.
func TestHelp(t *testing.T) {
	root, cfg := setupTest(t)
	err := Run(root, cfg, []string{"help"})
	if err != nil {
		t.Errorf("help should succeed, got: %v", err)
	}

	err = Run(root, cfg, []string{"help", "create"})
	if err != nil {
		t.Errorf("help create should succeed, got: %v", err)
	}

	err = Run(root, cfg, []string{"help", "nonexistent"})
	if err == nil || !strings.Contains(err.Error(), "unknown command") {
		t.Errorf("expected unknown command error, got: %v", err)
	}
}

// TestCmdCreate tests the 'create' command.
func TestCmdCreate(t *testing.T) {
	root, cfg := setupTest(t)

	tests := []struct {
		name    string
		args    []string
		wantErr bool
	}{
		{"no title", []string{"create"}, true},
		{"basic", []string{"create", "MyTask"}, false},
		{"with priority", []string{"create", "Task2", "--priority", "80"}, false},
		{"with tags", []string{"create", "Task3", "--tags", "cli,test"}, false},
		{"with due", []string{"create", "Task4", "--due", "2026-12-31"}, false},
		{"with description", []string{"create", "Task5", "--description", "A test task"}, false},
		{"with all flags", []string{"create", "Task6", "--priority", "90", "--tags", "cli,urgent", "--due", "2026-12-31", "--description", "High priority"}, false},
		{"negative priority", []string{"create", "BadTask", "--priority", "-1"}, true},
		{"invalid priority", []string{"create", "BadTask", "--priority", "abc"}, true},
		{"missing priority value", []string{"create", "BadTask", "--priority"}, true},
		{"missing tags value", []string{"create", "BadTask", "--tags"}, true},
		{"relative due", []string{"create", "FutureTask", "--due", "tomorrow"}, false},
		{"invalid due", []string{"create", "BadTask", "--due", "notadate"}, true},
		{"unknown flag", []string{"create", "BadTask", "--badflag"}, true},
		{"title with spaces", []string{"create", "My Task Title"}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Run(root, cfg, tt.args)
			if tt.wantErr && err == nil {
				t.Errorf("expected error for %v", tt.args)
			}
			if !tt.wantErr && err != nil {
				t.Errorf("unexpected error for %v: %v", tt.args, err)
			}
		})
	}

	// Verify tasks were actually created
	ids, err := db.DiscoverTasks(root)
	if err != nil {
		t.Fatalf("DiscoverTasks: %v", err)
	}
	expected := 8
	if len(ids) != expected {
		t.Errorf("expected %d tasks, got %d", expected, len(ids))
	}
}

// TestCmdCreate_VerifyFileContents tests that created tasks have the correct file contents.
func TestCmdCreate_VerifyFileContents(t *testing.T) {
	root, cfg := setupTest(t)

	err := Run(root, cfg, []string{"create", "VerifyTask", "--priority", "75", "--tags", "a,b", "--due", "2026-12-31", "--description", "Verify me"})
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	ids, err := db.DiscoverTasks(root)
	if err != nil || len(ids) == 0 {
		t.Fatalf("DiscoverTasks: %v (ids=%v)", err, ids)
	}

	taskFile := filepath.Join(root, ids[0], "TASK.md")
	data, err := os.ReadFile(taskFile)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}

	content := string(data)
	if !strings.Contains(content, "# VerifyTask") {
		t.Errorf("missing title, got:\n%s", content)
	}
	if !strings.Contains(content, "- PRIORITY: 75") {
		t.Errorf("missing priority, got:\n%s", content)
	}
	if !strings.Contains(content, "- TAGS: a, b") {
		t.Errorf("missing tags, got:\n%s", content)
	}
	if !strings.Contains(content, "- DUE: 2026-12-31") {
		t.Errorf("missing due, got:\n%s", content)
	}
	if !strings.Contains(content, "Verify me") {
		t.Errorf("missing description, got:\n%s", content)
	}
}

// TestCmdList tests the 'list' command.
func TestCmdList(t *testing.T) {
	root, cfg := setupTest(t)

	// Create tasks with different attributes
	id1 := createTestTask(t, root, "Alpha", 50, []string{"go"})
	id2 := createTestTask(t, root, "Beta", 80, []string{"go", "urgent"})
	id3 := createTestTask(t, root, "Gamma", 30, []string{"test"})

	// Close id3
	t3, err := task.Parse(id3, filepath.Join(root, id3, "TASK.md"))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	db.ToggleStatus(root, t3)

	tests := []struct {
		name    string
		args    []string
		wantErr bool
		check   func(t *testing.T, captured string)
	}{
		{"list all", []string{"list", "--status", "*"}, false, func(t *testing.T, s string) {
			if !strings.Contains(s, id1) || !strings.Contains(s, id2) {
				t.Errorf("list should contain tasks, got:\n%s", s)
			}
		}},
		{"list open only", []string{"list", "--status", "open"}, false, func(t *testing.T, s string) {
			if !strings.Contains(s, id2) {
				t.Errorf("open list should contain open tasks, got:\n%s", s)
			}
		}},
		{"list closed only", []string{"list", "--status", "closed"}, false, func(t *testing.T, s string) {
			if !strings.Contains(s, id3) {
				t.Errorf("closed list should contain closed tasks, got:\n%s", s)
			}
		}},
		{"filter by tag", []string{"list", "--status", "*", "--tag", "urgent"}, false, func(t *testing.T, s string) {
			if !strings.Contains(s, id2) {
				t.Errorf("tag filter should match Beta, got:\n%s", s)
			}
		}},
		{"filter by tag no match", []string{"list", "--status", "*", "--tag", "nonexistent"}, false, func(t *testing.T, s string) {
			if !strings.Contains(s, "No tasks found") {
				t.Errorf("expected no tasks, got:\n%s", s)
			}
		}},
		{"filter priority-min", []string{"list", "--status", "*", "--priority-min", "40"}, false, func(t *testing.T, s string) {
			if strings.Contains(s, id3) {
				t.Errorf("priority-min 40 should exclude Gamma (30), got:\n%s", s)
			}
		}},
		{"filter priority-max", []string{"list", "--status", "*", "--priority-max", "60"}, false, func(t *testing.T, s string) {
			if strings.Contains(s, id2) {
				t.Errorf("priority-max 60 should exclude Beta (80), got:\n%s", s)
			}
		}},
		{"limit results", []string{"list", "--status", "*", "--limit", "1"}, false, func(t *testing.T, s string) {
			lines := strings.Count(s, "\n")
			if lines > 2 {
				t.Errorf("limit 1 should show at most 1 task, got %d lines:\n%s", lines, s)
			}
		}},
		{"custom status", []string{"list", "--status", "CUSTOM"}, false, func(t *testing.T, s string) {
			if !strings.Contains(s, "No tasks found") {
				t.Errorf("expected no tasks with CUSTOM status, got:\n%s", s)
			}
		}},
		{"default status (open)", []string{"list"}, false, func(t *testing.T, s string) {
			if !strings.Contains(s, id2) {
				t.Errorf("open list should contain open tasks, got:\n%s", s)
			}
		}},
		{"comma-separated status", []string{"list", "--status", "open,closed"}, false, func(t *testing.T, s string) {
			if !strings.Contains(s, id1) || !strings.Contains(s, id3) {
				t.Errorf("comma-separated should include open and closed, got:\n%s", s)
			}
		}},
		{"invalid sort", []string{"list", "--sort", "bad"}, true, nil},
		{"invalid limit", []string{"list", "--limit", "-1"}, true, nil},
		{"unknown flag", []string{"list", "--badflag"}, true, nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r, w, err := os.Pipe()
			if err != nil {
				t.Fatalf("pipe: %v", err)
			}
			stdout := os.Stdout
			os.Stdout = w

			runErr := Run(root, cfg, tt.args)

			w.Close()
			os.Stdout = stdout
			var buf strings.Builder
			readBuf := make([]byte, 4096)
			for {
				n, err := r.Read(readBuf)
				if n > 0 {
					buf.Write(readBuf[:n])
				}
				if err != nil {
					break
				}
			}

			if tt.wantErr && runErr == nil {
				t.Errorf("expected error for %v", tt.args)
			}
			if !tt.wantErr && runErr != nil {
				t.Errorf("unexpected error for %v: %v", tt.args, runErr)
			}
			if tt.check != nil {
				tt.check(t, buf.String())
			}
		})
	}
}

// TestCmdShow tests the 'show' command.
func TestCmdShow(t *testing.T) {
	root, cfg := setupTest(t)
	id := createTestTask(t, root, "ShowTask", 60, []string{"demo"})

	tests := []struct {
		name    string
		args    []string
		wantErr bool
	}{
		{"no id", []string{"show"}, true},
		{"valid id", []string{"show", id}, false},
		{"nonexistent id", []string{"show", "00000000-000000"}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Run(root, cfg, tt.args)
			if tt.wantErr && err == nil {
				t.Errorf("expected error for %v", tt.args)
			}
			if !tt.wantErr && err != nil {
				t.Errorf("unexpected error for %v: %v", tt.args, err)
			}
		})
	}
}

// TestCmdEdit tests the 'edit' command.
func TestCmdEdit(t *testing.T) {
	root, cfg := setupTest(t)
	id := createTestTask(t, root, "EditMe", 50, []string{"old"})

	tests := []struct {
		name    string
		args    []string
		wantErr bool
	}{
		{"no id", []string{"edit"}, true},
		{"no changes", []string{"edit", id}, true},
		{"change title", []string{"edit", id, "--title", "Edited"}, false},
		{"change priority", []string{"edit", id, "--priority", "99"}, false},
		{"change tags", []string{"edit", id, "--tags", "new,tag"}, false},
		{"change due", []string{"edit", id, "--due", "2026-12-31"}, false},
		{"change description", []string{"edit", id, "--description", "Updated desc"}, false},
		{"change status", []string{"edit", id, "--status", "closed"}, false},
		{"change status to open", []string{"edit", id, "--status", "open"}, false},
		{"all changes", []string{"edit", id, "--title", "Final", "--priority", "100", "--tags", "final", "--due", "2027-01-01", "--description", "Done", "--status", "closed"}, false},
		{"set custom status", []string{"edit", id, "--status", "CUSTOM_STATUS"}, false},
		{"invalid priority", []string{"edit", id, "--priority", "abc"}, true},
		{"negative priority", []string{"edit", id, "--priority", "-1"}, true},
		{"unknown flag", []string{"edit", id, "--badflag"}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Run(root, cfg, tt.args)
			if tt.wantErr && err == nil {
				t.Errorf("expected error for %v", tt.args)
			}
			if !tt.wantErr && err != nil {
				t.Errorf("unexpected error for %v: %v", tt.args, err)
			}
		})
	}

	// Verify final state
	taskFile := filepath.Join(root, id, "TASK.md")
	data, err := os.ReadFile(taskFile)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	content := string(data)
	if !strings.Contains(content, "# Final") {
		t.Errorf("expected title Final, got:\n%s", content)
	}
	if !strings.Contains(content, "- PRIORITY: 100") {
		t.Errorf("expected priority 100, got:\n%s", content)
	}
	if !strings.Contains(content, "- TAGS: final") {
		t.Errorf("expected tags final, got:\n%s", content)
	}
	if !strings.Contains(content, "- DUE: 2027-01-01") {
		t.Errorf("expected due 2027-01-01, got:\n%s", content)
	}
	if !strings.Contains(content, "- STATUS: CUSTOM_STATUS") {
		t.Errorf("expected status CUSTOM_STATUS, got:\n%s", content)
	}
	if !strings.Contains(content, "Done") {
		t.Errorf("expected description Done, got:\n%s", content)
	}
}

// TestCmdDelete tests the 'delete' command.
func TestCmdDelete(t *testing.T) {
	root, cfg := setupTest(t)
	id := createTestTask(t, root, "DeleteMe", 50, nil)

	tests := []struct {
		name    string
		args    []string
		wantErr bool
	}{
		{"no id", []string{"delete"}, true},
		{"valid", []string{"delete", id}, false},
		{"already deleted", []string{"delete", id}, true},
		{"nonexistent", []string{"delete", "00000000-000000"}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Run(root, cfg, tt.args)
			if tt.wantErr && err == nil {
				t.Errorf("expected error for %v", tt.args)
			}
			if !tt.wantErr && err != nil {
				t.Errorf("unexpected error for %v: %v", tt.args, err)
			}
		})
	}
}

// TestCmdCloseOpen tests the 'close' and 'open' commands.
func TestCmdCloseOpen(t *testing.T) {
	root, cfg := setupTest(t)
	id := createTestTask(t, root, "ToggleMe", 50, nil)

	// Test close
	if err := Run(root, cfg, []string{"close", id}); err != nil {
		t.Fatalf("close: %v", err)
	}
	t1, err := task.Parse(id, filepath.Join(root, id, "TASK.md"))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if t1.Status != "CLOSED" {
		t.Errorf("expected CLOSED, got %s", t1.Status)
	}

	// Close again should say already closed
	if err := Run(root, cfg, []string{"close", id}); err != nil {
		t.Errorf("close again should succeed, got: %v", err)
	}

	// Test open
	if err := Run(root, cfg, []string{"open", id}); err != nil {
		t.Fatalf("open: %v", err)
	}
	t2, err := task.Parse(id, filepath.Join(root, id, "TASK.md"))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if t2.Status != "OPEN" {
		t.Errorf("expected OPEN, got %s", t2.Status)
	}

	// Open again should say already open
	if err := Run(root, cfg, []string{"open", id}); err != nil {
		t.Errorf("open again should succeed, got: %v", err)
	}
}

// TestCmdCloseOpen_Errors tests error cases for close/open.
func TestCmdCloseOpen_Errors(t *testing.T) {
	root, cfg := setupTest(t)

	tests := []struct {
		name string
		args []string
	}{
		{"close no id", []string{"close"}},
		{"open no id", []string{"open"}},
		{"close nonexistent", []string{"close", "00000000-000000"}},
		{"open nonexistent", []string{"open", "00000000-000000"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Run(root, cfg, tt.args)
			if err == nil {
				t.Errorf("expected error for %v", tt.args)
			}
		})
	}
}

// TestCmdTags tests the 'tags' command.
func TestCmdTags(t *testing.T) {
	root, cfg := setupTest(t)

	createTestTask(t, root, "Task1", 50, []string{"go", "urgent"})
	createTestTask(t, root, "Task2", 50, []string{"go", "test"})
	createTestTask(t, root, "Task3", 50, []string{"urgent"})

	tests := []struct {
		name    string
		args    []string
		wantErr bool
		check   func(t *testing.T, captured string)
	}{
		{"default (open)", []string{"tags"}, false, nil},
		{"all statuses", []string{"tags", "--status", "*"}, false, func(t *testing.T, s string) {
			if !strings.Contains(s, "go") || !strings.Contains(s, "urgent") || !strings.Contains(s, "test") {
				t.Errorf("tags should contain all tags, got:\n%s", s)
			}
		}},
		{"sort by name", []string{"tags", "--status", "*", "--sort", "name"}, false, nil},
		{"sort by count", []string{"tags", "--status", "*", "--sort", "count"}, false, nil},
		{"filter by open", []string{"tags", "--status", "open"}, false, nil},
		{"no tags in closed", []string{"tags", "--status", "closed"}, false, func(t *testing.T, s string) {
			if !strings.Contains(s, "No tags found") {
				t.Errorf("expected no tags for closed, got:\n%s", s)
			}
		}},
		{"invalid sort", []string{"tags", "--status", "*", "--sort", "bad"}, true, nil},
		{"unknown flag", []string{"tags", "--badflag"}, true, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r, w, err := os.Pipe()
			if err != nil {
				t.Fatalf("pipe: %v", err)
			}
			stdout := os.Stdout
			os.Stdout = w

			runErr := Run(root, cfg, tt.args)

			w.Close()
			os.Stdout = stdout
			var buf strings.Builder
			readBuf := make([]byte, 4096)
			for {
				n, err := r.Read(readBuf)
				if n > 0 {
					buf.Write(readBuf[:n])
				}
				if err != nil {
					break
				}
			}

			if tt.wantErr && runErr == nil {
				t.Errorf("expected error for %v", tt.args)
			}
			if !tt.wantErr && runErr != nil {
				t.Errorf("unexpected error for %v: %v", tt.args, runErr)
			}
			if tt.check != nil {
				tt.check(t, buf.String())
			}
		})
	}
}

// TestCmdTop tests the 'top' command.
func TestCmdTop(t *testing.T) {
	root, cfg := setupTest(t)

	createTestTask(t, root, "Low", 10, nil)
	createTestTask(t, root, "High", 90, nil)
	createTestTask(t, root, "Mid", 50, nil)

	tests := []struct {
		name    string
		args    []string
		wantErr bool
	}{
		{"no arg", []string{"top"}, true},
		{"invalid n", []string{"top", "abc"}, true},
		{"negative n", []string{"top", "-1"}, true},
		{"top 1", []string{"top", "1"}, false},
		{"top 5", []string{"top", "5"}, false},
		{"top 2 open", []string{"top", "2", "--status", "open"}, false},
		{"top with wildcard", []string{"top", "10", "--status", "*"}, false},
		{"unknown flag", []string{"top", "1", "--badflag"}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Run(root, cfg, tt.args)
			if tt.wantErr && err == nil {
				t.Errorf("expected error for %v", tt.args)
			}
			if !tt.wantErr && err != nil {
				t.Errorf("unexpected error for %v: %v", tt.args, err)
			}
		})
	}
}

// TestCmdNext tests the 'next' command.
func TestCmdNext(t *testing.T) {
	root, cfg := setupTest(t)

	createTestTask(t, root, "Later", 50, nil)
	id, err := db.CreateNewTask(root, "Soon", 50, nil, "2099-12-31", "")
	if err != nil {
		t.Fatalf("CreateNewTask: %v", err)
	}

	// Verify next finds the correct task
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}
	stdout := os.Stdout
	os.Stdout = w
	Run(root, cfg, []string{"next"})
	w.Close()
	os.Stdout = stdout
	var buf strings.Builder
	readBuf := make([]byte, 4096)
	for {
		n, err := r.Read(readBuf)
		if n > 0 {
			buf.Write(readBuf[:n])
		}
		if err != nil {
			break
		}
	}
	if !strings.Contains(buf.String(), id) {
		t.Errorf("next should find Soon (%s), got:\n%s", id, buf.String())
	}

	tests := []struct {
		name    string
		args    []string
		wantErr bool
	}{
		{"default", []string{"next"}, false},
		{"with status", []string{"next", "--status", "open"}, false},
		{"wildcard", []string{"next", "--status", "*"}, false},
		{"no matches", []string{"next", "--status", "closed"}, false},
		{"unknown flag", []string{"next", "--badflag"}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Run(root, cfg, tt.args)
			if tt.wantErr && err == nil {
				t.Errorf("expected error for %v", tt.args)
			}
			if !tt.wantErr && err != nil {
				t.Errorf("unexpected error for %v: %v", tt.args, err)
			}
		})
	}
}

// TestCmdOverdue tests the 'overdue' command.
func TestCmdOverdue(t *testing.T) {
	root, cfg := setupTest(t)

	overdueID, err := db.CreateNewTask(root, "OverdueTask", 50, nil, "2020-01-01", "")
	if err != nil {
		t.Fatalf("CreateNewTask: %v", err)
	}
	db.CreateNewTask(root, "FutureTask", 50, nil, "2099-12-31", "")

	tests := []struct {
		name    string
		args    []string
		wantErr bool
		check   func(t *testing.T, captured string)
	}{
		{"default", []string{"overdue"}, false, func(t *testing.T, s string) {
			if !strings.Contains(s, overdueID) {
				t.Errorf("overdue should find OverdueTask (%s), got:\n%s", overdueID, s)
			}
		}},
		{"with status", []string{"overdue", "--status", "open"}, false, nil},
		{"wildcard", []string{"overdue", "--status", "*"}, false, nil},
		{"closed only", []string{"overdue", "--status", "closed"}, false, func(t *testing.T, s string) {
			if !strings.Contains(s, "No overdue tasks") {
				t.Errorf("expected no overdue closed tasks, got:\n%s", s)
			}
		}},
		{"unknown flag", []string{"overdue", "--badflag"}, true, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r, w, err := os.Pipe()
			if err != nil {
				t.Fatalf("pipe: %v", err)
			}
			stdout := os.Stdout
			os.Stdout = w

			runErr := Run(root, cfg, tt.args)

			w.Close()
			os.Stdout = stdout
			var buf strings.Builder
			readBuf := make([]byte, 4096)
			for {
				n, err := r.Read(readBuf)
				if n > 0 {
					buf.Write(readBuf[:n])
				}
				if err != nil {
					break
				}
			}

			if tt.wantErr && runErr == nil {
				t.Errorf("expected error for %v", tt.args)
			}
			if !tt.wantErr && runErr != nil {
				t.Errorf("unexpected error for %v: %v", tt.args, runErr)
			}
			if tt.check != nil {
				tt.check(t, buf.String())
			}
		})
	}
}

// TestCmdSearch tests the 'search' command.
func TestCmdSearch(t *testing.T) {
	root, cfg := setupTest(t)

	createTestTask(t, root, "DatabaseSetup", 50, []string{"db"})
	createTestTask(t, root, "APIEndpoint", 50, []string{"api"})
	createTestTask(t, root, "DatabaseMigration", 50, []string{"db", "migration"})

	tests := []struct {
		name    string
		args    []string
		wantErr bool
		check   func(t *testing.T, captured string)
	}{
		{"no query", []string{"search"}, true, nil},
		{"match title", []string{"search", "Database", "--status", "*"}, false, func(t *testing.T, s string) {
			if !strings.Contains(s, "DatabaseSetup") || !strings.Contains(s, "DatabaseMigration") {
				t.Errorf("search should match title, got:\n%s", s)
			}
		}},
		{"match tag", []string{"search", "api", "--status", "*"}, false, func(t *testing.T, s string) {
			if !strings.Contains(s, "APIEndpoint") {
				t.Errorf("search should match tag, got:\n%s", s)
			}
		}},
		{"no match", []string{"search", "zzz", "--status", "*"}, false, func(t *testing.T, s string) {
			if !strings.Contains(s, "No matching tasks") {
				t.Errorf("expected no matches, got:\n%s", s)
			}
		}},
		{"regex alternation", []string{"search", "DatabaseSetup|APIEndpoint", "--status", "*"}, false, func(t *testing.T, s string) {
			if !strings.Contains(s, "DatabaseSetup") || !strings.Contains(s, "APIEndpoint") {
				t.Errorf("regex alternation should match both tasks, got:\n%s", s)
			}
			if strings.Contains(s, "DatabaseMigration") {
				t.Errorf("regex alternation matched an unexpected task, got:\n%s", s)
			}
		}},
		{"regex anchor", []string{"search", "^DatabaseM", "--status", "*"}, false, func(t *testing.T, s string) {
			if !strings.Contains(s, "DatabaseMigration") {
				t.Errorf("anchored regex should match DatabaseMigration, got:\n%s", s)
			}
			if strings.Contains(s, "DatabaseSetup") {
				t.Errorf("anchored regex should not match DatabaseSetup, got:\n%s", s)
			}
		}},
		{"regex group", []string{"search", "Database(Setup|Migration)", "--status", "*"}, false, func(t *testing.T, s string) {
			if !strings.Contains(s, "DatabaseSetup") || !strings.Contains(s, "DatabaseMigration") {
				t.Errorf("group regex should match both, got:\n%s", s)
			}
		}},
		{"invalid regex falls back to literal", []string{"search", "[", "--status", "*"}, false, func(t *testing.T, s string) {
			if !strings.Contains(s, "No matching tasks") {
				t.Errorf("invalid regex should fall back to a literal search, got:\n%s", s)
			}
		}},
		{"literal fallback matches", []string{"search", "Database(", "--status", "*"}, false, func(t *testing.T, s string) {
			if !strings.Contains(s, "No matching tasks") {
				t.Errorf("unmatched literal should find nothing, got:\n%s", s)
			}
		}},
		{"with limit", []string{"search", "Database", "--status", "*", "--limit", "1"}, false, func(t *testing.T, s string) {
			lines := strings.Count(s, "\n")
			if lines > 2 {
				t.Errorf("limit 1 should show at most 1 task, got %d lines:\n%s", lines, s)
			}
		}},
		{"with status filter", []string{"search", "Database", "--status", "closed"}, false, func(t *testing.T, s string) {
			if !strings.Contains(s, "No matching tasks") {
				t.Errorf("expected no matches for closed, got:\n%s", s)
			}
		}},
		{"unknown flag", []string{"search", "test", "--badflag"}, true, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r, w, err := os.Pipe()
			if err != nil {
				t.Fatalf("pipe: %v", err)
			}
			stdout := os.Stdout
			os.Stdout = w

			runErr := Run(root, cfg, tt.args)

			w.Close()
			os.Stdout = stdout
			var buf strings.Builder
			readBuf := make([]byte, 4096)
			for {
				n, err := r.Read(readBuf)
				if n > 0 {
					buf.Write(readBuf[:n])
				}
				if err != nil {
					break
				}
			}

			if tt.wantErr && runErr == nil {
				t.Errorf("expected error for %v", tt.args)
			}
			if !tt.wantErr && runErr != nil {
				t.Errorf("unexpected error for %v: %v", tt.args, runErr)
			}
			if tt.check != nil {
				tt.check(t, buf.String())
			}
		})
	}
}

// TestCmdStats tests the 'stats' command.
func TestCmdStats(t *testing.T) {
	root, cfg := setupTest(t)

	createTestTask(t, root, "Open1", 50, nil)
	createTestTask(t, root, "Open2", 50, nil)

	id, err := db.CreateNewTask(root, "ToClose", 50, nil, "", "")
	if err != nil {
		t.Fatalf("CreateNewTask: %v", err)
	}
	db.ToggleStatus(root, &task.Task{ID: id, Status: "OPEN"})

	db.CreateNewTask(root, "Overdue", 50, nil, "2020-01-01", "")

	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}
	stdout := os.Stdout
	os.Stdout = w

	if err := Run(root, cfg, []string{"stats"}); err != nil {
		t.Fatalf("stats: %v", err)
	}

	w.Close()
	os.Stdout = stdout
	var buf strings.Builder
	readBuf := make([]byte, 4096)
	for {
		n, err := r.Read(readBuf)
		if n > 0 {
			buf.Write(readBuf[:n])
		}
		if err != nil {
			break
		}
	}

	output := buf.String()
	if !strings.Contains(output, "Total tasks:") {
		t.Errorf("stats missing total, got:\n%s", output)
	}
	if !strings.Contains(output, "Open:") {
		t.Errorf("stats missing open count, got:\n%s", output)
	}
	if !strings.Contains(output, "Closed:") {
		t.Errorf("stats missing closed count, got:\n%s", output)
	}
	if !strings.Contains(output, "Overdue:") {
		t.Errorf("stats missing overdue count, got:\n%s", output)
	}
}

// TestNoSandboxLeak verifies that no test creates files outside its temp directory.
func TestNoSandboxLeak(t *testing.T) {
	root, cfg := setupTest(t)
	origHome := os.Getenv("HOME")
	origUserProfile := os.Getenv("USERPROFILE")
	t.Setenv("HOME", t.TempDir())
	t.Setenv("USERPROFILE", t.TempDir())

	commands := [][]string{
		{"help"},
		{"create", "TestTask"},
		{"stats"},
	}
	for _, args := range commands {
		if err := Run(root, cfg, args); err != nil {
			t.Errorf("command %v failed: %v", args, err)
		}
	}

	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		return err
	})
	if err != nil {
		t.Errorf("walk root failed: %v", err)
	}

	if origHome != "" {
		os.Setenv("HOME", origHome)
	}
	if origUserProfile != "" {
		os.Setenv("USERPROFILE", origUserProfile)
	}
}

// TestCmdDelete_PathTraversal verifies invalid IDs cannot escape the task root.
func TestCmdDelete_PathTraversal(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, ".tigo")
	if err := db.Init(root); err != nil {
		t.Fatalf("Init: %v", err)
	}
	cfg := config.DefaultConfig()

	victim := filepath.Join(base, "victim")
	if err := os.MkdirAll(victim, 0755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	if err := os.WriteFile(filepath.Join(victim, "important.txt"), []byte("keep"), 0644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	outside := filepath.Join(base, "outside")
	if err := os.MkdirAll(outside, 0755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	if err := os.WriteFile(filepath.Join(outside, "TASK.md"), []byte("# Secret\n\n- STATUS: OPEN\n- PRIORITY: 50\n\nhi\n"), 0644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	invalidIDs := []string{".", "..", "../victim", outside, "missing"}
	for _, id := range invalidIDs {
		if err := Run(root, cfg, []string{"delete", id}); err == nil {
			t.Errorf("delete %q should fail", id)
		}
	}

	if _, err := os.Stat(root); err != nil {
		t.Errorf("task root should still exist: %v", err)
	}
	if _, err := os.Stat(filepath.Join(victim, "important.txt")); err != nil {
		t.Errorf("victim directory should not be deleted: %v", err)
	}
	for _, cmd := range []string{"show", "edit"} {
		if err := Run(root, cfg, []string{cmd, "../outside"}); err == nil {
			t.Errorf("%s ../outside should fail", cmd)
		}
	}

	validID := createTestTask(t, root, "Valid", 50, nil)
	if err := Run(root, cfg, []string{"delete", validID}); err != nil {
		t.Errorf("valid delete failed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, validID)); !os.IsNotExist(err) {
		t.Errorf("valid task directory should be deleted")
	}
}

// TestCmdDescriptionMetadataLines verifies metadata-like description lines are preserved.
func TestCmdDescriptionMetadataLines(t *testing.T) {
	root, cfg := setupTest(t)
	desc := "Body line\n- STATUS: CLOSED\n- PRIORITY: 99\nMore text"
	id, err := db.CreateNewTask(root, "Meta test", 50, nil, "", desc)
	if err != nil {
		t.Fatalf("CreateNewTask: %v", err)
	}

	parsed, err := task.Parse(id, filepath.Join(root, id, "TASK.md"))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if parsed.Status != "OPEN" || parsed.Priority != 50 {
		t.Fatalf("metadata corrupted in description: status=%s priority=%d", parsed.Status, parsed.Priority)
	}

	if err := Run(root, cfg, []string{"edit", id, "--title", "Meta renamed"}); err != nil {
		t.Fatalf("edit: %v", err)
	}
	parsed, err = task.Parse(id, filepath.Join(root, id, "TASK.md"))
	if err != nil {
		t.Fatalf("Parse after edit: %v", err)
	}
	if parsed.Status != "OPEN" || parsed.Priority != 50 {
		t.Errorf("metadata changed after edit: status=%s priority=%d", parsed.Status, parsed.Priority)
	}
	if parsed.Description != desc {
		t.Errorf("Description = %q, want %q", parsed.Description, desc)
	}

	if err := Run(root, cfg, []string{"close", id}); err != nil {
		t.Fatalf("close: %v", err)
	}
	parsed, err = task.Parse(id, filepath.Join(root, id, "TASK.md"))
	if err != nil {
		t.Fatalf("Parse after close: %v", err)
	}
	if parsed.Status != "CLOSED" || parsed.Priority != 50 {
		t.Errorf("after close: status=%s priority=%d, want CLOSED/50", parsed.Status, parsed.Priority)
	}
	if parsed.Description != desc {
		t.Errorf("Description after close = %q, want %q", parsed.Description, desc)
	}
}

// TestCmdCloseOpen_CustomStatus verifies close/open work from custom statuses.
func TestCmdCloseOpen_CustomStatus(t *testing.T) {
	root, cfg := setupTest(t)
	id := createTestTask(t, root, "Custom status", 50, nil)

	if err := Run(root, cfg, []string{"edit", id, "--status", "in_progress"}); err != nil {
		t.Fatalf("edit status: %v", err)
	}
	if err := Run(root, cfg, []string{"close", id}); err != nil {
		t.Fatalf("close from custom status: %v", err)
	}
	got, err := task.Parse(id, filepath.Join(root, id, "TASK.md"))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if got.Status != "CLOSED" {
		t.Errorf("status after close = %q, want CLOSED", got.Status)
	}

	if err := Run(root, cfg, []string{"edit", id, "--status", "in_progress"}); err != nil {
		t.Fatalf("edit status: %v", err)
	}
	if err := Run(root, cfg, []string{"open", id}); err != nil {
		t.Fatalf("open from custom status: %v", err)
	}
	got, err = task.Parse(id, filepath.Join(root, id, "TASK.md"))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if got.Status != "OPEN" {
		t.Errorf("status after open = %q, want OPEN", got.Status)
	}
}

// TestReadOnlyCommandsOnMissingRoot checks read-only commands do not create root.
func TestReadOnlyCommandsOnMissingRoot(t *testing.T) {
	root := filepath.Join(t.TempDir(), ".tigo")
	cfg := config.DefaultConfig()

	cmdList := Run(root, cfg, []string{"list"})
	if cmdList != nil {
		t.Fatalf("list on missing root failed: %v", cmdList)
	}
	for _, cmd := range []string{"stats", "tags", "next", "overdue", "search"} {
		args := []string{cmd}
		if cmd == "search" {
			args = append(args, "query")
		}
		if err := Run(root, cfg, args); err != nil {
			t.Errorf("%v on missing root failed: %v", args, err)
		}
	}
	if _, err := os.Stat(root); !os.IsNotExist(err) {
		t.Errorf("read-only commands created task root %s", root)
	}
}

// TestCmdCreate_HelpAndFlagOrder verifies help flags never create tasks and
// flags may appear before the title.
func TestCmdCreate_HelpAndFlagOrder(t *testing.T) {
	root, cfg := setupTest(t)

	for _, args := range [][]string{
		{"create", "--help"},
		{"create", "-h"},
		{"create", "--priority", "80", "Title"},
		{"create", "--priority", "80"},
	} {
		err := Run(root, cfg, args)
		wantErr := len(args) == 3 // missing title in the last case
		if wantErr && err == nil {
			t.Errorf("expected error for %v", args)
		}
		if !wantErr && err != nil {
			t.Errorf("unexpected error for %v: %v", args, err)
		}
	}
	ids, err := db.DiscoverTasks(root)
	if err != nil {
		t.Fatalf("DiscoverTasks: %v", err)
	}
	if len(ids) != 1 {
		t.Fatalf("expected only one task created, got %d", len(ids))
	}
	parsed, err := task.Parse(ids[0], filepath.Join(root, ids[0], "TASK.md"))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if parsed.Title != "Title" || parsed.Priority != 80 {
		t.Errorf("got title=%q priority=%d, want Title/80", parsed.Title, parsed.Priority)
	}

	if err := Run(root, cfg, []string{"create", "--", "-dash title"}); err != nil {
		t.Fatalf("create -- -dash title: %v", err)
	}
	if err := Run(root, cfg, []string{"create", "--badflag", "Title"}); err == nil {
		t.Errorf("unknown leading flag should fail")
	}
	if err := Run(root, cfg, []string{"create", "One", "Two"}); err == nil {
		t.Errorf("multiple titles should fail")
	}
	ids, err = db.DiscoverTasks(root)
	if err != nil {
		t.Fatalf("DiscoverTasks: %v", err)
	}
	if len(ids) != 2 {
		t.Errorf("expected 2 tasks after valid creates, got %d", len(ids))
	}
}

// TestCmdNext_ExcludesOverdue verifies next only returns upcoming tasks.
func TestCmdNext_ExcludesOverdue(t *testing.T) {
	root, cfg := setupTest(t)

	overdueID, err := db.CreateNewTask(root, "Overdue", 50, nil, "2020-01-01", "")
	if err != nil {
		t.Fatalf("CreateNewTask: %v", err)
	}
	futureID, err := db.CreateNewTask(root, "Future", 50, nil, "2099-12-31", "")
	if err != nil {
		t.Fatalf("CreateNewTask: %v", err)
	}

	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}
	stdout := os.Stdout
	os.Stdout = w
	runErr := Run(root, cfg, []string{"next"})
	w.Close()
	os.Stdout = stdout
	if runErr != nil {
		t.Fatalf("next: %v", runErr)
	}
	var buf strings.Builder
	readBuf := make([]byte, 4096)
	for {
		n, err := r.Read(readBuf)
		if n > 0 {
			buf.Write(readBuf[:n])
		}
		if err != nil {
			break
		}
	}
	out := buf.String()
	if !strings.Contains(out, futureID) {
		t.Errorf("next should return future task %s, got:\n%s", futureID, out)
	}
	if strings.Contains(out, overdueID) {
		t.Errorf("next should not return overdue task %s, got:\n%s", overdueID, out)
	}

	// Only overdue tasks should report no upcoming tasks.
	root2, cfg2 := setupTest(t)
	if _, err := db.CreateNewTask(root2, "Overdue only", 50, nil, "2020-01-01", ""); err != nil {
		t.Fatalf("CreateNewTask: %v", err)
	}
	r, w, err = os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}
	os.Stdout = w
	runErr = Run(root2, cfg2, []string{"next"})
	w.Close()
	os.Stdout = stdout
	if runErr != nil {
		t.Fatalf("next with only overdue: %v", runErr)
	}
	buf.Reset()
	for {
		n, err := r.Read(readBuf)
		if n > 0 {
			buf.Write(readBuf[:n])
		}
		if err != nil {
			break
		}
	}
	if !strings.Contains(buf.String(), "No upcoming tasks") {
		t.Errorf("expected no upcoming tasks, got:\n%s", buf.String())
	}
}

// TestCmdStats_OverdueExcludesClosed verifies closed tasks are not overdue.
func TestCmdStats_OverdueExcludesClosed(t *testing.T) {
	root, cfg := setupTest(t)

	if _, err := db.CreateNewTask(root, "Open overdue", 50, nil, "2020-01-01", ""); err != nil {
		t.Fatalf("CreateNewTask: %v", err)
	}
	closedID, err := db.CreateNewTask(root, "Closed overdue", 50, nil, "2020-01-01", "")
	if err != nil {
		t.Fatalf("CreateNewTask: %v", err)
	}
	if err := Run(root, cfg, []string{"close", closedID}); err != nil {
		t.Fatalf("close: %v", err)
	}

	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}
	stdout := os.Stdout
	os.Stdout = w
	runErr := Run(root, cfg, []string{"stats"})
	w.Close()
	os.Stdout = stdout
	if runErr != nil {
		t.Fatalf("stats: %v", runErr)
	}
	var buf strings.Builder
	readBuf := make([]byte, 4096)
	for {
		n, err := r.Read(readBuf)
		if n > 0 {
			buf.Write(readBuf[:n])
		}
		if err != nil {
			break
		}
	}
	out := buf.String()
	if !strings.Contains(out, "Open:         1") {
		t.Errorf("expected Open: 1, got:\n%s", out)
	}
	if !strings.Contains(out, "Closed:       1") {
		t.Errorf("expected Closed: 1, got:\n%s", out)
	}
	if !strings.Contains(out, "Overdue:      1") {
		t.Errorf("expected Overdue: 1, got:\n%s", out)
	}
}

// TestCmdEdit_ClearDue verifies edit --due "" clears an existing due date.
func TestCmdEdit_ClearDue(t *testing.T) {
	root, cfg := setupTest(t)
	id, err := db.CreateNewTask(root, "Due task", 50, nil, "2030-01-01", "")
	if err != nil {
		t.Fatalf("CreateNewTask: %v", err)
	}

	if err := Run(root, cfg, []string{"edit", id, "--due", ""}); err != nil {
		t.Fatalf("edit --due empty: %v", err)
	}
	parsed, err := task.Parse(id, filepath.Join(root, id, "TASK.md"))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if parsed.DueDate != "" || parsed.DueDateTime != nil {
		t.Errorf("due date not cleared: raw=%q parsed=%v", parsed.DueDate, parsed.DueDateTime)
	}
	data, err := os.ReadFile(filepath.Join(root, id, "TASK.md"))
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if strings.Contains(string(data), "- DUE:") {
		t.Errorf("TASK.md still contains DUE metadata:\n%s", data)
	}

	// Invalid non-empty due dates must still fail.
	if err := Run(root, cfg, []string{"edit", id, "--due", "not-a-date"}); err == nil {
		t.Errorf("invalid due date should fail")
	}

	// create --due "" is explicitly rejected.
	before, _ := db.DiscoverTasks(root)
	if err := Run(root, cfg, []string{"create", "Bad", "--due", ""}); err == nil {
		t.Errorf("create --due empty should fail")
	}
	after, _ := db.DiscoverTasks(root)
	if len(after) != len(before) {
		t.Errorf("failed create added a task")
	}
}

// TestCmdTags_CaseInsensitive verifies tag counts aggregate across cases.
func TestCmdTags_CaseInsensitive(t *testing.T) {
	root, cfg := setupTest(t)

	idA := createTestTask(t, root, "A", 50, []string{"Bug", "ui"})
	idB := createTestTask(t, root, "B", 50, []string{"bug", "UI"})
	idC := createTestTask(t, root, "C", 50, []string{"Bug"})

	capture := func(args []string) string {
		t.Helper()
		r, w, err := os.Pipe()
		if err != nil {
			t.Fatalf("pipe: %v", err)
		}
		stdout := os.Stdout
		os.Stdout = w
		runErr := Run(root, cfg, args)
		w.Close()
		os.Stdout = stdout
		if runErr != nil {
			t.Fatalf("%v: %v", args, runErr)
		}
		var buf strings.Builder
		readBuf := make([]byte, 4096)
		for {
			n, err := r.Read(readBuf)
			if n > 0 {
				buf.Write(readBuf[:n])
			}
			if err != nil {
				break
			}
		}
		return buf.String()
	}

	tagsOut := capture([]string{"tags", "--status", "*"})
	counts := make(map[string]int)
	for _, line := range strings.Split(strings.TrimSpace(tagsOut), "\n") {
		fields := strings.Fields(line)
		if len(fields) != 2 {
			t.Fatalf("unexpected tags line %q", line)
		}
		var n int
		if _, err := fmt.Sscanf(fields[1], "%d", &n); err != nil {
			t.Fatalf("parse count in %q: %v", line, err)
		}
		counts[fields[0]] = n
	}
	if counts["Bug"] != 3 {
		t.Errorf("Bug count = %d, want 3; output:\n%s", counts["Bug"], tagsOut)
	}
	if counts["UI"] != 2 {
		t.Errorf("UI count = %d, want 2; output:\n%s", counts["UI"], tagsOut)
	}
	if len(counts) != 2 {
		t.Errorf("expected 2 unique tags, got %v; output:\n%s", counts, tagsOut)
	}

	listOut := capture([]string{"list", "--status", "*", "--tag", "bug"})
	for _, id := range []string{idA, idB, idC} {
		if !strings.Contains(listOut, id) {
			t.Errorf("list --tag bug missing task %s:\n%s", id, listOut)
		}
	}
}

// TestCmdConcurrentUpdates verifies concurrent edits do not lose each other's changes.
func TestCmdConcurrentUpdates(t *testing.T) {
	for round := 0; round < 5; round++ {
		root, cfg := setupTest(t)
		id, err := db.CreateNewTask(root, "Race task", 50, []string{"race"}, "", "orig")
		if err != nil {
			t.Fatalf("CreateNewTask: %v", err)
		}

		var wg sync.WaitGroup
		errs := make(chan error, 2)
		wg.Add(2)
		go func() {
			defer wg.Done()
			if err := Run(root, cfg, []string{"edit", id, "--title", "Title 1"}); err != nil {
				errs <- err
			}
		}()
		go func() {
			defer wg.Done()
			if err := Run(root, cfg, []string{"edit", id, "--priority", "61"}); err != nil {
				errs <- err
			}
		}()
		wg.Wait()
		close(errs)
		for err := range errs {
			t.Fatalf("round %d: %v", round, err)
		}

		parsed, err := task.Parse(id, filepath.Join(root, id, "TASK.md"))
		if err != nil {
			t.Fatalf("Parse: %v", err)
		}
		if parsed.Title != "Title 1" || parsed.Priority != 61 {
			t.Fatalf("round %d lost update: title=%q priority=%d", round, parsed.Title, parsed.Priority)
		}
	}
}

// TestCmdConcurrentEditAndClose verifies edit and close preserve both changes.
func TestCmdConcurrentEditAndClose(t *testing.T) {
	for round := 0; round < 5; round++ {
		root, cfg := setupTest(t)
		id, err := db.CreateNewTask(root, "Race close", 50, nil, "", "orig")
		if err != nil {
			t.Fatalf("CreateNewTask: %v", err)
		}

		var wg sync.WaitGroup
		errs := make(chan error, 2)
		wg.Add(2)
		go func() {
			defer wg.Done()
			if err := Run(root, cfg, []string{"edit", id, "--title", "Edited"}); err != nil {
				errs <- err
			}
		}()
		go func() {
			defer wg.Done()
			if err := Run(root, cfg, []string{"close", id}); err != nil {
				errs <- err
			}
		}()
		wg.Wait()
		close(errs)
		for err := range errs {
			t.Fatalf("round %d: %v", round, err)
		}

		parsed, err := task.Parse(id, filepath.Join(root, id, "TASK.md"))
		if err != nil {
			t.Fatalf("Parse: %v", err)
		}
		if parsed.Title != "Edited" || parsed.Status != "CLOSED" {
			t.Fatalf("round %d lost update: title=%q status=%q", round, parsed.Title, parsed.Status)
		}
		entries, err := os.ReadDir(filepath.Join(root, id))
		if err != nil {
			t.Fatalf("ReadDir: %v", err)
		}
		for _, e := range entries {
			if e.Name() != "TASK.md" {
				t.Errorf("leftover file %q in task directory", e.Name())
			}
		}
	}
}

// TestCustomStatusCLIDefaults verifies custom statuses appear by default and
// stats totals add up with an Other count.
func TestCustomStatusCLIDefaults(t *testing.T) {
	root, cfg := setupTest(t)

	openID := createTestTask(t, root, "Open task", 50, []string{"shared"})
	customID := createTestTask(t, root, "Custom task", 80, []string{"shared"})
	closedID := createTestTask(t, root, "Closed task", 60, []string{"shared"})
	if err := Run(root, cfg, []string{"edit", customID, "--status", "IN_PROGRESS", "--due", "2030-01-01"}); err != nil {
		t.Fatalf("edit custom: %v", err)
	}
	if err := Run(root, cfg, []string{"close", closedID}); err != nil {
		t.Fatalf("close: %v", err)
	}

	capture := func(args []string) string {
		t.Helper()
		r, w, err := os.Pipe()
		if err != nil {
			t.Fatalf("pipe: %v", err)
		}
		stdout := os.Stdout
		os.Stdout = w
		runErr := Run(root, cfg, args)
		w.Close()
		os.Stdout = stdout
		if runErr != nil {
			t.Fatalf("%v: %v", args, runErr)
		}
		var buf strings.Builder
		readBuf := make([]byte, 4096)
		for {
			n, err := r.Read(readBuf)
			if n > 0 {
				buf.Write(readBuf[:n])
			}
			if err != nil {
				break
			}
		}
		return buf.String()
	}

	// Default commands include custom but not closed.
	for _, tc := range []struct {
		name string
		args []string
	}{
		{"list", []string{"list"}},
		{"search", []string{"search", "Custom"}},
		{"top", []string{"top", "10"}},
	} {
		out := capture(tc.args)
		if !strings.Contains(out, customID) {
			t.Errorf("default %s should include custom status task:\n%s", tc.name, out)
		}
		if strings.Contains(out, closedID) {
			t.Errorf("default %s should exclude closed task:\n%s", tc.name, out)
		}
	}
	tagsOut := capture([]string{"tags"})
	if !strings.Contains(tagsOut, "shared") || !strings.Contains(tagsOut, "2") {
		t.Errorf("default tags should count custom and open tasks, got:\n%s", tagsOut)
	}

	openOut := capture([]string{"list", "--status", "open"})
	if !strings.Contains(openOut, openID) || strings.Contains(openOut, customID) {
		t.Errorf("--status open should include only OPEN tasks:\n%s", openOut)
	}
	allOut := capture([]string{"list", "--status", "*"})
	if !strings.Contains(allOut, openID) || !strings.Contains(allOut, customID) || !strings.Contains(allOut, closedID) {
		t.Errorf("--status * should include all tasks:\n%s", allOut)
	}

	statsOut := capture([]string{"stats"})
	for _, want := range []string{
		"Total tasks:  3",
		"Open:         1",
		"Closed:       1",
		"Other:        1",
		"Overdue:      0",
	} {
		if !strings.Contains(statsOut, want) {
			t.Errorf("stats missing %q, got:\n%s", want, statsOut)
		}
	}
}

// runCapture executes a CLI command and returns its stdout and error.
func runCapture(t *testing.T, root string, cfg *config.TigoConfig, args []string) (string, error) {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}
	stdout := os.Stdout
	os.Stdout = w
	runErr := Run(root, cfg, args)
	w.Close()
	os.Stdout = stdout
	var buf strings.Builder
	readBuf := make([]byte, 4096)
	for {
		n, err := r.Read(readBuf)
		if n > 0 {
			buf.Write(readBuf[:n])
		}
		if err != nil {
			break
		}
	}
	r.Close()
	return buf.String(), runErr
}

type testJSONEnvelope[T any] struct {
	Schema  string `json:"schema"`
	Command string `json:"command"`
	Data    T      `json:"data"`
}

// decodeJSONEnvelope asserts the versioned envelope and returns its data.
func decodeJSONEnvelope[T any](t *testing.T, out, command string) T {
	t.Helper()
	var env testJSONEnvelope[T]
	if err := json.Unmarshal([]byte(out), &env); err != nil {
		t.Fatalf("%s JSON invalid: %v\n%s", command, err, out)
	}
	if env.Schema != JSONSchema {
		t.Fatalf("%s schema = %q, want %q\n%s", command, env.Schema, JSONSchema, out)
	}
	if env.Command != command {
		t.Fatalf("%s envelope command = %q, want %q", command, env.Command, command)
	}
	return env.Data
}

// TestCmdJSONOutput verifies machine-readable output across commands.
func TestCmdJSONOutput(t *testing.T) {
	root, cfg := setupTest(t)

	createOut, err := runCapture(t, root, cfg, []string{"create", "JSON task", "--tags", "a,b", "--due", "2030-01-01", "--description", "Body", "--json"})
	if err != nil {
		t.Fatalf("create --json: %v", err)
	}
	created := decodeJSONEnvelope[jsonTask](t, createOut, "create")
	if created.ID == "" || created.Title != "JSON task" || created.Status != "OPEN" || created.Priority != 50 {
		t.Errorf("unexpected created object: %+v", created)
	}
	if len(created.Tags) != 2 || created.Tags[0] != "a" {
		t.Errorf("unexpected tags: %v", created.Tags)
	}
	if created.Due != "2030-01-01" || created.DueRFC3339 == "" {
		t.Errorf("unexpected due fields: %+v", created)
	}

	idOut, err := runCapture(t, root, cfg, []string{"create", "ID only", "--print-id"})
	if err != nil {
		t.Fatalf("create --print-id: %v", err)
	}
	idOnly := strings.TrimSpace(idOut)
	if !db.IsValidTaskID(idOnly) {
		t.Errorf("print-id output = %q, want valid ID", idOut)
	}
	if strings.Contains(idOut, "Created task") {
		t.Errorf("print-id output contains prose: %q", idOut)
	}

	listOut, err := runCapture(t, root, cfg, []string{"list", "--status", "*", "--format", "json"})
	if err != nil {
		t.Fatalf("list --format json: %v", err)
	}
	listed := decodeJSONEnvelope[[]jsonTask](t, listOut, "list")
	if len(listed) != 2 {
		t.Errorf("list JSON len = %d, want 2", len(listed))
	}

	showOut, err := runCapture(t, root, cfg, []string{"show", created.ID, "--json"})
	if err != nil {
		t.Fatalf("show --json: %v", err)
	}
	shown := decodeJSONEnvelope[jsonTask](t, showOut, "show")
	if shown.Description != "Body" || shown.ID != created.ID {
		t.Errorf("unexpected show object: %+v", shown)
	}

	statsOut, err := runCapture(t, root, cfg, []string{"stats", "--json"})
	if err != nil {
		t.Fatalf("stats --json: %v", err)
	}
	stats := decodeJSONEnvelope[jsonStats](t, statsOut, "stats")
	if stats.Total != 2 || stats.Open != 2 || stats.Closed != 0 {
		t.Errorf("unexpected stats: %+v", stats)
	}

	tagsOut, err := runCapture(t, root, cfg, []string{"tags", "--json"})
	if err != nil {
		t.Fatalf("tags --json: %v", err)
	}
	tags := decodeJSONEnvelope[[]jsonTagCount](t, tagsOut, "tags")
	if len(tags) != 2 {
		t.Errorf("tags JSON = %+v, want 2 entries", tags)
	}

	searchOut, err := runCapture(t, root, cfg, []string{"search", "JSON", "--json"})
	if err != nil {
		t.Fatalf("search --json: %v", err)
	}
	found := decodeJSONEnvelope[[]jsonTask](t, searchOut, "search")
	if len(found) != 1 || found[0].ID != created.ID {
		t.Errorf("search JSON = %+v", found)
	}

	closeOut, err := runCapture(t, root, cfg, []string{"close", created.ID, "--json"})
	if err != nil {
		t.Fatalf("close --json: %v", err)
	}
	closed := decodeJSONEnvelope[jsonResult](t, closeOut, "close")
	if !closed.OK || closed.Status != "CLOSED" {
		t.Errorf("close result = %+v", closed)
	}

	emptyOut, err := runCapture(t, root, cfg, []string{"search", "no-such-task", "--json"})
	if err != nil {
		t.Fatalf("search empty --json: %v", err)
	}
	empty := decodeJSONEnvelope[[]jsonTask](t, emptyOut, "search")
	if len(empty) != 0 {
		t.Errorf("empty JSON data = %+v, want empty array", empty)
	}

	if _, err := runCapture(t, root, cfg, []string{"list", "--format", "yaml"}); err == nil {
		t.Errorf("unsupported format should fail")
	}
}

// TestCmdHumanOutputUnchanged verifies JSON flags do not alter default output.
func TestCmdHumanOutputUnchanged(t *testing.T) {
	root, cfg := setupTest(t)
	if _, err := runCapture(t, root, cfg, []string{"create", "Human task"}); err != nil {
		t.Fatalf("create: %v", err)
	}
	out, err := runCapture(t, root, cfg, []string{"list"})
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if !strings.Contains(out, "Human task") || strings.HasPrefix(strings.TrimSpace(out), "[") {
		t.Errorf("human list output changed: %q", out)
	}
}

// TestCmdEditIncremental verifies incremental tag and description edits.
func TestCmdEditIncremental(t *testing.T) {
	root, cfg := setupTest(t)
	id := createTestTask(t, root, "Incremental", 50, []string{"bug", "frontend"})
	if err := Run(root, cfg, []string{"edit", id, "--description", "First paragraph."}); err != nil {
		t.Fatalf("set description: %v", err)
	}

	if err := Run(root, cfg, []string{"edit", id, "--add-tag", "urgent, BUG", "--add-tag", "ui"}); err != nil {
		t.Fatalf("add tags: %v", err)
	}
	parsed, err := task.Parse(id, filepath.Join(root, id, "TASK.md"))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	wantTags := []string{"bug", "frontend", "urgent", "ui"}
	if strings.Join(parsed.Tags, ",") != strings.Join(wantTags, ",") {
		t.Errorf("tags = %v, want %v", parsed.Tags, wantTags)
	}

	if err := Run(root, cfg, []string{"edit", id, "--remove-tag", "FRONTEND,missing"}); err != nil {
		t.Fatalf("remove tag: %v", err)
	}
	parsed, err = task.Parse(id, filepath.Join(root, id, "TASK.md"))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if strings.Join(parsed.Tags, ",") != "bug,urgent,ui" {
		t.Errorf("tags after remove = %v", parsed.Tags)
	}

	if err := Run(root, cfg, []string{"edit", id, "--append-description", "Second paragraph."}); err != nil {
		t.Fatalf("append description: %v", err)
	}
	parsed, err = task.Parse(id, filepath.Join(root, id, "TASK.md"))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if parsed.Description != "First paragraph.\n\nSecond paragraph." {
		t.Errorf("description = %q", parsed.Description)
	}

	descPath := filepath.Join(t.TempDir(), "desc.txt")
	if err := os.WriteFile(descPath, []byte("From file.\n"), 0644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	if err := Run(root, cfg, []string{"edit", id, "--description-file", descPath}); err != nil {
		t.Fatalf("description-file: %v", err)
	}
	parsed, err = task.Parse(id, filepath.Join(root, id, "TASK.md"))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if parsed.Description != "From file." {
		t.Errorf("description from file = %q", parsed.Description)
	}

	if err := Run(root, cfg, []string{"edit", id, "--append-description", "After file."}); err != nil {
		t.Fatalf("append after file: %v", err)
	}
	parsed, err = task.Parse(id, filepath.Join(root, id, "TASK.md"))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if parsed.Description != "From file.\n\nAfter file." {
		t.Errorf("description after append = %q", parsed.Description)
	}

	if err := Run(root, cfg, []string{"edit", id, "--tags", "only"}); err != nil {
		t.Fatalf("replace tags: %v", err)
	}
	parsed, err = task.Parse(id, filepath.Join(root, id, "TASK.md"))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if strings.Join(parsed.Tags, ",") != "only" {
		t.Errorf("replacement tags = %v", parsed.Tags)
	}
}

// writeManualTask creates a task directory with a specific ID and title.
func writeManualTask(t *testing.T, root, id, title string) {
	t.Helper()
	dir := filepath.Join(root, id)
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	content := fmt.Sprintf("# %s\n\n- STATUS: OPEN\n- PRIORITY: 50\n", title)
	if err := os.WriteFile(filepath.Join(dir, "TASK.md"), []byte(content), 0644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
}

// TestCmdSearchAndPartialIDs verifies search matches IDs and partial IDs resolve.
func TestCmdSearchAndPartialIDs(t *testing.T) {
	root, cfg := setupTest(t)
	idA := "20261217-082143"
	idB := "20261217-091500"
	writeManualTask(t, root, idA, "Alpha task")
	writeManualTask(t, root, idB, "Beta task")

	out, err := runCapture(t, root, cfg, []string{"search", idA, "--status", "*"})
	if err != nil {
		t.Fatalf("search full ID: %v", err)
	}
	if !strings.Contains(out, idA) || strings.Contains(out, idB) {
		t.Errorf("search full ID output = %q", out)
	}

	out, err = runCapture(t, root, cfg, []string{"search", "082143", "--status", "*"})
	if err != nil {
		t.Fatalf("search suffix: %v", err)
	}
	if !strings.Contains(out, idA) || strings.Contains(out, idB) {
		t.Errorf("search suffix output = %q", out)
	}

	out, err = runCapture(t, root, cfg, []string{"show", "082143"})
	if err != nil {
		t.Fatalf("show suffix: %v", err)
	}
	if !strings.Contains(out, "Alpha task") {
		t.Errorf("show suffix output = %q", out)
	}

	if _, err := runCapture(t, root, cfg, []string{"show", "20261217-0"}); err == nil {
		t.Fatalf("ambiguous prefix should fail")
	} else if !strings.Contains(err.Error(), "ambiguous") || !strings.Contains(err.Error(), idA) || !strings.Contains(err.Error(), idB) {
		t.Errorf("ambiguous error = %v", err)
	}

	if err := Run(root, cfg, []string{"edit", "082143", "--priority", "77"}); err != nil {
		t.Fatalf("edit suffix: %v", err)
	}
	parsed, err := task.Parse(idA, filepath.Join(root, idA, "TASK.md"))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if parsed.Priority != 77 {
		t.Errorf("priority = %d, want 77", parsed.Priority)
	}

	if err := Run(root, cfg, []string{"close", "20261217-09"}); err != nil {
		t.Fatalf("close unique prefix: %v", err)
	}
	parsed, err = task.Parse(idB, filepath.Join(root, idB, "TASK.md"))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if parsed.Status != "CLOSED" {
		t.Errorf("status = %q, want CLOSED", parsed.Status)
	}

	if err := Run(root, cfg, []string{"delete", "082143"}); err != nil {
		t.Fatalf("delete suffix: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, idA)); !os.IsNotExist(err) {
		t.Errorf("task %s should be deleted", idA)
	}
}

// TestDuplicateTagsNormalized verifies tags are deduplicated on input and counted once.
func TestDuplicateTagsNormalized(t *testing.T) {
	root, cfg := setupTest(t)

	// create --json
	createOut, err := runCapture(t, root, cfg, []string{"create", "Dup tags", "--tags", "dup,dup,Dup,other", "--json"})
	if err != nil {
		t.Fatalf("create --json: %v", err)
	}
	created := decodeJSONEnvelope[jsonTask](t, createOut, "create")
	if strings.Join(created.Tags, ",") != "dup,other" {
		t.Errorf("created tags = %v, want [dup other]", created.Tags)
	}

	// A second task with a case variant should count once for the same tag.
	if err := Run(root, cfg, []string{"create", "Second", "--tags", "DUP"}); err != nil {
		t.Fatalf("create second: %v", err)
	}

	tagsOut, err := runCapture(t, root, cfg, []string{"tags", "--status", "*", "--json"})
	if err != nil {
		t.Fatalf("tags --json: %v", err)
	}
	counts := decodeJSONEnvelope[[]jsonTagCount](t, tagsOut, "tags")
	if len(counts) != 2 {
		t.Fatalf("tag counts = %+v, want 2 unique tags", counts)
	}
	for _, c := range counts {
		switch strings.ToLower(c.Tag) {
		case "dup":
			if c.Count != 2 {
				t.Errorf("dup count = %d, want 2", c.Count)
			}
		case "other":
			if c.Count != 1 {
				t.Errorf("other count = %d, want 1", c.Count)
			}
		default:
			t.Errorf("unexpected tag %q", c.Tag)
		}
	}

	// edit --tags replacement deduplicates case-insensitively, preserving first spelling.
	if err := Run(root, cfg, []string{"edit", created.ID, "--tags", "Dup,dup,Other,OTHER"}); err != nil {
		t.Fatalf("edit --tags: %v", err)
	}
	parsed, err := task.Parse(created.ID, filepath.Join(root, created.ID, "TASK.md"))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if strings.Join(parsed.Tags, ",") != "Dup,Other" {
		t.Errorf("edited tags = %v, want [Dup Other]", parsed.Tags)
	}

	if err := Run(root, cfg, []string{"edit", created.ID, "--add-tag", "dup,dup,Other,new"}); err != nil {
		t.Fatalf("edit --add-tag: %v", err)
	}
	parsed, err = task.Parse(created.ID, filepath.Join(root, created.ID, "TASK.md"))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if strings.Join(parsed.Tags, ",") != "Dup,Other,new" {
		t.Errorf("tags after add = %v, want [Dup Other new]", parsed.Tags)
	}
}

// TestMalformedTaskDirsIgnored verifies non-ID task directories are not listed or counted.
func TestMalformedTaskDirsIgnored(t *testing.T) {
	root, cfg := setupTest(t)
	id := createTestTask(t, root, "Real task", 55, []string{"tag"})

	malformedDir := filepath.Join(root, id+"-copy")
	if err := os.MkdirAll(malformedDir, 0755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	data, err := os.ReadFile(filepath.Join(root, id, "TASK.md"))
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if err := os.WriteFile(filepath.Join(malformedDir, "TASK.md"), data, 0644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	listOut, err := runCapture(t, root, cfg, []string{"list", "--status", "*", "--json"})
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	listed := decodeJSONEnvelope[[]jsonTask](t, listOut, "list")
	if len(listed) != 1 || listed[0].ID != id {
		t.Errorf("list = %+v, want only real task", listed)
	}

	statsOut, err := runCapture(t, root, cfg, []string{"stats", "--json"})
	if err != nil {
		t.Fatalf("stats: %v", err)
	}
	stats := decodeJSONEnvelope[jsonStats](t, statsOut, "stats")
	if stats.Total != 1 {
		t.Errorf("stats total = %d, want 1", stats.Total)
	}

	tagsOut, err := runCapture(t, root, cfg, []string{"tags", "--status", "*", "--json"})
	if err != nil {
		t.Fatalf("tags: %v", err)
	}
	counts := decodeJSONEnvelope[[]jsonTagCount](t, tagsOut, "tags")
	if len(counts) != 1 || counts[0].Count != 1 {
		t.Errorf("tag counts = %+v, want one tag counted once", counts)
	}
}

// TestJSONEnvelopeAllCommands verifies every JSON command carries the
// versioned envelope with the right command name.
func TestJSONEnvelopeAllCommands(t *testing.T) {
	root, cfg := setupTest(t)

	createOut, err := runCapture(t, root, cfg, []string{"create", "Envelope", "--due", "2020-01-01", "--json"})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	created := decodeJSONEnvelope[jsonTask](t, createOut, "create")

	commands := []struct {
		command string
		args    []string
	}{
		{"list", []string{"list", "--status", "*", "--json"}},
		{"show", []string{"show", created.ID, "--json"}},
		{"edit", []string{"edit", created.ID, "--title", "Envelope edited", "--json"}},
		{"top", []string{"top", "5", "--json"}},
		{"next", []string{"next", "--json"}},
		{"overdue", []string{"overdue", "--json"}},
		{"search", []string{"search", "Envelope", "--json"}},
		{"open", []string{"open", created.ID, "--json"}},
		{"close", []string{"close", created.ID, "--json"}},
		{"stats", []string{"stats", "--json"}},
		{"tags", []string{"tags", "--json"}},
		{"delete", []string{"delete", created.ID, "--json"}},
	}
	for _, tc := range commands {
		out, err := runCapture(t, root, cfg, tc.args)
		if err != nil {
			t.Fatalf("%s: %v", tc.command, err)
		}
		var env testJSONEnvelope[json.RawMessage]
		if err := json.Unmarshal([]byte(out), &env); err != nil {
			t.Fatalf("%s invalid JSON: %v\n%s", tc.command, err, out)
		}
		if env.Schema != JSONSchema || env.Command != tc.command || len(env.Data) == 0 {
			t.Errorf("%s envelope = schema:%q command:%q data:%s", tc.command, env.Schema, env.Command, env.Data)
		}
	}

	// Errors return an error and write nothing to stdout.
	errOut, err := runCapture(t, root, cfg, []string{"show", "20200101-000000", "--json"})
	if err == nil {
		t.Fatal("show missing --json should fail")
	}
	if strings.TrimSpace(errOut) != "" {
		t.Errorf("failed command wrote to stdout: %q", errOut)
	}
}

func TestCmdDeleteRecoverableAndUndo(t *testing.T) {
	root, cfg := setupTest(t)
	id := createTestTask(t, root, "Trash me", 55, []string{"safe"})
	original, err := os.ReadFile(filepath.Join(root, id, "TASK.md"))
	if err != nil {
		t.Fatal(err)
	}
	if err := Run(root, cfg, []string{"delete", id}); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, id)); !os.IsNotExist(err) {
		t.Fatal("task still in root after recoverable delete")
	}
	entries, err := db.ListTrash(root)
	if err != nil || len(entries) != 1 || entries[0].ID != id {
		t.Fatalf("trash entries = %+v, %v", entries, err)
	}
	if err := Run(root, cfg, []string{"undo"}); err != nil {
		t.Fatalf("undo: %v", err)
	}
	restored, err := os.ReadFile(filepath.Join(root, id, "TASK.md"))
	if err != nil {
		t.Fatalf("restored task missing: %v", err)
	}
	if string(restored) != string(original) {
		t.Fatalf("restored content changed:\n%s\nwant:\n%s", restored, original)
	}
	if err := Run(root, cfg, []string{"undo"}); err == nil {
		t.Fatal("undo on empty trash should fail")
	}
}

func TestCmdDeletePermanentRequiresConfirmation(t *testing.T) {
	root, cfg := setupTest(t)
	id := createTestTask(t, root, "Permanent", 50, nil)
	if err := Run(root, cfg, []string{"delete", id, "--permanent"}); err == nil {
		t.Fatal("permanent delete without --yes should fail")
	}
	if _, err := os.Stat(filepath.Join(root, id, "TASK.md")); err != nil {
		t.Fatalf("task removed despite missing confirmation: %v", err)
	}
	if err := Run(root, cfg, []string{"delete", id, "--permanent", "--yes"}); err != nil {
		t.Fatalf("permanent delete: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, id)); !os.IsNotExist(err) {
		t.Fatal("task still exists after permanent delete")
	}
	if entries, err := db.ListTrash(root); err != nil || len(entries) != 0 {
		t.Fatalf("trash = %+v, %v; want empty", entries, err)
	}
}

func TestCmdUndoJSONEnvelope(t *testing.T) {
	root, cfg := setupTest(t)
	id := createTestTask(t, root, "Undo JSON", 50, nil)
	if err := Run(root, cfg, []string{"delete", id}); err != nil {
		t.Fatal(err)
	}
	out, err := runCapture(t, root, cfg, []string{"undo", "--json"})
	if err != nil {
		t.Fatalf("undo --json: %v", err)
	}
	result := decodeJSONEnvelope[jsonResult](t, out, "undo")
	if !result.OK || result.ID != id {
		t.Fatalf("undo result = %+v", result)
	}
}
