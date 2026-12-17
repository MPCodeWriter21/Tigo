package db

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/MPCodeWriter21/Tigo/pkg/logs"
	"github.com/MPCodeWriter21/Tigo/pkg/task"
)

func TestResolveRoot_ReturnsNonEmpty(t *testing.T) {
	root := ResolveRoot()
	if root == "" {
		t.Fatal("ResolveRoot() returned empty string")
	}
	// Should be an absolute path
	if !filepath.IsAbs(root) {
		t.Errorf("ResolveRoot() = %q; want absolute path", root)
	}
}

func TestResolveRoot_WithLocalTigoDir(t *testing.T) {
	tempDir := t.TempDir()
	origCwd, _ := os.Getwd()
	defer os.Chdir(origCwd)
	os.Chdir(tempDir)

	// Create a .tigo directory
	tigoDir := filepath.Join(tempDir, ".tigo")
	os.MkdirAll(tigoDir, 0755)

	root := ResolveRoot()
	if root != tigoDir {
		t.Errorf("ResolveRoot() = %q; want %q", root, tigoDir)
	}
}

func TestInit(t *testing.T) {
	tempDir := t.TempDir()
	root := filepath.Join(tempDir, ".tigo")

	err := Init(root)
	if err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	info, err := os.Stat(root)
	if err != nil {
		t.Fatalf("Stat after Init failed: %v", err)
	}
	if !info.IsDir() {
		t.Fatal("Init did not create a directory")
	}
}

func TestInit_Existing(t *testing.T) {
	tempDir := t.TempDir()
	root := filepath.Join(tempDir, ".tigo")

	os.MkdirAll(root, 0755)
	err := Init(root)
	if err != nil {
		t.Fatalf("Init on existing dir failed: %v", err)
	}
}

func TestGenerateID_Format(t *testing.T) {
	id := GenerateID()
	matched, err := regexp.MatchString(`^[0-9]{8}-[0-9]{6}$`, id)
	if err != nil {
		t.Fatalf("regexp error: %v", err)
	}
	if !matched {
		t.Errorf("GenerateID() = %q, want format YYYYMMDD-HHmmss", id)
	}
}

func TestCreateNewTask(t *testing.T) {
	tempDir := t.TempDir()
	root := filepath.Join(tempDir, ".tigo")
	Init(root)

	id, err := CreateNewTask(root, "Test Task", 75, []string{"test", "unit"}, "2026-12-31", "A test description.")
	if err != nil {
		t.Fatalf("CreateNewTask failed: %v", err)
	}

	if id == "" {
		t.Fatal("CreateNewTask returned empty ID")
	}

	matched, _ := regexp.MatchString(`^[0-9]{8}-[0-9]{6}$`, id)
	if !matched {
		t.Errorf("CreateNewTask returned invalid ID format: %q", id)
	}

	taskDir := filepath.Join(root, id)
	info, err := os.Stat(taskDir)
	if err != nil {
		t.Fatalf("task directory not created: %v", err)
	}
	if !info.IsDir() {
		t.Fatal("task path is not a directory")
	}

	taskFile := filepath.Join(taskDir, "TASK.md")
	if _, err := os.Stat(taskFile); os.IsNotExist(err) {
		t.Fatal("TASK.md not created in task directory")
	}
}

func TestCreateNewTask_FileContent(t *testing.T) {
	tempDir := t.TempDir()
	root := filepath.Join(tempDir, ".tigo")
	Init(root)

	id, err := CreateNewTask(root, "Content Test", 50, []string{"check"}, "", "Some content.")
	if err != nil {
		t.Fatalf("CreateNewTask failed: %v", err)
	}

	taskFile := filepath.Join(root, id, "TASK.md")
	data, err := os.ReadFile(taskFile)
	if err != nil {
		t.Fatalf("ReadFile failed: %v", err)
	}

	content := string(data)
	if !strings.Contains(content, "# Content Test") {
		t.Errorf("TASK.md missing title, got:\n%s", content)
	}
	if !strings.Contains(content, "- STATUS: OPEN") {
		t.Errorf("TASK.md missing status, got:\n%s", content)
	}
	if !strings.Contains(content, "- PRIORITY: 50") {
		t.Errorf("TASK.md missing priority, got:\n%s", content)
	}
	if !strings.Contains(content, "- TAGS: check") {
		t.Errorf("TASK.md missing tags, got:\n%s", content)
	}
	if !strings.Contains(content, "Some content.") {
		t.Errorf("TASK.md missing description, got:\n%s", content)
	}
}

func TestCreateNewTask_NoOptionalFields(t *testing.T) {
	tempDir := t.TempDir()
	root := filepath.Join(tempDir, ".tigo")
	Init(root)

	id, err := CreateNewTask(root, "Minimal", 50, nil, "", "")
	if err != nil {
		t.Fatalf("CreateNewTask failed: %v", err)
	}

	taskFile := filepath.Join(root, id, "TASK.md")
	data, err := os.ReadFile(taskFile)
	if err != nil {
		t.Fatalf("ReadFile failed: %v", err)
	}

	content := string(data)
	if strings.Contains(content, "- TAGS:") {
		t.Errorf("TASK.md should not contain TAGS for nil tags, got:\n%s", content)
	}
	if strings.Contains(content, "- DUE:") {
		t.Errorf("TASK.md should not contain DUE for empty dueDate, got:\n%s", content)
	}
}

func TestDiscoverTasks(t *testing.T) {
	tempDir := t.TempDir()
	root := filepath.Join(tempDir, ".tigo")
	Init(root)

	ids := make([]string, 3)
	for i := range 3 {
		id, err := CreateNewTask(root, "Task", 50, nil, "", "")
		if err != nil {
			t.Fatalf("CreateNewTask failed: %v", err)
		}
		ids[i] = id
	}

	found, err := DiscoverTasks(root)
	if err != nil {
		t.Fatalf("DiscoverTasks failed: %v", err)
	}

	if len(found) != 3 {
		t.Fatalf("expected 3 tasks, got %d: %v", len(found), found)
	}

	for _, id := range ids {
		present := slices.Contains(found, id)
		if !present {
			t.Errorf("task %q not found in DiscoverTasks result", id)
		}
	}
}

func TestDiscoverTasks_SkipsDirsWithoutTASKMD(t *testing.T) {
	tempDir := t.TempDir()
	root := filepath.Join(tempDir, ".tigo")
	Init(root)

	CreateNewTask(root, "Real Task", 50, nil, "", "")
	os.MkdirAll(filepath.Join(root, "20261234-567890"), 0755)

	found, err := DiscoverTasks(root)
	if err != nil {
		t.Fatalf("DiscoverTasks failed: %v", err)
	}

	if len(found) != 1 {
		t.Errorf("expected 1 task (skip dir without TASK.md), got %d: %v", len(found), found)
	}
}

func TestDiscoverTasks_NonExistentDir(t *testing.T) {
	_, err := DiscoverTasks(filepath.Join(t.TempDir(), "nonexistent"))
	if err == nil {
		t.Fatal("expected error for non-existent directory")
	}
}

func TestDeleteTask(t *testing.T) {
	tempDir := t.TempDir()
	root := filepath.Join(tempDir, ".tigo")
	Init(root)

	id, _ := CreateNewTask(root, "To Delete", 50, nil, "", "")
	taskDir := filepath.Join(root, id)

	if _, err := os.Stat(taskDir); os.IsNotExist(err) {
		t.Fatal("task directory should exist before deletion")
	}

	err := DeleteTask(root, id)
	if err != nil {
		t.Fatalf("DeleteTask failed: %v", err)
	}

	if _, err := os.Stat(taskDir); !os.IsNotExist(err) {
		t.Fatal("task directory should not exist after deletion")
	}
}

func TestDeleteTask_NonExistent(t *testing.T) {
	err := DeleteTask(t.TempDir(), "20260101-000000")
	if err == nil {
		t.Fatal("expected error when deleting non-existent task")
	}
}

func TestToggleStatus_OpenToClosed(t *testing.T) {
	tempDir := t.TempDir()
	root := filepath.Join(tempDir, ".tigo")
	Init(root)

	id, _ := CreateNewTask(root, "Toggle Test", 50, nil, "", "")
	taskFile := filepath.Join(root, id, "TASK.md")

	parsed, err := task.Parse(id, taskFile)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	if parsed.Status != "OPEN" {
		t.Fatalf("expected initial status OPEN, got %s", parsed.Status)
	}

	newStatus, err := ToggleStatus(root, parsed)
	if err != nil {
		t.Fatalf("ToggleStatus failed: %v", err)
	}

	if newStatus != "CLOSED" {
		t.Errorf("expected CLOSED, got %s", newStatus)
	}
	if parsed.Status != "CLOSED" {
		t.Errorf("parsed.Status should be CLOSED, got %s", parsed.Status)
	}

	reparsed, err := task.Parse(id, taskFile)
	if err != nil {
		t.Fatalf("Re-parse failed: %v", err)
	}
	if reparsed.Status != "CLOSED" {
		t.Errorf("on-disk status should be CLOSED, got %s", reparsed.Status)
	}
}

func TestToggleStatus_ClosedToOpen(t *testing.T) {
	tempDir := t.TempDir()
	root := filepath.Join(tempDir, ".tigo")
	Init(root)

	id, _ := CreateNewTask(root, "Toggle Back", 50, nil, "", "")
	taskFile := filepath.Join(root, id, "TASK.md")

	parsed, _ := task.Parse(id, taskFile)
	parsed.Status = "CLOSED"
	task.Serialize(parsed, taskFile)

	parsed2, _ := task.Parse(id, taskFile)
	if parsed2.Status != "CLOSED" {
		t.Fatalf("expected status CLOSED before toggle, got %s", parsed2.Status)
	}

	newStatus, err := ToggleStatus(root, parsed2)
	if err != nil {
		t.Fatalf("ToggleStatus failed: %v", err)
	}

	if newStatus != "OPEN" {
		t.Errorf("expected OPEN, got %s", newStatus)
	}
}

func TestToggleStatus_CustomStatus(t *testing.T) {
	tempDir := t.TempDir()
	root := filepath.Join(tempDir, ".tigo")
	Init(root)

	id, _ := CreateNewTask(root, "Custom Status", 50, nil, "", "")
	taskFile := filepath.Join(root, id, "TASK.md")

	parsed, _ := task.Parse(id, taskFile)
	parsed.Status = "WIP"
	task.Serialize(parsed, taskFile)

	parsed2, _ := task.Parse(id, taskFile)
	newStatus, err := ToggleStatus(root, parsed2)
	if err != nil {
		t.Fatalf("ToggleStatus from custom status failed: %v", err)
	}
	if newStatus != "CLOSED" {
		t.Errorf("status = %q, want CLOSED", newStatus)
	}
}

func TestSetStatus_FromCustomStatus(t *testing.T) {
	tempDir := t.TempDir()
	root := filepath.Join(tempDir, ".tigo")
	Init(root)

	id, _ := CreateNewTask(root, "Custom Status", 50, nil, "", "")
	taskFile := filepath.Join(root, id, "TASK.md")

	parsed, _ := task.Parse(id, taskFile)
	parsed.Status = "IN_PROGRESS"
	task.Serialize(parsed, taskFile)

	parsed2, _ := task.Parse(id, taskFile)
	if _, err := SetStatus(root, parsed2, "CLOSED"); err != nil {
		t.Fatalf("SetStatus CLOSED: %v", err)
	}
	got, _ := task.Parse(id, taskFile)
	if got.Status != "CLOSED" {
		t.Errorf("status = %q, want CLOSED", got.Status)
	}
	if _, err := SetStatus(root, got, "OPEN"); err != nil {
		t.Fatalf("SetStatus OPEN: %v", err)
	}
	got, _ = task.Parse(id, taskFile)
	if got.Status != "OPEN" {
		t.Errorf("status = %q, want OPEN", got.Status)
	}
}

func TestCreateAndDiscoverRoundTrip(t *testing.T) {
	tempDir := t.TempDir()
	root := filepath.Join(tempDir, ".tigo")
	Init(root)

	titles := []string{"First", "Second", "Third"}
	created := make(map[string]string)

	for _, title := range titles {
		id, err := CreateNewTask(root, title, 50, nil, "", "")
		if err != nil {
			t.Fatalf("CreateNewTask(%q) failed: %v", title, err)
		}
		created[id] = title
	}

	found, err := DiscoverTasks(root)
	if err != nil {
		t.Fatalf("DiscoverTasks failed: %v", err)
	}

	if len(found) != len(titles) {
		t.Fatalf("expected %d tasks, got %d", len(titles), len(found))
	}

	for _, id := range found {
		title, ok := created[id]
		if !ok {
			t.Errorf("unexpected task ID %q in discovery", id)
			continue
		}
		parsed, err := task.Parse(id, filepath.Join(root, id, "TASK.md"))
		if err != nil {
			t.Errorf("Parse(%q) failed: %v", id, err)
			continue
		}
		if parsed.Title != title {
			t.Errorf("task %q: expected title %q, got %q", id, title, parsed.Title)
		}
	}
}

func TestCreateNewTask_FiresLog(t *testing.T) {
	logs.Clear()
	tempDir := t.TempDir()
	root := filepath.Join(tempDir, ".tigo")
	Init(root)

	id, err := CreateNewTask(root, "Log Test", 50, nil, "", "")
	if err != nil {
		t.Fatalf("CreateNewTask failed: %v", err)
	}

	entries := logs.Entries()
	found := false
	for _, e := range entries {
		if strings.Contains(e.Message, id) && strings.Contains(e.Message, "Log Test") {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected log entry containing task ID and title after CreateNewTask")
	}
}

func TestDeleteTask_FiresLog(t *testing.T) {
	logs.Clear()
	tempDir := t.TempDir()
	root := filepath.Join(tempDir, ".tigo")
	Init(root)

	id, _ := CreateNewTask(root, "Log Delete", 50, nil, "", "")
	logs.Clear()

	DeleteTask(root, id)

	entries := logs.Entries()
	found := false
	for _, e := range entries {
		if strings.Contains(e.Message, id) {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected log entry containing task ID after DeleteTask")
	}
}

func TestToggleStatus_FiresLog(t *testing.T) {
	logs.Clear()
	tempDir := t.TempDir()
	root := filepath.Join(tempDir, ".tigo")
	Init(root)

	id, _ := CreateNewTask(root, "Log Toggle", 50, nil, "", "")
	parsed, _ := task.Parse(id, filepath.Join(root, id, "TASK.md"))
	logs.Clear()

	ToggleStatus(root, parsed)

	entries := logs.Entries()
	found := false
	for _, e := range entries {
		if strings.Contains(e.Message, id) && strings.Contains(e.Message, "CLOSED") {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected log entry containing task ID and new status after ToggleStatus")
	}
}

func TestResolveDefaultRoot(t *testing.T) {
	root, err := ResolveDefaultRoot()
	if err != nil {
		t.Fatalf("ResolveDefaultRoot failed: %v", err)
	}
	if root == "" {
		t.Fatal("ResolveDefaultRoot returned empty string")
	}
	if !filepath.IsAbs(root) {
		t.Errorf("ResolveDefaultRoot = %q; want absolute path", root)
	}
	if !strings.HasSuffix(root, filepath.Join(".local", "share", "tigo")) {
		t.Errorf("ResolveDefaultRoot = %q; want suffix .local/share/tigo", root)
	}
}

func TestResolveRoot_FallbackToDefaultRoot(t *testing.T) {
	tempDir := t.TempDir()
	origCwd, _ := os.Getwd()
	defer os.Chdir(origCwd)
	os.Chdir(tempDir)

	root := ResolveRoot()
	expected, _ := ResolveDefaultRoot()
	if root != expected {
		t.Errorf("ResolveRoot() = %q; want default root %q", root, expected)
	}
}

func TestInit_DefaultRoot(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	root, err := ResolveDefaultRoot()
	if err != nil {
		t.Skip("ResolveDefaultRoot failed:", err)
	}
	if !strings.HasPrefix(root, home) {
		t.Fatalf("Resolved default root must be in mock home directory. Home: %q Root: %q", home, root)
	}
	os.RemoveAll(root)
	t.Cleanup(func() { os.RemoveAll(root) })

	err = Init(root)
	if err != nil {
		t.Fatalf("Init with default root failed: %v", err)
	}

	info, err := os.Stat(root)
	if err != nil {
		t.Fatalf("Stat after Init failed: %v", err)
	}
	if !info.IsDir() {
		t.Fatal("Init did not create a directory")
	}
}

func TestToggleStatus_SerializeFailure(t *testing.T) {
	tempDir := t.TempDir()
	root := filepath.Join(tempDir, ".tigo")
	Init(root)

	id, err := CreateNewTask(root, "Serialize Fail", 50, nil, "", "")
	if err != nil {
		t.Fatalf("CreateNewTask failed: %v", err)
	}

	taskFile := filepath.Join(root, id, "TASK.md")
	os.Chmod(taskFile, 0444)
	// Restore permissions so temp dir cleanup works
	defer os.Chmod(taskFile, 0644)

	parsed, err := task.Parse(id, taskFile)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	_, err = ToggleStatus(root, parsed)
	if err == nil {
		t.Fatal("expected error when TASK.md is read-only")
	}
}

func TestDeleteTask_InvalidID(t *testing.T) {
	tempDir := t.TempDir()
	root := filepath.Join(tempDir, ".tigo")
	Init(root)

	victim := filepath.Join(tempDir, "victim")
	os.MkdirAll(victim, 0755)
	os.WriteFile(filepath.Join(victim, "keep.txt"), []byte("keep"), 0644)

	for _, id := range []string{".", "..", "../victim", victim} {
		if err := DeleteTask(root, id); err == nil {
			t.Errorf("DeleteTask(%q) should fail", id)
		}
	}
	if _, err := os.Stat(filepath.Join(victim, "keep.txt")); err != nil {
		t.Errorf("victim should remain: %v", err)
	}
}

func TestCreateNewTask_ConcurrentUnique(t *testing.T) {
	tempDir := t.TempDir()
	root := filepath.Join(tempDir, ".tigo")
	Init(root)

	const n = 24
	ids := make(chan string, n)
	errs := make(chan error, n)
	for i := 0; i < n; i++ {
		go func(i int) {
			id, err := CreateNewTask(root, fmt.Sprintf("Task %d", i), 50, nil, "", "")
			if err != nil {
				errs <- err
				return
			}
			ids <- id
		}(i)
	}

	seen := make(map[string]bool, n)
	for i := 0; i < n; i++ {
		select {
		case err := <-errs:
			t.Fatalf("CreateNewTask: %v", err)
		case id := <-ids:
			if seen[id] {
				t.Fatalf("duplicate task ID %q", id)
			}
			seen[id] = true
		}
	}

	dirs, err := os.ReadDir(root)
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	if len(dirs) != n {
		t.Errorf("got %d task directories, want %d", len(dirs), n)
	}
	for id := range seen {
		if _, err := task.Parse(id, filepath.Join(root, id, "TASK.md")); err != nil {
			t.Errorf("task %s missing or invalid: %v", id, err)
		}
	}
}

func TestCreateNewTask_CollisionAdvancesID(t *testing.T) {
	tempDir := t.TempDir()
	root := filepath.Join(tempDir, ".tigo")
	Init(root)

	// Reserve the current timestamp ID so the next create must advance past it.
	reserved := GenerateID()
	if err := os.Mkdir(filepath.Join(root, reserved), 0755); err != nil {
		t.Fatalf("Mkdir reserved: %v", err)
	}

	id, err := CreateNewTask(root, "After collision", 50, nil, "", "")
	if err != nil {
		t.Fatalf("CreateNewTask: %v", err)
	}
	if id == reserved {
		t.Fatalf("CreateNewTask reused reserved ID %q", id)
	}
	if _, err := os.Stat(filepath.Join(root, id, "TASK.md")); err != nil {
		t.Errorf("new task not created: %v", err)
	}
}

func TestCreateNewTask_CleansUpOnSerializeFailure(t *testing.T) {
	tempDir := t.TempDir()
	root := filepath.Join(tempDir, ".tigo")
	Init(root)

	if _, err := CreateNewTask(root, "", 50, nil, "", ""); err == nil {
		t.Fatal("expected error for empty title")
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	if len(entries) != 0 {
		t.Errorf("failed create left %d entries behind", len(entries))
	}
}

func TestResolveRoot_WalksUpFromSubdirectory(t *testing.T) {
	base := t.TempDir()
	repo := filepath.Join(base, "repo")
	sub := filepath.Join(repo, "a", "b")
	if err := os.MkdirAll(filepath.Join(repo, ".tigo"), 0755); err != nil {
		t.Fatalf("MkdirAll .tigo: %v", err)
	}
	if err := os.MkdirAll(sub, 0755); err != nil {
		t.Fatalf("MkdirAll sub: %v", err)
	}
	origCwd, _ := os.Getwd()
	defer os.Chdir(origCwd)
	if err := os.Chdir(sub); err != nil {
		t.Fatalf("Chdir: %v", err)
	}
	want := filepath.Join(repo, ".tigo")
	if got := ResolveRoot(); got != want {
		t.Errorf("ResolveRoot() = %q, want %q", got, want)
	}
}

func TestResolveExplicitRoot(t *testing.T) {
	base := t.TempDir()
	repo := filepath.Join(base, "repo")
	store := filepath.Join(repo, ".tigo")
	if err := os.MkdirAll(store, 0755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	id, err := CreateNewTask(store, "Task", 50, nil, "", "")
	if err != nil {
		t.Fatalf("CreateNewTask: %v", err)
	}

	got, err := ResolveExplicitRoot(repo)
	if err != nil || got != store {
		t.Errorf("ResolveExplicitRoot(repo) = %q, %v; want %q", got, err, store)
	}
	got, err = ResolveExplicitRoot(store)
	if err != nil || got != store {
		t.Errorf("ResolveExplicitRoot(store) = %q, %v; want %q", got, err, store)
	}
	if _, err := os.Stat(filepath.Join(store, id, "TASK.md")); err != nil {
		t.Errorf("task file missing: %v", err)
	}

	empty := t.TempDir()
	if _, err := ResolveExplicitRoot(empty); err == nil {
		t.Errorf("ResolveExplicitRoot(empty dir) should fail")
	}

	file := filepath.Join(base, "file.txt")
	if err := os.WriteFile(file, []byte("x"), 0644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	if _, err := ResolveExplicitRoot(file); err == nil {
		t.Errorf("ResolveExplicitRoot(file) should fail")
	}
}

func TestDiscoverTasks_IgnoresMalformedTaskDirectories(t *testing.T) {
	root := filepath.Join(t.TempDir(), ".tigo")
	if err := Init(root); err != nil {
		t.Fatalf("Init: %v", err)
	}
	id, err := CreateNewTask(root, "Real task", 50, nil, "", "")
	if err != nil {
		t.Fatalf("CreateNewTask: %v", err)
	}

	// Simulate a copied or renamed task directory.
	malformed := filepath.Join(root, id+"-copy")
	if err := os.MkdirAll(malformed, 0755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	data, err := os.ReadFile(filepath.Join(root, id, "TASK.md"))
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if err := os.WriteFile(filepath.Join(malformed, "TASK.md"), data, 0644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	found, err := DiscoverTasks(root)
	if err != nil {
		t.Fatalf("DiscoverTasks: %v", err)
	}
	if len(found) != 1 || found[0] != id {
		t.Errorf("DiscoverTasks = %v, want [%s]", found, id)
	}
}
