package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/MPCodeWriter21/Tigo/internal/gocui"

	"github.com/MPCodeWriter21/Tigo/internal/config"
	"github.com/MPCodeWriter21/Tigo/pkg/db"
	"github.com/MPCodeWriter21/Tigo/pkg/task"
)

func writeTaskFile(t *testing.T, root, id, title string) {
	t.Helper()
	dir := filepath.Join(root, id)
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	tk := &task.Task{ID: id, Title: title, Status: "OPEN", Priority: 50}
	if err := task.Serialize(tk, filepath.Join(dir, "TASK.md")); err != nil {
		t.Fatal(err)
	}
}

func waitForCondition(t *testing.T, timeout time.Duration, cond func() bool) bool {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if cond() {
			return true
		}
		time.Sleep(5 * time.Millisecond)
	}
	return cond()
}

func TestTaskFilesSnapshotDetectsChanges(t *testing.T) {
	root := t.TempDir()
	id1 := "20260101-000001"
	writeTaskFile(t, root, id1, "Alpha")
	base := taskFilesSnapshot(root)
	if base == "" {
		t.Fatal("snapshot for non-empty root is empty")
	}
	if again := taskFilesSnapshot(root); again != base {
		t.Fatalf("snapshot not stable: %q vs %q", base, again)
	}
	// Content edit with the same task ID changes the snapshot.
	writeTaskFile(t, root, id1, "Alpha Edited")
	edited := taskFilesSnapshot(root)
	if edited == base {
		t.Fatal("snapshot did not detect edited task file")
	}
	// New task changes the snapshot.
	writeTaskFile(t, root, "20260101-000002", "Beta")
	created := taskFilesSnapshot(root)
	if created == edited {
		t.Fatal("snapshot did not detect new task file")
	}
	// Deleting task file changes the snapshot.
	if err := os.RemoveAll(filepath.Join(root, id1)); err != nil {
		t.Fatal(err)
	}
	deleted := taskFilesSnapshot(root)
	if deleted == created {
		t.Fatal("snapshot did not detect deleted task file")
	}
}

func TestTaskWatcherConfigurableEnableAndDisable(t *testing.T) {
	root := t.TempDir()
	writeTaskFile(t, root, "20260101-000001", "Alpha")
	changes := make(chan struct{}, 16)
	watcher := newTaskWatcher(root, false, 15*time.Millisecond, func() {
		changes <- struct{}{}
	})
	watcher.Start()
	defer watcher.Stop()

	// Disabled watcher ignores file changes.
	writeTaskFile(t, root, "20260101-000001", "Alpha 2")
	select {
	case <-changes:
		t.Fatal("disabled watcher fired on task change")
	case <-time.After(100 * time.Millisecond):
	}

	// Enabling live starts watching.
	watcher.UpdateConfig(true, 15*time.Millisecond)
	writeTaskFile(t, root, "20260101-000001", "Alpha 3")
	select {
	case <-changes:
	case <-time.After(2 * time.Second):
		t.Fatal("enabled watcher did not detect task change")
	}

	// Disabling live stops callbacks.
	watcher.UpdateConfig(false, 15*time.Millisecond)
	// Drain any pending notification from the previous change.
	for len(changes) > 0 {
		<-changes
	}
	writeTaskFile(t, root, "20260101-000001", "Alpha 4")
	select {
	case <-changes:
		t.Fatal("watcher fired after being disabled")
	case <-time.After(100 * time.Millisecond):
	}

	// Re-enabling with a shorter interval detects a new change.
	watcher.UpdateConfig(true, 10*time.Millisecond)
	writeTaskFile(t, root, "20260101-000001", "Alpha 5")
	select {
	case <-changes:
	case <-time.After(2 * time.Second):
		t.Fatal("re-enabled watcher did not detect task change")
	}
}

func TestTaskWatcherRefreshesTaskList(t *testing.T) {
	oldCfg, oldRoot := cfg, tigoRoot
	oldTasks, oldAll, oldCount, oldSelected := tasks, allTasks, allTasksCount, selectedTask
	oldSearch := searchQuery
	t.Cleanup(func() {
		cfg, tigoRoot = oldCfg, oldRoot
		tasks, allTasks, allTasksCount, selectedTask = oldTasks, oldAll, oldCount, oldSelected
		searchQuery = oldSearch
	})
	root := t.TempDir()
	tigoRoot = root
	cfg = config.DefaultConfig()
	cfg.UI.Watch = true
	cfg.UI.WatchInterval = 20
	cfg.ShowClosed = true
	searchQuery = searchQueryType{}

	id1, err := db.CreateNewTask(root, "Alpha", 50, nil, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if err := loadTasks(); err != nil {
		t.Fatal(err)
	}
	selectedTask = 0

	g, ts := newSimGui(t, func(g *gocui.Gui) error {
		for _, spec := range []struct {
			name           string
			x0, y0, x1, y1 int
		}{
			{"tasks", 0, 0, 30, 10},
			{"details", 32, 0, 70, 10},
			{"logs", 0, 12, 30, 18},
			{"statusBar", -1, 20, 79, 22},
		} {
			if _, err := g.SetView(spec.name, spec.x0, spec.y0, spec.x1, spec.y1, 0); err != nil && err != gocui.ErrUnknownView {
				return err
			}
		}
		if _, err := g.SetCurrentView("tasks"); err != nil {
			return err
		}
		return updateViews(g)
	}, func(g *gocui.Gui) error {
		return initMouseBindings(g)
	})
	_ = ts

	refreshed := make(chan struct{}, 8)
	watcher := newTaskWatcher(root, true, 20*time.Millisecond, func() {
		g.Update(func(g *gocui.Gui) error {
			if err := reloadTasks(g, nil); err != nil {
				return err
			}
			select {
			case refreshed <- struct{}{}:
			default:
			}
			return nil
		})
	})
	watcher.Start()
	t.Cleanup(watcher.Stop)

	// External edit to a task file refreshes the list.
	tk, err := task.Parse(id1, filepath.Join(root, id1, "TASK.md"))
	if err != nil {
		t.Fatal(err)
	}
	tk.Title = "Alpha Externally Edited"
	if err := task.Serialize(tk, filepath.Join(root, id1, "TASK.md")); err != nil {
		t.Fatal(err)
	}
	ok := waitForCondition(t, 2*time.Second, func() bool {
		tasksView, err := g.View("tasks")
		if err != nil {
			return false
		}
		return len(tasks) == 1 && tasks[0].Title == "Alpha Externally Edited" &&
			strings.Contains(tasksView.Buffer(), "Alpha Externally Edited")
	})
	if !ok {
		t.Fatalf("task list did not refresh after edit: tasks=%+v", taskTitles())
	}
	select {
	case <-refreshed:
	case <-time.After(time.Second):
		t.Fatal("reload callback did not run")
	}

	// External new task appears in the list.
	id2, err := db.CreateNewTask(root, "Beta External", 50, nil, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if !waitForCondition(t, 2*time.Second, func() bool {
		return len(tasks) == 2 && indexOfTitle("Beta External") >= 0
	}) {
		t.Fatalf("new external task not picked up: %+v", taskTitles())
	}

	// External deletion removes it from the list.
	if _, err := db.TrashTask(root, id2); err != nil {
		t.Fatal(err)
	}
	if !waitForCondition(t, 2*time.Second, func() bool {
		return len(tasks) == 1 && indexOfTitle("Beta External") < 0
	}) {
		t.Fatalf("deleted task still present: %+v", taskTitles())
	}
}

func taskTitles() []string {
	out := make([]string, len(tasks))
	for i, t := range tasks {
		out[i] = t.Title
	}
	return out
}

func indexOfTitle(title string) int {
	for i, t := range tasks {
		if t.Title == title {
			return i
		}
	}
	return -1
}

func TestActiveWatcherConfigUpdates(t *testing.T) {
	oldCfg, oldRoot := cfg, tigoRoot
	t.Cleanup(func() {
		cfg, tigoRoot = oldCfg, oldRoot
		stopActiveTaskWatcher()
	})
	root := t.TempDir()
	tigoRoot = root
	cfg = config.DefaultConfig()
	cfg.UI.Watch = false
	cfg.UI.WatchInterval = 25
	startActiveTaskWatcher(nil, root)
	if activeTaskWatcher == nil {
		t.Fatal("active watcher not created")
	}
	activeTaskWatcher.mu.Lock()
	enabled := activeTaskWatcher.enabled
	interval := activeTaskWatcher.interval
	activeTaskWatcher.mu.Unlock()
	if enabled || interval != 25*time.Millisecond {
		t.Fatalf("initial watcher config enabled=%v interval=%v", enabled, interval)
	}
	cfg.UI.Watch = true
	cfg.UI.WatchInterval = 40
	updateActiveTaskWatcher()
	activeTaskWatcher.mu.Lock()
	enabled = activeTaskWatcher.enabled
	interval = activeTaskWatcher.interval
	activeTaskWatcher.mu.Unlock()
	if !enabled || interval != 40*time.Millisecond {
		t.Fatalf("updated watcher config enabled=%v interval=%v", enabled, interval)
	}
	stopActiveTaskWatcher()
	if activeTaskWatcher != nil {
		t.Fatal("stopActiveTaskWatcher left active watcher set")
	}
}
