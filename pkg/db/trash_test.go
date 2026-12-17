package db

import (
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/MPCodeWriter21/Tigo/pkg/task"
)

func TestTrashTaskAndRestore(t *testing.T) {
	root := t.TempDir()
	if err := Init(root); err != nil {
		t.Fatal(err)
	}
	id, err := CreateNewTask(root, "Recoverable", 60, []string{"safe"}, "2030-01-01", "body")
	if err != nil {
		t.Fatal(err)
	}
	extra := filepath.Join(root, id, "notes.txt")
	if err := os.WriteFile(extra, []byte("keep me"), 0644); err != nil {
		t.Fatal(err)
	}
	original, err := os.ReadFile(filepath.Join(root, id, "TASK.md"))
	if err != nil {
		t.Fatal(err)
	}

	entry, err := TrashTask(root, id)
	if err != nil {
		t.Fatalf("TrashTask: %v", err)
	}
	if entry.ID != id || entry.Title != "Recoverable" || entry.Entry == "" {
		t.Fatalf("unexpected trash entry: %+v", entry)
	}
	if _, err := os.Stat(filepath.Join(root, id)); !os.IsNotExist(err) {
		t.Fatalf("task directory still in root after trash: %v", err)
	}
	trashFile := filepath.Join(TrashDir(root), entry.Entry, "TASK.md")
	if _, err := os.Stat(trashFile); err != nil {
		t.Fatalf("trash copy missing: %v", err)
	}
	if _, err := os.Stat(filepath.Join(TrashDir(root), entry.Entry, "notes.txt")); err != nil {
		t.Fatalf("extra file not preserved in trash: %v", err)
	}

	restored, err := RestoreTask(root, "")
	if err != nil {
		t.Fatalf("RestoreTask: %v", err)
	}
	if restored.ID != id || restored.Entry != entry.Entry {
		t.Fatalf("restored = %+v, want %+v", restored, entry)
	}
	after, err := os.ReadFile(filepath.Join(root, id, "TASK.md"))
	if err != nil {
		t.Fatalf("restored TASK.md: %v", err)
	}
	if string(after) != string(original) {
		t.Fatalf("restored TASK.md changed:\n%s\nwant:\n%s", after, original)
	}
	if data, err := os.ReadFile(extra); err != nil || string(data) != "keep me" {
		t.Fatalf("extra file not restored: %q, %v", data, err)
	}
	if entries, err := ListTrash(root); err != nil || len(entries) != 0 {
		t.Fatalf("trash not empty after restore: %+v, %v", entries, err)
	}
}

func TestRestoreTaskConflict(t *testing.T) {
	root := t.TempDir()
	if err := Init(root); err != nil {
		t.Fatal(err)
	}
	id, err := CreateNewTask(root, "Conflict", 50, nil, "", "")
	if err != nil {
		t.Fatal(err)
	}
	entry, err := TrashTask(root, id)
	if err != nil {
		t.Fatal(err)
	}
	// Recreate the original directory to force a restore conflict.
	if err := os.MkdirAll(filepath.Join(root, id), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, id, "TASK.md"), []byte("# New occupant\n\n- STATUS: OPEN\n- PRIORITY: 1\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := RestoreTask(root, entry.ID); err == nil {
		t.Fatal("RestoreTask succeeded despite target conflict")
	}
	// Trash copy must remain intact after failed restore.
	if _, err := os.Stat(filepath.Join(TrashDir(root), entry.Entry, "TASK.md")); err != nil {
		t.Fatalf("trash entry damaged after conflict: %v", err)
	}
	// Removing the conflicting directory allows restore.
	if err := os.RemoveAll(filepath.Join(root, id)); err != nil {
		t.Fatal(err)
	}
	if _, err := RestoreTask(root, entry.ID); err != nil {
		t.Fatalf("RestoreTask after conflict removed: %v", err)
	}
	parsed, err := task.Parse(id, filepath.Join(root, id, "TASK.md"))
	if err != nil || parsed.Title != "Conflict" {
		t.Fatalf("restored task = %+v, %v; want title Conflict", parsed, err)
	}
}

func TestPermanentDeleteSkipsTrash(t *testing.T) {
	root := t.TempDir()
	id, err := CreateNewTask(root, "Gone", 50, nil, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if err := DeleteTask(root, id); err != nil {
		t.Fatalf("DeleteTask: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, id)); !os.IsNotExist(err) {
		t.Fatal("task directory still exists after permanent delete")
	}
	entries, err := ListTrash(root)
	if err != nil || len(entries) != 0 {
		t.Fatalf("permanent delete left trash entries: %+v, %v", entries, err)
	}
}

func TestConcurrentRestoreOnlyOneWins(t *testing.T) {
	root := t.TempDir()
	id, err := CreateNewTask(root, "Race", 50, nil, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := TrashTask(root, id); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	results := make(chan error, 4)
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := RestoreTask(root, "")
			results <- err
		}()
	}
	wg.Wait()
	close(results)
	success := 0
	for err := range results {
		if err == nil {
			success++
		}
	}
	if success != 1 {
		t.Fatalf("successful restores = %d, want 1", success)
	}
	if _, err := os.Stat(filepath.Join(root, id, "TASK.md")); err != nil {
		t.Fatalf("restored task missing after race: %v", err)
	}
}

func TestConcurrentTrashOnlyOneWins(t *testing.T) {
	root := t.TempDir()
	id, err := CreateNewTask(root, "Race delete", 50, nil, "", "")
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	results := make(chan error, 4)
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := TrashTask(root, id)
			results <- err
		}()
	}
	wg.Wait()
	close(results)
	success := 0
	for err := range results {
		if err == nil {
			success++
		}
	}
	if success != 1 {
		t.Fatalf("successful trashes = %d, want 1", success)
	}
	entries, err := ListTrash(root)
	if err != nil || len(entries) != 1 {
		t.Fatalf("trash entries = %+v, %v; want 1", entries, err)
	}
}
