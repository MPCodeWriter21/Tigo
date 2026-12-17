package db

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/MPCodeWriter21/Tigo/pkg/logs"
	"github.com/MPCodeWriter21/Tigo/pkg/task"
)

// TrashEntry describes one recoverable deletion.
type TrashEntry struct {
	ID        string    `json:"id"`
	Entry     string    `json:"entry"`
	Title     string    `json:"title,omitempty"`
	DeletedAt time.Time `json:"deleted_at"`
}

// TrashDir returns the project-local trash directory for root.
func TrashDir(root string) string {
	return filepath.Join(root, ".trash")
}

func trashMetadataPath(root, entry string) string {
	return filepath.Join(TrashDir(root), entry+".json")
}

func trashEntryPath(root, entry string) string {
	return filepath.Join(TrashDir(root), entry)
}

func acquireLockFile(path string) (func(), error) {
	deadline := time.Now().Add(10 * time.Second)
	for {
		f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
		if err == nil {
			f.Close()
			return func() { _ = os.Remove(path) }, nil
		}
		if !os.IsExist(err) {
			return nil, err
		}
		if time.Now().After(deadline) {
			return nil, fmt.Errorf("timed out waiting for lock %s", path)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func withTrashLock(root string, fn func() error) error {
	if err := os.MkdirAll(TrashDir(root), 0755); err != nil {
		return err
	}
	unlock, err := acquireLockFile(filepath.Join(TrashDir(root), ".lock"))
	if err != nil {
		return err
	}
	defer unlock()
	return fn()
}

// TrashTask moves a task directory into the project-local trash and records
// enough metadata to restore it later.
func TrashTask(root, id string) (*TrashEntry, error) {
	if !IsValidTaskID(id) {
		return nil, fmt.Errorf("invalid task ID %q", id)
	}
	taskDir := filepath.Join(root, id)
	taskMD := filepath.Join(taskDir, "TASK.md")
	if _, err := os.Stat(taskMD); os.IsNotExist(err) {
		return nil, fmt.Errorf("task with ID %s does not exist", id)
	}

	unlockTask, err := LockTask(root, id)
	if err != nil {
		return nil, err
	}
	defer unlockTask()

	title := ""
	if parsed, err := task.Parse(id, taskMD); err == nil {
		title = parsed.Title
	}

	var entry *TrashEntry
	err = withTrashLock(root, func() error {
		now := time.Now().UTC()
		entryName := fmt.Sprintf("%s-%d", id, now.UnixNano())
		trashPath := trashEntryPath(root, entryName)
		for i := 0; i < 100; i++ {
			if _, err := os.Stat(trashPath); os.IsNotExist(err) {
				break
			}
			entryName = fmt.Sprintf("%s-%d-%d", id, now.UnixNano(), i)
			trashPath = trashEntryPath(root, entryName)
		}
		resolved, err := filepath.Abs(trashPath)
		if err != nil {
			return err
		}
		absTaskDir, err := filepath.Abs(taskDir)
		if err != nil {
			return err
		}
		if err := os.Rename(absTaskDir, resolved); err != nil {
			return fmt.Errorf("move task %s to trash: %w", id, err)
		}
		// The task lock file moved with the directory; remove it from trash.
		_ = os.Remove(filepath.Join(resolved, ".task.lock"))

		entry = &TrashEntry{
			ID:        id,
			Entry:     entryName,
			Title:     title,
			DeletedAt: now,
		}
		data, err := json.MarshalIndent(entry, "", "  ")
		if err != nil {
			_ = os.Rename(resolved, absTaskDir)
			return err
		}
		tmp, err := os.CreateTemp(TrashDir(root), ".entry-*.tmp")
		if err != nil {
			_ = os.Rename(resolved, absTaskDir)
			return err
		}
		tmpName := tmp.Name()
		defer os.Remove(tmpName)
		if _, err := tmp.Write(data); err != nil {
			tmp.Close()
			_ = os.Rename(resolved, absTaskDir)
			return err
		}
		if err := tmp.Close(); err != nil {
			_ = os.Rename(resolved, absTaskDir)
			return err
		}
		if err := os.Rename(tmpName, trashMetadataPath(root, entryName)); err != nil {
			_ = os.Rename(resolved, absTaskDir)
			return err
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	logs.Append(logs.LevelInfo, "\x1b[31mDeleted\x1b[39m task \x1b[34m%s\x1b[39m (moved to trash \x1b[33m%s\x1b[39m)", id, entry.Entry)
	return entry, nil
}

func listTrashUnlocked(root string) ([]TrashEntry, error) {
	dir := TrashDir(root)
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var out []TrashEntry
	for _, de := range entries {
		if de.IsDir() || filepath.Ext(de.Name()) != ".json" {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, de.Name()))
		if err != nil {
			continue
		}
		var entry TrashEntry
		if err := json.Unmarshal(data, &entry); err != nil || entry.ID == "" || entry.Entry == "" {
			continue
		}
		if info, err := os.Stat(trashEntryPath(root, entry.Entry)); err != nil || !info.IsDir() {
			continue
		}
		out = append(out, entry)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].DeletedAt.Equal(out[j].DeletedAt) {
			return out[i].Entry > out[j].Entry
		}
		return out[i].DeletedAt.After(out[j].DeletedAt)
	})
	return out, nil
}

// ListTrash returns trashed tasks, most recently deleted first.
func ListTrash(root string) ([]TrashEntry, error) {
	return listTrashUnlocked(root)
}

// LatestTrash returns the most recent trash entry, or nil when trash is empty.
func LatestTrash(root string) (*TrashEntry, error) {
	entries, err := listTrashUnlocked(root)
	if err != nil || len(entries) == 0 {
		return nil, err
	}
	return &entries[0], nil
}

// RestoreTask restores a trashed task. target may be empty (latest entry), an
// entry name, or a task ID. It refuses to overwrite an existing task directory.
func RestoreTask(root, target string) (*TrashEntry, error) {
	var restored *TrashEntry
	err := withTrashLock(root, func() error {
		entries, err := listTrashUnlocked(root)
		if err != nil {
			return err
		}
		if len(entries) == 0 {
			return fmt.Errorf("trash is empty")
		}
		var chosen *TrashEntry
		switch {
		case target == "":
			chosen = &entries[0]
		default:
			for i := range entries {
				if entries[i].Entry == target {
					chosen = &entries[i]
					break
				}
			}
			if chosen == nil {
				for i := range entries {
					if entries[i].ID == target {
						chosen = &entries[i]
						break
					}
				}
			}
		}
		if chosen == nil {
			return fmt.Errorf("no trashed task matching %q", target)
		}
		if !IsValidTaskID(chosen.ID) {
			return fmt.Errorf("trash entry %q has invalid task ID %q", chosen.Entry, chosen.ID)
		}
		targetDir := filepath.Join(root, chosen.ID)
		if _, err := os.Stat(targetDir); err == nil {
			return fmt.Errorf("cannot restore task %s: target directory already exists", chosen.ID)
		} else if !os.IsNotExist(err) {
			return err
		}
		sourceDir := trashEntryPath(root, chosen.Entry)
		if err := os.Rename(sourceDir, targetDir); err != nil {
			return fmt.Errorf("restore task %s: %w", chosen.ID, err)
		}
		_ = os.Remove(filepath.Join(targetDir, ".task.lock"))
		_ = os.Remove(trashMetadataPath(root, chosen.Entry))
		restored = chosen
		return nil
	})
	if err != nil {
		return nil, err
	}
	logs.Append(logs.LevelInfo, "\x1b[32mRestored\x1b[39m task \x1b[34m%s\x1b[39m from trash", restored.ID)
	return restored, nil
}
