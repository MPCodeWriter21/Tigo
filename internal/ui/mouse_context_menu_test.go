package ui

import (
	"os"
	"strings"
	"testing"

	"github.com/MPCodeWriter21/Tigo/internal/gocui"
	"github.com/gdamore/tcell/v2"

	"github.com/MPCodeWriter21/Tigo/internal/config"
	"github.com/MPCodeWriter21/Tigo/pkg/db"
)

func setupTaskContextActionTest(t *testing.T, names ...string) (*gocui.Gui, []string) {
	t.Helper()
	oldRoot, oldTasks, oldAll, oldCount := tigoRoot, tasks, allTasks, allTasksCount
	oldSelected, oldCfg := selectedTask, cfg
	oldSearch, oldMenu := searchQuery, taskMenu
	oldClipboard := clipboardWrite
	oldDeletedID, oldDeletedEntry := lastDeletedID, lastDeletedEntry
	t.Cleanup(func() {
		tigoRoot, tasks, allTasks, allTasksCount = oldRoot, oldTasks, oldAll, oldCount
		selectedTask, cfg = oldSelected, oldCfg
		searchQuery, taskMenu = oldSearch, oldMenu
		clipboardWrite = oldClipboard
		lastDeletedID, lastDeletedEntry = oldDeletedID, oldDeletedEntry
	})

	root := t.TempDir()
	tigoRoot = root
	cfg = config.DefaultConfig()
	cfg.UI.Mouse = true
	cfg.ShowClosed = true
	searchQuery = searchQueryType{}
	taskMenu = contextMenuState{}
	lastDeletedID, lastDeletedEntry = "", ""

	ids := make([]string, 0, len(names))
	for _, name := range names {
		id, err := db.CreateNewTask(root, name, 50, []string{"t"}, "", name+" description")
		if err != nil {
			t.Fatalf("create task %q: %v", name, err)
		}
		ids = append(ids, id)
	}
	if err := loadTasks(); err != nil {
		t.Fatal(err)
	}
	selectedTask = 0

	g, err := gocui.NewGui(gocui.OutputSimulator, true)
	if err != nil {
		t.Fatal(err)
	}
	for _, spec := range []struct {
		name           string
		x0, y0, x1, y1 int
	}{
		{"tasks", 0, 0, 30, 8},
		{"details", 32, 0, 70, 8},
		{"logs", 0, 9, 30, 15},
		{"statusBar", -1, 20, 79, 22},
	} {
		if _, err := g.SetView(spec.name, spec.x0, spec.y0, spec.x1, spec.y1, 0); err != nil && err != gocui.ErrUnknownView {
			t.Fatal(err)
		}
	}
	if _, err := g.SetCurrentView("tasks"); err != nil {
		t.Fatal(err)
	}
	if err := updateViews(g); err != nil {
		t.Fatal(err)
	}
	return g, ids
}

func indexOfTaskID(id string) int {
	for i, t := range tasks {
		if t.ID == id {
			return i
		}
	}
	return -1
}

func selectMenuLabel(t *testing.T, label string) {
	t.Helper()
	for i, item := range taskMenu.Items {
		if item.Label == label {
			if item.Disabled {
				t.Fatalf("menu item %q is disabled", label)
			}
			taskMenu.Selected = i
			return
		}
	}
	t.Fatalf("menu item %q not found", label)
}

func TestContextMenuActionTargetsCapturedTask(t *testing.T) {
	t.Run("Open", func(t *testing.T) {
		g, ids := setupTaskContextActionTest(t, "Alpha", "Beta", "Gamma")
		target := indexOfTaskID(ids[1])
		selectedTask = target
		if err := openTaskContextMenu(g, 2, 2); err != nil {
			t.Fatal(err)
		}
		if taskMenu.TaskID != ids[1] {
			t.Fatalf("captured TaskID = %q, want %q", taskMenu.TaskID, ids[1])
		}
		// Simulate selection drifting after the menu opened.
		selectedTask = indexOfTaskID(ids[2])
		selectMenuLabel(t, "Open")
		if err := contextMenuExecute(g, nil); err != nil {
			t.Fatal(err)
		}
		if cur := g.CurrentView(); cur == nil || cur.Name() != "details" {
			t.Fatalf("Open focus = %v, want details", cur)
		}
		if selectedTask != target {
			t.Fatalf("Open selectedTask = %d, want captured %d", selectedTask, target)
		}
		if taskMenu.Active {
			t.Fatal("menu still active after Open")
		}
	})

	t.Run("Edit", func(t *testing.T) {
		g, ids := setupTaskContextActionTest(t, "Alpha", "Beta", "Gamma")
		target := indexOfTaskID(ids[1])
		selectedTask = target
		if err := openTaskContextMenu(g, 2, 2); err != nil {
			t.Fatal(err)
		}
		selectedTask = indexOfTaskID(ids[0])
		selectMenuLabel(t, "Edit")
		if err := contextMenuExecute(g, nil); err != nil {
			t.Fatal(err)
		}
		title, err := g.View("taskDialogTitle")
		if err != nil {
			t.Fatalf("Edit did not open task dialog: %v", err)
		}
		if got := strings.TrimSpace(title.Buffer()); got != "Beta" {
			t.Fatalf("Edit title = %q, want Beta", got)
		}
		if selectedTask != target {
			t.Fatalf("Edit selectedTask = %d, want captured %d", selectedTask, target)
		}
	})

	t.Run("Toggle Status", func(t *testing.T) {
		g, ids := setupTaskContextActionTest(t, "Alpha", "Beta", "Gamma")
		target := indexOfTaskID(ids[1])
		selectedTask = target
		if err := openTaskContextMenu(g, 2, 2); err != nil {
			t.Fatal(err)
		}
		selectedTask = indexOfTaskID(ids[0])
		selectMenuLabel(t, "Toggle Status")
		if err := contextMenuExecute(g, nil); err != nil {
			t.Fatal(err)
		}
		if selectedTask != target {
			t.Fatalf("Toggle selectedTask = %d, want captured %d", selectedTask, target)
		}
		beta := tasks[indexOfTaskID(ids[1])]
		if beta.Status != "CLOSED" {
			t.Fatalf("captured task status = %q, want CLOSED", beta.Status)
		}
		alpha := tasks[indexOfTaskID(ids[0])]
		if alpha.Status != "OPEN" {
			t.Fatalf("non-target task status = %q, want OPEN", alpha.Status)
		}
	})

	t.Run("Copy", func(t *testing.T) {
		g, ids := setupTaskContextActionTest(t, "Alpha", "Beta", "Gamma")
		var copied string
		copyCalls := 0
		clipboardWrite = func(text string) error {
			copied = text
			copyCalls++
			return nil
		}
		target := indexOfTaskID(ids[1])
		selectedTask = target
		if err := openTaskContextMenu(g, 2, 2); err != nil {
			t.Fatal(err)
		}
		selectedTask = indexOfTaskID(ids[2])
		selectMenuLabel(t, "Copy")
		if err := contextMenuExecute(g, nil); err != nil {
			t.Fatal(err)
		}
		if copyCalls != 1 {
			t.Fatalf("clipboard writes = %d, want 1", copyCalls)
		}
		if copied != "[OPEN] Beta" {
			t.Fatalf("copied payload = %q, want %q", copied, "[OPEN] Beta")
		}
		if strings.Contains(copied, "\x1b") || strings.Contains(copied, "Copy") || strings.Contains(copied, "> ") {
			t.Fatalf("copied payload contains ANSI or menu text: %q", copied)
		}
		if selectedTask != target {
			t.Fatalf("Copy selectedTask = %d, want captured %d", selectedTask, target)
		}
	})

	t.Run("Delete", func(t *testing.T) {
		g, ids := setupTaskContextActionTest(t, "Alpha", "Beta", "Gamma")
		target := indexOfTaskID(ids[1])
		selectedTask = target
		if err := openTaskContextMenu(g, 2, 2); err != nil {
			t.Fatal(err)
		}
		selectedTask = indexOfTaskID(ids[2])
		selectMenuLabel(t, "Delete")
		if err := contextMenuExecute(g, nil); err != nil {
			t.Fatal(err)
		}
		if cur := g.CurrentView(); cur == nil || cur.Name() != "deleteDialog" {
			t.Fatalf("Delete focus = %v, want deleteDialog", cur)
		}
		if selectedTask != target {
			t.Fatalf("Delete selectedTask = %d, want captured %d", selectedTask, target)
		}
		if _, err := os.Stat(tigoRoot + "/" + ids[1]); err != nil {
			t.Fatalf("Delete removed task before confirmation: %v", err)
		}
	})

	t.Run("Undo Delete", func(t *testing.T) {
		g, ids := setupTaskContextActionTest(t, "Alpha", "Beta", "Gamma")
		if _, err := db.TrashTask(tigoRoot, ids[2]); err != nil {
			t.Fatal(err)
		}
		if err := loadTasks(); err != nil {
			t.Fatal(err)
		}
		target := indexOfTaskID(ids[1])
		selectedTask = target
		if err := openTaskContextMenu(g, 2, 2); err != nil {
			t.Fatal(err)
		}
		selectedTask = indexOfTaskID(ids[0])
		selectMenuLabel(t, "Undo Delete")
		if err := contextMenuExecute(g, nil); err != nil {
			t.Fatal(err)
		}
		if indexOfTaskID(ids[2]) < 0 {
			t.Fatal("Undo Delete did not restore trashed task")
		}
	})
}

func TestContextMenuStaleTargetIsSafeNoOp(t *testing.T) {
	for _, label := range []string{"Open", "Edit", "Toggle Status", "Copy", "Delete"} {
		t.Run(label, func(t *testing.T) {
			g, ids := setupTaskContextActionTest(t, "Alpha", "Beta", "Gamma")
			copyCalls := 0
			clipboardWrite = func(string) error {
				copyCalls++
				return nil
			}
			selectedTask = indexOfTaskID(ids[1])
			if err := openTaskContextMenu(g, 2, 2); err != nil {
				t.Fatal(err)
			}
			// Remove the captured target from the visible list and point
			// ambient selection at a different task.
			if _, err := db.TrashTask(tigoRoot, ids[1]); err != nil {
				t.Fatal(err)
			}
			if err := loadTasks(); err != nil {
				t.Fatal(err)
			}
			selectedTask = indexOfTaskID(ids[0])
			selectMenuLabel(t, label)
			if err := contextMenuExecute(g, nil); err != nil {
				t.Fatal(err)
			}
			if selectedTask != indexOfTaskID(ids[0]) {
				t.Fatalf("stale action changed selection to %d", selectedTask)
			}
			if copyCalls != 0 {
				t.Fatalf("stale Copy wrote clipboard %d times", copyCalls)
			}
			if _, err := g.View("deleteDialog"); err == nil {
				t.Fatal("stale Delete opened confirmation")
			}
			if _, err := g.View("taskDialogTitle"); err == nil {
				t.Fatal("stale Edit opened task dialog")
			}
			if cur := g.CurrentView(); cur == nil || cur.Name() == "details" {
				t.Fatalf("stale Open changed focus to %v", cur)
			}
			alpha := tasks[indexOfTaskID(ids[0])]
			if alpha.Status != "OPEN" {
				t.Fatalf("stale Toggle changed other task status to %q", alpha.Status)
			}
			if taskMenu.Active {
				t.Fatal("stale action left menu open")
			}
		})
	}
}

func TestContextMenuBlocksWheelAndBackgroundRetarget(t *testing.T) {
	oldRoot, oldTasks, oldAll, oldCount := tigoRoot, tasks, allTasks, allTasksCount
	oldSelected, oldCfg := selectedTask, cfg
	oldSearch, oldMenu := searchQuery, taskMenu
	oldClipboard := clipboardWrite
	t.Cleanup(func() {
		tigoRoot, tasks, allTasks, allTasksCount = oldRoot, oldTasks, oldAll, oldCount
		selectedTask, cfg = oldSelected, oldCfg
		searchQuery, taskMenu = oldSearch, oldMenu
		clipboardWrite = oldClipboard
	})

	root := t.TempDir()
	tigoRoot = root
	cfg = config.DefaultConfig()
	cfg.UI.Mouse = true
	cfg.ShowClosed = true
	searchQuery = searchQueryType{}
	taskMenu = contextMenuState{}
	ids := make([]string, 0, 3)
	for _, name := range []string{"Alpha", "Beta", "Gamma"} {
		id, err := db.CreateNewTask(root, name, 50, nil, "", "")
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, id)
	}
	if err := loadTasks(); err != nil {
		t.Fatal(err)
	}
	selectedTask = indexOfTaskID(ids[1])

	var tasksOriginY int
	g, ts := newSimGui(t, func(g *gocui.Gui) error {
		for _, spec := range []struct {
			name           string
			x0, y0, x1, y1 int
		}{
			{"tasks", 0, 0, 30, 8},
			{"details", 32, 0, 70, 8},
			{"logs", 0, 9, 30, 15},
			{"statusBar", -1, 20, 79, 22},
		} {
			if _, err := g.SetView(spec.name, spec.x0, spec.y0, spec.x1, spec.y1, 0); err != nil && err != gocui.ErrUnknownView {
				return err
			}
		}
		if _, err := g.SetCurrentView("tasks"); err != nil {
			return err
		}
		v, _ := g.View("tasks")
		_, tasksOriginY, _, _ = v.Dimensions()
		return updateViews(g)
	}, func(g *gocui.Gui) error {
		return initMouseBindings(g)
	})

	click := func(x, y int, button tcell.ButtonMask) {
		ts.SendMouseSync(x, y, button, tcell.ModNone)
		ts.SendMouseSync(x, y, tcell.ButtonNone, tcell.ModNone)
	}
	rightClickRow := func(row int) {
		click(3, tasksOriginY+1+row, tcell.ButtonSecondary)
	}
	leftClickRow := func(row int) {
		click(3, tasksOriginY+1+row, tcell.ButtonPrimary)
	}

	betaRow := indexOfTaskID(ids[1])
	alphaRow := indexOfTaskID(ids[0])
	rightClickRow(betaRow)
	if !taskMenu.Active || taskMenu.TaskID != ids[1] {
		t.Fatalf("right-click menu active=%v TaskID=%q, want %q", taskMenu.Active, taskMenu.TaskID, ids[1])
	}

	// Wheel over the background task list must not change selection or target.
	for range 3 {
		ts.SendMouseSync(3, tasksOriginY+1+alphaRow, tcell.WheelDown, tcell.ModNone)
		ts.SendMouseSync(3, tasksOriginY+1+alphaRow, tcell.WheelUp, tcell.ModNone)
	}
	if selectedTask != betaRow {
		t.Fatalf("background wheel retargeted selection to %d, want %d", selectedTask, betaRow)
	}
	if !taskMenu.Active || taskMenu.TaskID != ids[1] {
		t.Fatalf("background wheel changed menu target: active=%v TaskID=%q", taskMenu.Active, taskMenu.TaskID)
	}

	// Left click outside the menu closes it without retargeting or acting.
	leftClickRow(alphaRow)
	if taskMenu.Active {
		t.Fatal("outside click did not close context menu")
	}
	if selectedTask != betaRow {
		t.Fatalf("outside click retargeted selection to %d, want %d", selectedTask, betaRow)
	}

	// Right-clicking another task retargets and opens a fresh menu.
	rightClickRow(betaRow)
	rightClickRow(alphaRow)
	if !taskMenu.Active || taskMenu.TaskID != ids[0] {
		t.Fatalf("retarget menu active=%v TaskID=%q, want %q", taskMenu.Active, taskMenu.TaskID, ids[0])
	}
	if selectedTask != alphaRow {
		t.Fatalf("retarget selectedTask = %d, want %d", selectedTask, alphaRow)
	}

	// Esc closes with no action.
	ts.SendKeySync(gocui.KeyEsc)
	if taskMenu.Active {
		t.Fatal("Esc did not close context menu")
	}
	if selectedTask != alphaRow {
		t.Fatalf("Esc changed selection to %d, want %d", selectedTask, alphaRow)
	}
	_ = g
}
