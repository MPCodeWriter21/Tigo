package ui

import (
	"fmt"
	"testing"

	"github.com/MPCodeWriter21/Tigo/internal/gocui"

	"github.com/MPCodeWriter21/Tigo/internal/config"
	"github.com/MPCodeWriter21/Tigo/pkg/task"
)

func TestWheelSettingsBranchesCommitFiles(t *testing.T) {
	t.Run("settings rows skip readonly and stay visible", func(t *testing.T) {
		g, _ := setupSettingsMouseFixture(t)
		v, _ := g.View("settings")
		rows := settingsVisibleRows()
		// Start at ui.mouse row, then wheel down lands on the Keys header,
		// skipping the read-only Keymap row.
		idx, _ := settingsRowByKey(t, "ui.mouse")
		settingsState.Selected = idx
		if err := renderSettings(g); err != nil {
			t.Fatal(err)
		}
		if err := handleMouseWheel(g, v, 1); err != nil {
			t.Fatal(err)
		}
		rows = settingsVisibleRows()
		if rows[settingsState.Selected].ReadOnly {
			t.Fatalf("wheel selected read-only row %+v", rows[settingsState.Selected])
		}
		if rows[settingsState.Selected].Spec.Key == "ui.mouse" {
			t.Fatalf("wheel did not move selection from %q", rows[settingsState.Selected].Spec.Key)
		}
		cx, cy := v.Cursor()
		_, oy := v.Origin()
		if cy+oy != settingsState.Selected || cx != 0 {
			t.Fatalf("settings cursor/origin = %d,%d origin=%d, want selected line %d", cx, cy, oy, settingsState.Selected)
		}
		// Wheel up returns to ui.mouse and wraps/skips read-only rows.
		if err := handleMouseWheel(g, v, -1); err != nil {
			t.Fatal(err)
		}
		if settingsState.Selected != idx {
			t.Fatalf("wheel up selected = %d, want %d", settingsState.Selected, idx)
		}
	})

	t.Run("branches list scroll", func(t *testing.T) {
		g, _, bv := setupBranchMouseSim(t, []string{"b0", "b1", "b2", "b3", "b4", "b5", "b6", "b7"}, "b0", true)
		if _, err := g.SetCurrentView("branches"); err != nil {
			t.Fatal(err)
		}
		for range 7 {
			if err := handleMouseWheel(g, bv, 1); err != nil {
				t.Fatal(err)
			}
		}
		if selectedBranch != 7 {
			t.Fatalf("branches wheel down selected = %d, want 7", selectedBranch)
		}
		ox, oy := bv.Origin()
		cx, cy := bv.Cursor()
		if ox != 0 || oy <= 0 {
			t.Fatalf("branches origin after scroll = %d,%d, want scrolled", ox, oy)
		}
		if cy+oy != selectedBranch || cx != 0 {
			t.Fatalf("branches cursor=%d,%d origin=%d, selected=%d", cx, cy, oy, selectedBranch)
		}
		_, h := bv.Size()
		if cy < 0 || cy >= h {
			t.Fatalf("branches cursor y=%d not visible in height %d", cy, h)
		}
		bufBefore := bv.Buffer()
		if err := handleMouseWheel(g, bv, -1); err != nil {
			t.Fatal(err)
		}
		if selectedBranch != 6 {
			t.Fatalf("branches wheel up selected = %d, want 6", selectedBranch)
		}
		if bv.Buffer() != bufBefore {
			// buffer content stays identical; selection is visual only
			t.Fatal("branches wheel changed list content")
		}
		// Top boundary stays at 0 on short list.
		shortG, _, shortV := setupBranchMouseSim(t, []string{"a", "b"}, "a", true)
		if err := handleMouseWheel(shortG, shortV, -1); err != nil {
			t.Fatal(err)
		}
		if selectedBranch != 0 {
			t.Fatalf("short branches wheel up selected = %d, want 0", selectedBranch)
		}
	})

	t.Run("commitFiles list scroll and no text edits", func(t *testing.T) {
		g, _, cf := setupCommitMouseSim(t, 0, true)
		// Grow the list beyond view height.
		for i := 6; i < 14; i++ {
			commitFiles = append(commitFiles, commitFileItem{path: fmt.Sprintf("extra%d.txt", i), status: " M", selected: true})
		}
		cf.Clear()
		for _, item := range commitFiles {
			renderCommitFileLine(cf, item)
		}
		_ = cf.SetOrigin(0, 0)
		_ = cf.SetCursor(0, 0)
		before := cf.Buffer()
		for range 7 {
			if err := handleMouseWheel(g, cf, 1); err != nil {
				t.Fatal(err)
			}
		}
		_, cy := cf.Cursor()
		_, oy := cf.Origin()
		if cy+oy != 7 {
			t.Fatalf("commitFiles wheel index = %d+%d=%d, want 7", cy, oy, cy+oy)
		}
		_, h := cf.Size()
		if oy <= 0 || cy < 0 || cy >= h {
			t.Fatalf("commitFiles origin=%d cursor=%d height=%d, want visible scroll", oy, cy, h)
		}
		if cf.Buffer() != before {
			t.Fatal("wheel changed commitFiles list text")
		}
		// Boundaries.
		for range 20 {
			if err := handleMouseWheel(g, cf, 1); err != nil {
				t.Fatal(err)
			}
		}
		_, cy = cf.Cursor()
		_, oy2 := cf.Origin()
		if cy+oy2 != len(commitFiles)-1 {
			t.Fatalf("commitFiles bottom index = %d, want %d", cy+oy2, len(commitFiles)-1)
		}
		for range 20 {
			if err := handleMouseWheel(g, cf, -1); err != nil {
				t.Fatal(err)
			}
		}
		_, cy = cf.Cursor()
		_, oy2 = cf.Origin()
		if cy+oy2 != 0 {
			t.Fatalf("commitFiles top index = %d, want 0", cy+oy2)
		}
		// Short list boundary.
		shortG, _, shortCF := setupCommitMouseSim(t, 0, true)
		commitFiles = []commitFileItem{{path: "only.txt", status: " M", selected: true}}
		shortCF.Clear()
		renderCommitFileLine(shortCF, commitFiles[0])
		shortCF.SetCursor(0, 0)
		if err := handleMouseWheel(shortG, shortCF, 1); err != nil {
			t.Fatal(err)
		}
		if _, cy := shortCF.Cursor(); cy != 0 {
			t.Fatalf("short commitFiles wheel moved cursor to %d", cy)
		}
	})
}

func TestWheelMultilineEditors(t *testing.T) {
	oldCfg := cfg
	t.Cleanup(func() { cfg = oldCfg })
	cfg = config.DefaultConfig()
	cfg.UI.Mouse = true

	for _, name := range []string{"taskDialogDescription", "commitBody"} {
		t.Run(name, func(t *testing.T) {
			g, err := gocui.NewGui(gocui.OutputSimulator, true)
			if err != nil {
				t.Fatal(err)
			}
			v, err := g.SetView(name, 1, 1, 31, 7, 0)
			if err != nil && err != gocui.ErrUnknownView {
				t.Fatal(err)
			}
			v.Wrap = true
			v.Editable = true
			for i := range 20 {
				writelnThemed(v, fmt.Sprintf("line%02d", i))
			}
			if err := v.SetCursor(2, 0); err != nil {
				t.Fatal(err)
			}
			before := v.Buffer()
			for range 12 {
				if err := handleMouseWheel(g, v, 1); err != nil {
					t.Fatal(err)
				}
			}
			cx, cy := v.Cursor()
			_, oy := v.Origin()
			if cx != 2 {
				t.Fatalf("%s wheel changed cursor column to %d", name, cx)
			}
			if cy <= 0 {
				t.Fatalf("%s wheel did not move caret down", name)
			}
			if oy <= 0 {
				t.Fatalf("%s wheel did not scroll origin, oy=%d", name, oy)
			}
			_, h := v.Size()
			if cy < oy || cy >= oy+h {
				t.Fatalf("%s caret y=%d not visible in origin=%d height=%d", name, cy, oy, h)
			}
			if v.Buffer() != before {
				t.Fatalf("%s wheel edited text", name)
			}
			// Wheel back to top.
			for range 15 {
				if err := handleMouseWheel(g, v, -1); err != nil {
					t.Fatal(err)
				}
			}
			if _, cy := v.Cursor(); cy != 0 {
				t.Fatalf("%s caret did not return to top, y=%d", name, cy)
			}
			if _, oy := v.Origin(); oy != 0 {
				t.Fatalf("%s origin did not return to top, oy=%d", name, oy)
			}
			if v.Buffer() != before {
				t.Fatalf("%s wheel edited text on scroll up", name)
			}
		})
	}
}

func TestWheelAutoCompleteAndMessageBox(t *testing.T) {
	t.Run("autocomplete scroll selection", func(t *testing.T) {
		oldCfg, oldAC := cfg, ac
		t.Cleanup(func() {
			cfg, ac = oldCfg, oldAC
		})
		cfg = config.DefaultConfig()
		cfg.UI.Mouse = true
		g, err := gocui.NewGui(gocui.OutputSimulator, true)
		if err != nil {
			t.Fatal(err)
		}
		parent, err := g.SetView("commitBody", 1, 1, 40, 10, 0)
		if err != nil && err != gocui.ErrUnknownView {
			t.Fatal(err)
		}
		parent.Wrap = true
		parent.Editable = true
		writeThemed(parent, "base")
		if _, err := g.SetCurrentView("commitBody"); err != nil {
			t.Fatal(err)
		}
		items := make([]string, 12)
		for i := range items {
			items[i] = fmt.Sprintf("item-%02d", i)
		}
		ac = autoComplete{
			g:        g,
			active:   true,
			typ:      acTask,
			items:    items,
			selected: 0,
			viewName: "commitBody",
		}
		acShow()
		av, err := g.View("autoComplete")
		if err != nil {
			t.Fatal(err)
		}
		beforeParent := parent.Buffer()
		for range 10 {
			if err := handleMouseWheel(g, av, 1); err != nil {
				t.Fatal(err)
			}
		}
		if ac.selected != 10 {
			t.Fatalf("autocomplete wheel selected = %d, want 10", ac.selected)
		}
		_, oy := av.Origin()
		_, cy := av.Cursor()
		_, h := av.Size()
		if oy <= 0 {
			t.Fatalf("autocomplete long list did not scroll origin, oy=%d", oy)
		}
		if cy < 0 || cy >= h || cy+oy != ac.selected {
			t.Fatalf("autocomplete cursor=%d origin=%d h=%d selected=%d", cy, oy, h, ac.selected)
		}
		if parent.Buffer() != beforeParent {
			t.Fatal("autocomplete wheel edited parent text")
		}
		if err := handleMouseWheel(g, av, -1); err != nil {
			t.Fatal(err)
		}
		if ac.selected != 9 {
			t.Fatalf("autocomplete wheel up selected = %d, want 9", ac.selected)
		}
		// Short list boundaries.
		ac.items = []string{"only", "second"}
		ac.selected = 0
		acShow()
		if err := handleMouseWheel(g, av, -1); err != nil {
			t.Fatal(err)
		}
		if ac.selected != 0 {
			t.Fatalf("short autocomplete wheel up selected = %d, want 0", ac.selected)
		}
		if err := handleMouseWheel(g, av, 1); err != nil {
			t.Fatal(err)
		}
		if err := handleMouseWheel(g, av, 1); err != nil {
			t.Fatal(err)
		}
		if ac.selected != 1 {
			t.Fatalf("short autocomplete wheel down selected = %d, want 1", ac.selected)
		}
	})

	t.Run("messageBox overflow scroll", func(t *testing.T) {
		oldCfg := cfg
		t.Cleanup(func() { cfg = oldCfg })
		cfg = config.DefaultConfig()
		cfg.UI.Mouse = true
		g, err := gocui.NewGui(gocui.OutputSimulator, true)
		if err != nil {
			t.Fatal(err)
		}
		mb, err := g.SetView("messageBox", 2, 2, 40, 6, 0)
		if err != nil && err != gocui.ErrUnknownView {
			t.Fatal(err)
		}
		for i := range 20 {
			writelnThemed(mb, fmt.Sprintf("message line %d", i))
		}
		if _, err := g.SetCurrentView("messageBox"); err != nil {
			t.Fatal(err)
		}
		before := mb.Buffer()
		for range 5 {
			if err := handleMouseWheel(g, mb, 1); err != nil {
				t.Fatal(err)
			}
		}
		_, oy := mb.Origin()
		if oy != 5 {
			t.Fatalf("messageBox wheel origin = %d, want 5", oy)
		}
		if mb.Buffer() != before {
			t.Fatal("messageBox wheel changed text")
		}
		for range 20 {
			if err := handleMouseWheel(g, mb, 1); err != nil {
				t.Fatal(err)
			}
		}
		_, h := mb.Size()
		maxOY := max(0, mb.LinesHeight()-h)
		if _, oy := mb.Origin(); oy != maxOY {
			t.Fatalf("messageBox bottom origin = %d, want %d", oy, maxOY)
		}
		for range 30 {
			if err := handleMouseWheel(g, mb, -1); err != nil {
				t.Fatal(err)
			}
		}
		if _, oy := mb.Origin(); oy != 0 {
			t.Fatalf("messageBox top origin = %d, want 0", oy)
		}
		if mb.Buffer() != before {
			t.Fatal("messageBox wheel changed text on scroll up")
		}
	})
}

func TestWheelHelpOverflowAndBackgroundBlocked(t *testing.T) {
	oldCfg := cfg
	t.Cleanup(func() { cfg = oldCfg })
	cfg = config.DefaultConfig()
	cfg.UI.Mouse = true
	g, err := gocui.NewGui(gocui.OutputSimulator, true)
	if err != nil {
		t.Fatal(err)
	}
	for _, spec := range []struct {
		name           string
		x0, y0, x1, y1 int
	}{
		{"tasks", 0, 0, 20, 8},
		{"details", 22, 0, 50, 8},
		{"statusBar", -1, 20, 79, 22},
	} {
		if _, err := g.SetView(spec.name, spec.x0, spec.y0, spec.x1, spec.y1, 0); err != nil && err != gocui.ErrUnknownView {
			t.Fatal(err)
		}
	}
	help, err := g.SetView("help", 5, 1, 40, 7, 0)
	if err != nil && err != gocui.ErrUnknownView {
		t.Fatal(err)
	}
	for i := range 30 {
		writelnThemed(help, fmt.Sprintf("help line %d", i))
	}
	if _, err := g.SetCurrentView("help"); err != nil {
		t.Fatal(err)
	}
	before := help.Buffer()
	if err := updateViews(g); err != nil {
		t.Fatal(err)
	}
	startOX, startOY := help.Origin()
	for range 8 {
		if err := handleMouseWheel(g, help, 1); err != nil {
			t.Fatal(err)
		}
	}
	_, oy := help.Origin()
	if oy <= startOY {
		t.Fatalf("help overflow wheel did not scroll origin: start=%d now=%d", startOY, oy)
	}
	if help.Buffer() != before {
		t.Fatal("help wheel changed text")
	}
	// Wheel over background while help is current is blocked.
	if err := handleMouseWheel(g, mustView(t, g, "tasks"), 1); err != nil {
		t.Fatal(err)
	}
	if _, oy2 := help.Origin(); oy2 != oy {
		t.Fatalf("background wheel changed help origin from %d to %d", oy, oy2)
	}
	_ = startOX
}

func mustView(t *testing.T, g *gocui.Gui, name string) *gocui.View {
	t.Helper()
	v, err := g.View(name)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func TestWheelModalAndPopupContainment(t *testing.T) {
	t.Run("modal background blocked direct and filter", func(t *testing.T) {
		oldCfg, oldMenu := cfg, taskMenu
		oldRoot, oldTasks, oldAll, oldCount, oldSel := tigoRoot, tasks, allTasks, allTasksCount, selectedTask
		oldSearch := searchQuery
		t.Cleanup(func() {
			cfg, taskMenu = oldCfg, oldMenu
			tigoRoot, tasks, allTasks, allTasksCount, selectedTask = oldRoot, oldTasks, oldAll, oldCount, oldSel
			searchQuery = oldSearch
		})
		cfg = config.DefaultConfig()
		cfg.UI.Mouse = true
		tigoRoot = t.TempDir()
		searchQuery = searchQueryType{}
		tasks = []*task.Task{{ID: "20260101-000001", Title: "One", Status: "OPEN"}, {ID: "20260101-000002", Title: "Two", Status: "OPEN"}}
		allTasksCount = 2
		selectedTask = 0
		taskMenu = contextMenuState{}

		g, err := gocui.NewGui(gocui.OutputSimulator, true)
		if err != nil {
			t.Fatal(err)
		}
		for _, spec := range []struct {
			name           string
			x0, y0, x1, y1 int
		}{
			{"tasks", 0, 0, 20, 8},
			{"details", 22, 0, 60, 8},
			{"sort", 25, 9, 55, 15},
		} {
			if _, err := g.SetView(spec.name, spec.x0, spec.y0, spec.x1, spec.y1, 0); err != nil && err != gocui.ErrUnknownView {
				t.Fatal(err)
			}
		}
		if _, err := g.SetCurrentView("sort"); err != nil {
			t.Fatal(err)
		}
		tasksView := mustView(t, g, "tasks")
		// Direct handler must block background tasks wheel while modal current.
		if err := handleMouseWheel(g, tasksView, 1); err != nil {
			t.Fatal(err)
		}
		if selectedTask != 0 {
			t.Fatalf("modal background direct wheel changed selection to %d", selectedTask)
		}
		// Filter must consume background wheel event.
		ev := &gocui.MouseEvent{View: tasksView, Key: gocui.MouseWheelDown}
		mouseEventFilter(g, ev)
		if !ev.Handled {
			t.Fatal("modal background wheel event was not consumed by filter")
		}
		// Wheel event on the modal view itself is not swept up by modal filter.
		sortView := mustView(t, g, "sort")
		ev2 := &gocui.MouseEvent{View: sortView, Key: gocui.MouseWheelDown}
		mouseEventFilter(g, ev2)
		if ev2.Handled {
			t.Fatal("modal view wheel event was consumed")
		}
	})

	t.Run("autocomplete popup priority", func(t *testing.T) {
		oldCfg, oldAC := cfg, ac
		oldMenu := taskMenu
		t.Cleanup(func() {
			cfg, ac = oldCfg, oldAC
			taskMenu = oldMenu
		})
		cfg = config.DefaultConfig()
		cfg.UI.Mouse = true
		taskMenu = contextMenuState{}
		g, err := gocui.NewGui(gocui.OutputSimulator, true)
		if err != nil {
			t.Fatal(err)
		}
		parent, err := g.SetView("commitBody", 1, 1, 40, 10, 0)
		if err != nil && err != gocui.ErrUnknownView {
			t.Fatal(err)
		}
		parent.Wrap = true
		parent.Editable = true
		writeThemed(parent, "base")
		if _, err := g.SetCurrentView("commitBody"); err != nil {
			t.Fatal(err)
		}
		background, err := g.SetView("tasks", 45, 1, 70, 10, 0)
		if err != nil && err != gocui.ErrUnknownView {
			t.Fatal(err)
		}
		ac = autoComplete{
			g:        g,
			active:   true,
			typ:      acTask,
			items:    []string{"a", "b", "c"},
			selected: 0,
			viewName: "commitBody",
		}
		acShow()
		av := mustView(t, g, "autoComplete")
		evBackground := &gocui.MouseEvent{View: background, Key: gocui.MouseWheelDown}
		mouseEventFilter(g, evBackground)
		if !evBackground.Handled {
			t.Fatal("background wheel under autocomplete was not consumed")
		}
		if err := handleMouseWheel(g, background, 1); err != nil {
			t.Fatal(err)
		}
		if ac.selected != 0 {
			t.Fatalf("background wheel changed autocomplete selection to %d", ac.selected)
		}
		evPopup := &gocui.MouseEvent{View: av, Key: gocui.MouseWheelDown}
		mouseEventFilter(g, evPopup)
		if evPopup.Handled {
			t.Fatal("autocomplete popup wheel was consumed")
		}
		if err := handleMouseWheel(g, av, 1); err != nil {
			t.Fatal(err)
		}
		if ac.selected != 1 {
			t.Fatalf("autocomplete popup wheel selected = %d, want 1", ac.selected)
		}
	})

	t.Run("context menu popup priority", func(t *testing.T) {
		oldCfg, oldMenu := cfg, taskMenu
		oldRoot, oldTasks, oldAll, oldCount, oldSel := tigoRoot, tasks, allTasks, allTasksCount, selectedTask
		t.Cleanup(func() {
			cfg, taskMenu = oldCfg, oldMenu
			tigoRoot, tasks, allTasks, allTasksCount, selectedTask = oldRoot, oldTasks, oldAll, oldCount, oldSel
		})
		cfg = config.DefaultConfig()
		cfg.UI.Mouse = true
		tigoRoot = t.TempDir()
		allTasks = nil
		allTasksCount = 2
		selectedTask = 0
		tasks = []*task.Task{{ID: "20260101-000001", Title: "One", Status: "OPEN"}, {ID: "20260101-000002", Title: "Two", Status: "OPEN"}}
		taskMenu = contextMenuState{
			Active: true,
			Kind:   "task",
			Items: []contextMenuItem{
				{Label: "Open", ActionID: "task-open"},
				{Label: "Edit", ActionID: "task-edit"},
				{Label: "Copy", ActionID: "task-copy"},
			},
			Selected: 0,
		}
		g, err := gocui.NewGui(gocui.OutputSimulator, true)
		if err != nil {
			t.Fatal(err)
		}
		tasksView, err := g.SetView("tasks", 0, 0, 20, 8, 0)
		if err != nil && err != gocui.ErrUnknownView {
			t.Fatal(err)
		}
		cm, err := g.SetView("contextMenu", 2, 2, 18, 7, 0)
		if err != nil && err != gocui.ErrUnknownView {
			t.Fatal(err)
		}
		evBackground := &gocui.MouseEvent{View: tasksView, Key: gocui.MouseWheelDown}
		mouseEventFilter(g, evBackground)
		if !evBackground.Handled {
			t.Fatal("background wheel under context menu was not consumed")
		}
		if err := handleMouseWheel(g, tasksView, 1); err != nil {
			t.Fatal(err)
		}
		if selectedTask != 0 || taskMenu.Selected != 0 {
			t.Fatalf("background wheel mutated task=%d menu=%d", selectedTask, taskMenu.Selected)
		}
		if err := handleMouseWheel(g, cm, 1); err != nil {
			t.Fatal(err)
		}
		if taskMenu.Selected != 1 || selectedTask != 0 {
			t.Fatalf("menu wheel selected=%d task=%d, want menu=1 task=0", taskMenu.Selected, selectedTask)
		}
	})
}

func TestWheelMouseDisabled(t *testing.T) {
	oldCfg := cfg
	oldMenu := taskMenu
	oldAC := ac
	oldBranches, oldCurrent, oldSelectedBranch := branches, currentBranch, selectedBranch
	oldCommit := commitFiles
	oldRoot, oldTasks, oldAll, oldCount, oldSel := tigoRoot, tasks, allTasks, allTasksCount, selectedTask
	t.Cleanup(func() {
		cfg, taskMenu, ac = oldCfg, oldMenu, oldAC
		branches, currentBranch, selectedBranch = oldBranches, oldCurrent, oldSelectedBranch
		commitFiles = oldCommit
		tigoRoot, tasks, allTasks, allTasksCount, selectedTask = oldRoot, oldTasks, oldAll, oldCount, oldSel
	})
	cfg = config.DefaultConfig()
	cfg.UI.Mouse = false
	taskMenu = contextMenuState{Active: true, Kind: "task", Items: []contextMenuItem{{Label: "Open", ActionID: "task-open"}, {Label: "Edit", ActionID: "task-edit"}}}
	ac = autoComplete{active: true, items: []string{"a", "b"}, selected: 0}
	branches = []string{"a", "b", "c"}
	selectedBranch = 0
	commitFiles = []commitFileItem{{path: "a", selected: true}, {path: "b", selected: true}}

	g, err := gocui.NewGui(gocui.OutputSimulator, true)
	if err != nil {
		t.Fatal(err)
	}
	views := map[string]string{
		"tasks":                 "tasks",
		"branches":              "branches",
		"commitFiles":           "commitFiles",
		"autoComplete":          "autoComplete",
		"taskDialogDescription": "taskDialogDescription",
		"commitBody":            "commitBody",
		"messageBox":            "messageBox",
		"help":                  "help",
	}
	viewsBy := map[string]*gocui.View{}
	for name := range views {
		v, err := g.SetView(name, 1, 1, 30, 8, 0)
		if err != nil && err != gocui.ErrUnknownView {
			t.Fatal(err)
		}
		v.Editable = name == "taskDialogDescription" || name == "commitBody"
		v.Wrap = v.Editable
		v.WriteString("line0\nline1\nline2\nline3\nline4\nline5\nline6\nline7\n")
		viewsBy[name] = v
	}
	for name, v := range viewsBy {
		ev := &gocui.MouseEvent{View: v, Key: gocui.MouseWheelDown}
		mouseEventFilter(g, ev)
		if !ev.Handled {
			t.Fatalf("disabled mouse wheel event for %s was not consumed", name)
		}
		if err := handleMouseWheel(g, v, 1); err != nil {
			t.Fatalf("%s wheel: %v", name, err)
		}
	}
	if taskMenu.Selected != 0 {
		t.Fatal("disabled wheel changed context menu selection")
	}
	if ac.selected != 0 {
		t.Fatal("disabled wheel changed autocomplete selection")
	}
	if selectedBranch != 0 {
		t.Fatal("disabled wheel changed branch selection")
	}
	for _, item := range commitFiles {
		if !item.selected {
			t.Fatal("disabled wheel changed commit selection")
		}
	}
	for name, v := range viewsBy {
		if name == "taskDialogDescription" || name == "commitBody" {
			if cx, cy := v.Cursor(); cx != 0 || cy != 0 {
				t.Fatalf("disabled wheel moved %s cursor to %d,%d", name, cx, cy)
			}
		}
	}
}
