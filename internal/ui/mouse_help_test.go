package ui

import (
	"strings"
	"testing"

	"github.com/awesome-gocui/gocui"
	"github.com/gdamore/tcell/v2"

	"github.com/MPCodeWriter21/Tigo/internal/config"
	"github.com/MPCodeWriter21/Tigo/pkg/task"
)

type helpOriginState struct {
	cx, cy int
	ox, oy int
	cursor bool
}

func setupHelpMouseSim(t *testing.T, originName string, mouse bool, open bool) (*gocui.Gui, *gocui.TestingScreen, *gocui.View, helpOriginState) {
	t.Helper()
	oldCfg, oldRoot := cfg, tigoRoot
	oldTasks, oldAll, oldCount, oldSelected := tasks, allTasks, allTasksCount, selectedTask
	oldSearch, oldMenu := searchQuery, taskMenu
	oldHelp := helpPopupState
	t.Cleanup(func() {
		cfg, tigoRoot = oldCfg, oldRoot
		tasks, allTasks, allTasksCount, selectedTask = oldTasks, oldAll, oldCount, oldSelected
		searchQuery, taskMenu = oldSearch, oldMenu
		helpPopupState = oldHelp
	})

	root := t.TempDir()
	tigoRoot = root
	cfg = config.DefaultConfig()
	cfg.UI.Mouse = mouse
	cfg.ShowClosed = true
	searchQuery = searchQueryType{}
	taskMenu = contextMenuState{}
	helpPopupState = helpPopupStateType{}
	tasks = []*task.Task{{
		ID:          "20260101-000001",
		Title:       "Alpha Task",
		Status:      "OPEN",
		Priority:    50,
		Description: "first line\nsecond line",
	}}
	allTasks = append([]*task.Task(nil), tasks...)
	allTasksCount = 1
	selectedTask = 0

	var origin *gocui.View
	var before helpOriginState
	g, ts := newSimGui(t, func(g *gocui.Gui) error {
		for _, spec := range []struct {
			name           string
			x0, y0, x1, y1 int
		}{
			{"tasks", 0, 0, 22, 10},
			{"details", 24, 0, 60, 10},
			{"logs", 24, 12, 60, 18},
			{"statusBar", -1, 20, 79, 22},
		} {
			if _, err := g.SetView(spec.name, spec.x0, spec.y0, spec.x1, spec.y1, 0); err != nil && err != gocui.ErrUnknownView {
				return err
			}
		}
		origin, _ = g.View(originName)
		if _, err := g.SetCurrentView(originName); err != nil {
			return err
		}
		if originName == "details" {
			_ = origin.SetCursor(0, 1)
		}
		g.Cursor = true
		if err := updateViews(g); err != nil {
			return err
		}
		_, cy := origin.Cursor()
		_, oy := origin.Origin()
		cx, _ := origin.Cursor()
		ox, _ := origin.Origin()
		before = helpOriginState{cx: cx, cy: cy, ox: ox, oy: oy, cursor: g.Cursor}
		if open {
			return promptHelpKeybindings(g, origin)
		}
		return nil
	}, func(g *gocui.Gui) error {
		return initMouseBindings(g)
	})
	return g, ts, origin, before
}

func helpLineWithClose(t *testing.T, g *gocui.Gui) (*gocui.View, int, int) {
	t.Helper()
	footer, err := g.View("helpFooter")
	if err != nil {
		t.Fatal(err)
	}
	lines := footer.BufferLines()
	for i, line := range lines {
		plain := stripANSI(line)
		if idx := strings.Index(plain, "[Close]"); idx >= 0 {
			col := displayWidth(plain[:idx])
			return footer, i, col
		}
	}
	t.Fatalf("no [Close] control found in help footer lines: %#v", lines)
	return footer, 0, 0
}

func clickHelpCell(t *testing.T, hv *gocui.View, ts *gocui.TestingScreen, cellX, cellY int) {
	t.Helper()
	x0, y0, _, _ := hv.Dimensions()
	x := x0 + 1 + cellX
	y := y0 + 1 + cellY
	ts.SendMouseSync(x, y, tcell.ButtonPrimary, tcell.ModNone)
	ts.SendMouseSync(x, y, tcell.ButtonNone, tcell.ModNone)
}

func TestHelpMouseInsideContentRetainsPopup(t *testing.T) {
	g, ts, origin, before := setupHelpMouseSim(t, "details", true, true)
	hv, err := g.View("help")
	if err != nil {
		t.Fatal(err)
	}
	footer, err := g.View("helpFooter")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(footer.Buffer(), "[Close]") {
		t.Fatal("mouse-enabled help missing Close control")
	}
	// Click inside content (not the Close control).
	clickHelpCell(t, hv, ts, 2, 3)
	if _, err := g.View("help"); err != nil {
		t.Fatal("clicking help content dismissed popup")
	}
	if cur := g.CurrentView(); cur == nil || cur.Name() != "help" {
		t.Fatalf("content click changed focus to %v", cur)
	}
	// Clicking the help text after the Close token on its line also retains.
	footer, closeLine, closeCol := helpLineWithClose(t, g)
	clickHelpCell(t, footer, ts, closeCol+len("[Close]  Close help"), closeLine)
	if _, err := g.View("help"); err != nil {
		t.Fatal("clicking Close line text outside token dismissed popup")
	}
	// Wheel scrolling still works and leaves popup open.
	if err := handleMouseWheel(g, hv, 1); err != nil {
		t.Fatal(err)
	}
	if _, err := g.View("help"); err != nil {
		t.Fatal("wheel closed help popup")
	}
	// Esc still closes and restores the details origin/cursor state.
	ts.SendKeySync(gocui.KeyEsc)
	if _, err := g.View("help"); err == nil {
		t.Fatal("Esc did not close help popup")
	}
	if cur := g.CurrentView(); cur == nil || cur.Name() != "details" {
		t.Fatalf("after Esc focus = %v, want details", cur)
	}
	if cx, cy := origin.Cursor(); cx != before.cx || cy != before.cy {
		t.Fatalf("origin cursor = %d,%d, want %d,%d", cx, cy, before.cx, before.cy)
	}
	if ox, oy := origin.Origin(); ox != before.ox || oy != before.oy {
		t.Fatalf("origin scroll = %d,%d, want %d,%d", ox, oy, before.ox, before.oy)
	}
	if g.Cursor != before.cursor {
		t.Fatalf("terminal cursor = %v, want %v", g.Cursor, before.cursor)
	}
}

func TestHelpMouseCloseControlAndOutsideClick(t *testing.T) {
	t.Run("close chip", func(t *testing.T) {
		g, ts, origin, before := setupHelpMouseSim(t, "details", true, true)
		footer, line, col := helpLineWithClose(t, g)
		clickHelpCell(t, footer, ts, col+1, line)
		if _, err := g.View("help"); err == nil {
			t.Fatal("Close chip did not close help")
		}
		if cur := g.CurrentView(); cur == nil || cur.Name() != "details" {
			t.Fatalf("focus after Close chip = %v, want details", cur)
		}
		if cx, cy := origin.Cursor(); cx != before.cx || cy != before.cy {
			t.Fatalf("details cursor = %d,%d, want %d,%d", cx, cy, before.cx, before.cy)
		}
		if ox, oy := origin.Origin(); ox != before.ox || oy != before.oy {
			t.Fatalf("details origin = %d,%d, want %d,%d", ox, oy, before.ox, before.oy)
		}
		if g.Cursor != before.cursor {
			t.Fatalf("cursor visibility = %v, want %v", g.Cursor, before.cursor)
		}
	})

	t.Run("outside click", func(t *testing.T) {
		g, ts, origin, before := setupHelpMouseSim(t, "details", true, true)
		tasksView, _ := g.View("tasks")
		tx0, ty0, _, _ := tasksView.Dimensions()
		ts.SendMouseSync(tx0+2, ty0+1, tcell.ButtonPrimary, tcell.ModNone)
		ts.SendMouseSync(tx0+2, ty0+1, tcell.ButtonNone, tcell.ModNone)
		if _, err := g.View("help"); err == nil {
			t.Fatal("outside click did not close help")
		}
		if cur := g.CurrentView(); cur == nil || cur.Name() != "details" {
			t.Fatalf("focus after outside click = %v, want details", cur)
		}
		if cx, cy := origin.Cursor(); cx != before.cx || cy != before.cy {
			t.Fatalf("details cursor = %d,%d, want %d,%d", cx, cy, before.cx, before.cy)
		}
		if ox, oy := origin.Origin(); ox != before.ox || oy != before.oy {
			t.Fatalf("details origin = %d,%d, want %d,%d", ox, oy, before.ox, before.oy)
		}
		if g.Cursor != before.cursor {
			t.Fatalf("cursor visibility = %v, want %v", g.Cursor, before.cursor)
		}
	})

	t.Run("Enter closes", func(t *testing.T) {
		g, ts, origin, before := setupHelpMouseSim(t, "tasks", true, true)
		if _, err := g.View("help"); err != nil {
			t.Fatal("help did not open")
		}
		ts.SendKeySync(gocui.KeyEnter)
		if _, err := g.View("help"); err == nil {
			t.Fatal("Enter did not close help")
		}
		if cur := g.CurrentView(); cur == nil || cur.Name() != "tasks" {
			t.Fatalf("focus after Enter = %v, want tasks", cur)
		}
		if cx, cy := origin.Cursor(); cx != before.cx || cy != before.cy {
			t.Fatalf("tasks cursor = %d,%d, want %d,%d", cx, cy, before.cx, before.cy)
		}
		if g.Cursor != before.cursor {
			t.Fatalf("cursor visibility = %v, want %v", g.Cursor, before.cursor)
		}
	})
}

func TestHelpMouseDisabled(t *testing.T) {
	g, ts, origin, before := setupHelpMouseSim(t, "details", false, true)
	hv, err := g.View("help")
	if err != nil {
		t.Fatal("help did not open with mouse disabled")
	}
	footer, err := g.View("helpFooter")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(footer.Buffer(), "[Close]") || strings.Contains(hv.Buffer(), "[Close]") {
		t.Fatal("mouse-disabled help shows clickable Close control")
	}
	// Mouse clicks are inert in disabled mode and do not close help.
	clickHelpCell(t, hv, ts, 2, 3)
	if _, err := g.View("help"); err != nil {
		t.Fatal("disabled inside click closed help")
	}
	tasksView, _ := g.View("tasks")
	tx0, ty0, _, _ := tasksView.Dimensions()
	ts.SendMouseSync(tx0+2, ty0+1, tcell.ButtonPrimary, tcell.ModNone)
	ts.SendMouseSync(tx0+2, ty0+1, tcell.ButtonNone, tcell.ModNone)
	if _, err := g.View("help"); err != nil {
		t.Fatal("disabled outside click closed help")
	}
	// Keyboard close still works.
	ts.SendKeySync(gocui.KeyEsc)
	if _, err := g.View("help"); err == nil {
		t.Fatal("Esc did not close help with mouse disabled")
	}
	if cur := g.CurrentView(); cur == nil || cur.Name() != "details" {
		t.Fatalf("focus after disabled help close = %v, want details", cur)
	}
	if cx, cy := origin.Cursor(); cx != before.cx || cy != before.cy {
		t.Fatalf("details cursor = %d,%d, want %d,%d", cx, cy, before.cx, before.cy)
	}
}
