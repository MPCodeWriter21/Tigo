package ui

import (
	"testing"

	"github.com/gdamore/tcell/v2"

	"github.com/MPCodeWriter21/Tigo/internal/config"
	"github.com/MPCodeWriter21/Tigo/internal/gocui"
	"github.com/MPCodeWriter21/Tigo/pkg/task"
)

func setupTasksClickSim(t *testing.T, taskCount int) (*gocui.Gui, *gocui.TestingScreen, *gocui.View) {
	t.Helper()
	oldCfg := cfg
	oldTasks, oldAll, oldCount, oldSelected := tasks, allTasks, allTasksCount, selectedTask
	oldSearch, oldMenu := searchQuery, taskMenu
	oldTheme := activeTheme
	t.Cleanup(func() {
		cfg = oldCfg
		tasks, allTasks, allTasksCount, selectedTask = oldTasks, oldAll, oldCount, oldSelected
		searchQuery, taskMenu = oldSearch, oldMenu
		activeTheme = oldTheme
	})
	cfg = config.DefaultConfig()
	cfg.UI.Mouse = true
	cfg.ShowClosed = true
	searchQuery = searchQueryType{}
	taskMenu = contextMenuState{}
	tasks = make([]*task.Task, taskCount)
	for i := range taskCount {
		tasks[i] = &task.Task{
			ID:       "20260101-00000" + string(rune('1'+i)),
			Title:    "Task " + string(rune('A'+i)),
			Status:   "OPEN",
			Priority: 50,
		}
	}
	allTasks = append([]*task.Task(nil), tasks...)
	allTasksCount = len(tasks)
	selectedTask = 0

	var tasksView *gocui.View
	g, ts := newSimGui(t, func(g *gocui.Gui) error {
		for _, spec := range []struct {
			name           string
			x0, y0, x1, y1 int
		}{
			{"tasks", 0, 0, 30, 12},
			{"details", 32, 0, 70, 12},
			{"logs", 0, 14, 30, 18},
			{"statusBar", -1, 20, 79, 22},
		} {
			if _, err := g.SetView(spec.name, spec.x0, spec.y0, spec.x1, spec.y1, 0); err != nil && err != gocui.ErrUnknownView {
				return err
			}
		}
		if _, err := g.SetCurrentView("details"); err != nil {
			return err
		}
		if err := updateViews(g); err != nil {
			return err
		}
		tasksView, _ = g.View("tasks")
		return nil
	}, func(g *gocui.Gui) error {
		return initMouseBindings(g)
	})
	return g, ts, tasksView
}

func clickTasksCell(t *testing.T, v *gocui.View, ts *gocui.TestingScreen, cellX, cellY int) {
	t.Helper()
	x0, y0, _, _ := v.Dimensions()
	x := x0 + 1 + cellX
	y := y0 + 1 + cellY
	ts.SendMouseSync(x, y, tcell.ButtonPrimary, tcell.ModNone)
	ts.SendMouseSync(x, y, tcell.ButtonNone, tcell.ModNone)
}

func TestTasksClickEmptySpaceFocusesView(t *testing.T) {
	g, ts, tv := setupTasksClickSim(t, 2)
	if cur := g.CurrentView(); cur == nil || cur.Name() != "details" {
		t.Fatalf("initial focus = %v, want details", cur)
	}
	// Click empty rows below the two tasks.
	clickTasksCell(t, tv, ts, 3, 6)
	if cur := g.CurrentView(); cur == nil || cur.Name() != "tasks" {
		t.Fatalf("empty-space click focus = %v, want tasks", cur)
	}
	if selectedTask != 0 {
		t.Fatalf("empty-space click changed selection to %d, want 0", selectedTask)
	}
	// Clicking an actual row still selects/focuses exactly that task.
	clickTasksCell(t, tv, ts, 3, 1)
	if cur := g.CurrentView(); cur == nil || cur.Name() != "tasks" {
		t.Fatalf("row click focus = %v, want tasks", cur)
	}
	if selectedTask != 1 {
		t.Fatalf("row click selected %d, want 1", selectedTask)
	}
}

func TestTasksClickEmptyListFocusesView(t *testing.T) {
	g, ts, tv := setupTasksClickSim(t, 0)
	if cur := g.CurrentView(); cur == nil || cur.Name() != "details" {
		t.Fatalf("initial focus = %v, want details", cur)
	}
	clickTasksCell(t, tv, ts, 3, 2)
	if cur := g.CurrentView(); cur == nil || cur.Name() != "tasks" {
		t.Fatalf("empty-list click focus = %v, want tasks", cur)
	}
}
