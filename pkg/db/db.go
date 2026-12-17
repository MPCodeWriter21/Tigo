// Package db provides functions to manage task storage on the filesystem.
package db

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"time"

	"github.com/MPCodeWriter21/Tigo/pkg/git"
	"github.com/MPCodeWriter21/Tigo/pkg/logs"
	"github.com/MPCodeWriter21/Tigo/pkg/task"
)

var taskIDRegex = regexp.MustCompile(`^[0-9]{8}-[0-9]{6}$`)

// IsValidTaskID reports whether id matches the task ID format YYYYMMDD-HHmmss.
func IsValidTaskID(id string) bool {
	return taskIDRegex.MatchString(id)
}

func ResolveDefaultRoot() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(homeDir, ".local", "share", "tigo"), nil
}

// FindLocalRoot walks up from the current directory looking for a `.tigo`
// directory and returns its path when found.
func FindLocalRoot() (string, bool) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", false
	}
	dir := cwd
	for {
		localTigo := filepath.Join(dir, ".tigo")
		if info, err := os.Stat(localTigo); err == nil && info.IsDir() {
			return localTigo, true
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", false
		}
		dir = parent
	}
}

// ResolveRoot figures out the task root directory.
// Walks up from the current directory looking for `.tigo`. If none is found,
// uses `$HOME/.local/share/tigo`.
func ResolveRoot() string {
	if localRoot, ok := FindLocalRoot(); ok {
		return localRoot
	}

	defaultRoot, err := ResolveDefaultRoot()
	if err != nil {
		// Fallback if no home dir
		cwd, _ := os.Getwd()
		return filepath.Join(cwd, ".tigo")
	}

	return defaultRoot
}

// hasTaskDirectory reports whether dir directly contains a valid task folder.
func hasTaskDirectory(dir string) bool {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	for _, entry := range entries {
		if !entry.IsDir() || !IsValidTaskID(entry.Name()) {
			continue
		}
		if _, err := os.Stat(filepath.Join(dir, entry.Name(), "TASK.md")); err == nil {
			return true
		}
	}
	return false
}

// ResolveExplicitRoot resolves an explicit root argument, --root value, or
// TIGO_ROOT path. A repository directory containing .tigo resolves to its
// .tigo store; a path already named .tigo is kept as-is. A directory with no
// task store is rejected.
func ResolveExplicitRoot(path string) (string, error) {
	if path == "" {
		return "", fmt.Errorf("empty root path")
	}
	clean := filepath.Clean(path)
	info, err := os.Stat(clean)
	if err != nil {
		if os.IsNotExist(err) {
			if filepath.Base(clean) == ".tigo" {
				return clean, nil
			}
			return "", fmt.Errorf("task store not found: %q does not exist", path)
		}
		return "", err
	}
	if !info.IsDir() {
		return "", fmt.Errorf("task store path %q is not a directory", path)
	}
	if filepath.Base(clean) == ".tigo" {
		return clean, nil
	}
	nested := filepath.Join(clean, ".tigo")
	if nestedInfo, err := os.Stat(nested); err == nil && nestedInfo.IsDir() {
		return nested, nil
	}
	if hasTaskDirectory(clean) {
		return clean, nil
	}
	return "", fmt.Errorf("%q is not a task store: no .tigo directory found", path)
}

// Init ensures the root directory exists.
func Init(root string) error {
	err := os.MkdirAll(root, 0755)
	if err != nil {
		return err
	}
	defaultRoot, err := ResolveDefaultRoot()
	if err == nil && root == defaultRoot {
		if hasGit, _ := git.HasGit(); hasGit && !git.IsGitRepo(root) {
			logs.Append(logs.LevelInfo, "Initializing git repository in %s", root)
			git.RunGitCommand(root, "init")
		}
	}
	return nil
}

// GenerateID creates a new taskId formatted as [0-9]{8}-[0-9]{6} based on UTC
func GenerateID() string {
	return time.Now().UTC().Format("20060102-150405")
}

// nextTaskID returns the next available task ID at or after the current time.
// It never returns an ID that already exists as a directory in root.
func nextTaskID(root string) (string, error) {
	candidate := GenerateID()
	entries, err := os.ReadDir(root)
	if err != nil && !os.IsNotExist(err) {
		return "", err
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !IsValidTaskID(name) || name < candidate {
			continue
		}
		t, err := time.Parse("20060102-150405", name)
		if err != nil {
			continue
		}
		candidate = t.Add(time.Second).UTC().Format("20060102-150405")
	}
	return candidate, nil
}

// CreateNewTask creates a directory and boilerplate TASK.md for a new task.
// Returns the generated task ID.
func CreateNewTask(root, title string, priority int, tags []string, dueDate string, description string) (string, error) {
	const maxRetries = 1000
	for attempt := 0; attempt < maxRetries; attempt++ {
		id, err := nextTaskID(root)
		if err != nil {
			return "", err
		}
		taskDir := filepath.Join(root, id)
		// os.Mkdir is atomic: it fails if another process reserved this ID.
		if err := os.Mkdir(taskDir, 0755); err != nil {
			if os.IsExist(err) {
				continue
			}
			return "", err
		}

		taskMDPath := filepath.Join(taskDir, "TASK.md")
		if err := task.Serialize(&task.Task{
			ID:          id,
			Title:       title,
			Status:      "OPEN",
			Priority:    priority,
			Tags:        tags,
			DueDate:     dueDate,
			Description: description,
		}, taskMDPath); err != nil {
			os.RemoveAll(taskDir)
			return "", err
		}

		logs.Append(logs.LevelInfo, "\x1b[32mCreated\x1b[39m task \x1b[34m%s\x1b[39m: %s", id, title)
		return id, nil
	}
	return "", fmt.Errorf("failed to generate unique task ID after multiple attempts")
}

// DiscoverTasks scans the root directory for all folders formatted as an ID.
// It returns a list of task IDs.
func DiscoverTasks(root string) ([]string, error) {
	var taskIDs []string

	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}

	for _, entry := range entries {
		if entry.IsDir() {
			// Only timestamp-formatted task directories are managed by the CLI
			// and TUI. Ignore hand-named or copied directories so they cannot
			// appear in listings but fail every ID-based command.
			if !IsValidTaskID(entry.Name()) {
				continue
			}
			taskMD := filepath.Join(root, entry.Name(), "TASK.md")
			if _, err := os.Stat(taskMD); err == nil {
				taskIDs = append(taskIDs, entry.Name())
			}
		}
	}

	return taskIDs, nil
}

// LockTask acquires an exclusive per-task lock for a read-modify-write cycle.
// The returned function releases the lock and must always be called.
func LockTask(root, id string) (func(), error) {
	taskDir := filepath.Join(root, id)
	info, err := os.Stat(taskDir)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("task path %s is not a directory", taskDir)
	}
	lockPath := filepath.Join(taskDir, ".task.lock")
	deadline := time.Now().Add(10 * time.Second)
	for {
		f, err := os.OpenFile(lockPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
		if err == nil {
			f.Close()
			return func() { os.Remove(lockPath) }, nil
		}
		if !os.IsExist(err) {
			return nil, err
		}
		if time.Now().After(deadline) {
			return nil, fmt.Errorf("timed out waiting for task %s lock", id)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// DeleteTask removes the task directory and all its contents.
func DeleteTask(root, id string) error {
	if !IsValidTaskID(id) {
		return fmt.Errorf("invalid task ID %q", id)
	}
	taskDir := filepath.Join(root, id)
	taskMD := filepath.Join(taskDir, "TASK.md")
	if _, err := os.Stat(taskMD); os.IsNotExist(err) {
		return fmt.Errorf("task with ID %s does not exist", id)
	}
	unlock, err := LockTask(root, id)
	if err != nil {
		return err
	}
	defer unlock()

	err = os.RemoveAll(taskDir)
	if err == nil {
		logs.Append(logs.LevelInfo, "\x1b[31mDeleted\x1b[39m task \x1b[34m%s\x1b[39m", id)
	}
	return err
}

// SetStatus sets the task status and saves it to disk.
func SetStatus(root string, t *task.Task, status string) (string, error) {
	t.Status = status
	taskMDPath := filepath.Join(root, t.ID, "TASK.md")

	err := task.Serialize(t, taskMDPath)
	if err == nil {
		var statusText string
		switch t.Status {
		case "OPEN":
			statusText = "\x1b[33mOPEN\x1b[39m"
		case "CLOSED":
			statusText = "\x1b[32mCLOSED\x1b[39m"
		default:
			statusText = fmt.Sprintf("\x1b[35m%s\x1b[39m", t.Status)
		}
		logs.Append(logs.LevelInfo, "Changed task \x1b[34m%s\x1b[39m status to %s", t.ID, statusText)
	}
	return t.Status, err
}

// ToggleStatus closes any non-closed task and reopens a closed task.
// Custom workflow statuses are treated as open and transition to CLOSED.
func ToggleStatus(root string, t *task.Task) (string, error) {
	if t.Status == "CLOSED" {
		return SetStatus(root, t, "OPEN")
	}
	return SetStatus(root, t, "CLOSED")
}
