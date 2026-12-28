package ui

import (
	"strings"
	"testing"

	"github.com/MPCodeWriter21/Tigo/internal/gocui"
	"github.com/gdamore/tcell/v2"

	"github.com/MPCodeWriter21/Tigo/internal/config"
)

func hoverMenuLayout(g *gocui.Gui) error {
	maxX, maxY := g.Size()
	for _, spec := range []struct {
		name           string
		x0, y0, x1, y1 int
	}{
		{"tasks", 0, 0, maxX / 3, maxY - 2},
		{"details", maxX/3 + 1, 0, maxX - 1, maxY / 2},
		{"logs", maxX/3 + 1, maxY/2 + 1, maxX - 1, maxY - 2},
		{"statusBar", -1, maxY - 2, maxX, maxY},
	} {
		if _, err := g.SetView(spec.name, spec.x0, spec.y0, spec.x1, spec.y1, 0); err != nil && err != gocui.ErrUnknownView {
			return err
		}
	}
	if _, err := g.SetCurrentView("tasks"); err != nil {
		return err
	}
	return updateViews(g)
}

func sendHoverAt(ts *gocui.TestingScreen, v *gocui.View, cellX, cellY int) {
	x0, y0, _, _ := v.Dimensions()
	ts.SendMouseSync(x0+1+cellX, y0+1+cellY, tcell.ButtonNone, tcell.ModNone)
}

func TestContextMenuHoverSelectionAndDisabled(t *testing.T) {
	setupActionBarGlobals(t)
	g, ts := newSimGui(t, hoverMenuLayout, func(g *gocui.Gui) error {
		return initMouseBindings(g)
	})
	tasksView, _ := g.View("tasks")
	tx0, ty0, _, _ := tasksView.Dimensions()
	ts.SendMouseSync(tx0+2, ty0+1, tcell.ButtonSecondary, tcell.ModNone)
	ts.SendMouseSync(tx0+2, ty0+1, tcell.ButtonNone, tcell.ModNone)
	if !taskMenu.Active || taskMenu.Kind != "task" {
		t.Fatalf("task context menu not active: %+v", taskMenu)
	}
	cm, err := g.View("contextMenu")
	if err != nil {
		t.Fatal(err)
	}
	if taskMenu.Selected != 0 {
		t.Fatalf("initial selection = %d, want 0", taskMenu.Selected)
	}

	// Hover an enabled row: selection changes and redraws, no action fires.
	sendHoverAt(ts, cm, 1, 2)
	if taskMenu.Selected != 2 {
		t.Fatalf("hover row 2 selection = %d, want 2", taskMenu.Selected)
	}
	line, _ := cm.Line(2)
	if !strings.HasPrefix(line, "> ") {
		t.Fatalf("selected row 2 line = %q, want > prefix", line)
	}
	line0, _ := cm.Line(0)
	if !strings.HasPrefix(line0, "  ") {
		t.Fatalf("unselected row 0 line = %q, want two-space prefix", line0)
	}
	if g.CurrentView() == nil || g.CurrentView().Name() != "contextMenu" {
		t.Fatalf("hover changed focus to %v", g.CurrentView())
	}
	if _, err := g.View("taskDialogTitle"); err == nil {
		t.Fatal("hover executed an action")
	}

	// Row 4 is Undo Delete and disabled when trash is empty.
	if !taskMenu.Items[4].Disabled {
		t.Fatal("expected Undo Delete to be disabled")
	}
	sendHoverAt(ts, cm, 1, 4)
	if taskMenu.Selected != 2 {
		t.Fatalf("hover over disabled row changed selection to %d, want 2", taskMenu.Selected)
	}
	line4, _ := cm.Line(4)
	if strings.HasPrefix(line4, "> ") {
		t.Fatalf("disabled row rendered as selected: %q", line4)
	}

	// Hover Delete (last row): selection updates, action still does not run.
	sendHoverAt(ts, cm, 1, len(taskMenu.Items)-1)
	if taskMenu.Selected != len(taskMenu.Items)-1 {
		t.Fatalf("hover last row selection = %d, want %d", taskMenu.Selected, len(taskMenu.Items)-1)
	}
	if _, err := g.View("deleteDialog"); err == nil {
		t.Fatal("hover over Delete opened delete dialog")
	}

	// Moving the pointer off the menu leaves the last valid selection.
	sendHoverAt(ts, tasksView, 1, 0)
	if taskMenu.Selected != len(taskMenu.Items)-1 {
		t.Fatalf("moving off menu changed selection to %d", taskMenu.Selected)
	}
	if !taskMenu.Active {
		t.Fatal("hover closed the menu")
	}

	// Hover over empty space inside the menu (no item row) does nothing.
	cm, _ = g.View("contextMenu")
	_, _, _, y1 := cm.Dimensions()
	ts.SendMouseSync(1, y1, tcell.ButtonNone, tcell.ModNone)
	if taskMenu.Selected != len(taskMenu.Items)-1 {
		t.Fatalf("hover on empty space changed selection to %d", taskMenu.Selected)
	}

	// Arrow keys still work, skipping disabled rows.
	ts.SendKeySync(gocui.KeyArrowUp)
	if taskMenu.Selected != 3 {
		t.Fatalf("ArrowUp selection = %d, want 3 (skip disabled 4)", taskMenu.Selected)
	}
	// Wheel still works over the menu.
	sendHoverAt(ts, cm, 1, 3)
	ts.SendMouseSync(func() int { x0, _, _, _ := cm.Dimensions(); return x0 + 2 }(),
		func() int { _, y0, _, _ := cm.Dimensions(); return y0 + 1 + 3 }(),
		tcell.WheelDown, tcell.ModNone)
	if taskMenu.Selected != 5 {
		t.Fatalf("wheel down selection = %d, want 5", taskMenu.Selected)
	}
}

func TestContextMenuHoverDetailsMenuAndEdgeAnchor(t *testing.T) {
	setupActionBarGlobals(t)
	g, ts := newSimGui(t, func(g *gocui.Gui) error {
		if err := hoverMenuLayout(g); err != nil {
			return err
		}
		details, _ := g.View("details")
		if _, err := g.SetCurrentView("details"); err != nil {
			return err
		}
		if err := updateViews(g); err != nil {
			return err
		}
		target, ok := resolveDetailsTarget(details, tasks[0], len("Title: ")+1, 1)
		if !ok {
			t.Fatalf("resolve details title target failed")
		}
		maxX, maxY := g.Size()
		return openDetailsContextMenu(g, maxX-1, maxY-1, target)
	}, func(g *gocui.Gui) error {
		return initMouseBindings(g)
	})
	if !taskMenu.Active || taskMenu.Kind != "details" || len(taskMenu.Items) != 2 {
		t.Fatalf("details menu state = %+v", taskMenu)
	}
	cm, err := g.View("contextMenu")
	if err != nil {
		t.Fatal(err)
	}
	maxX, maxY := g.Size()
	if cm == nil || taskMenu.ViewX1 > maxX-1 || taskMenu.ViewY1 > maxY-1 {
		t.Fatalf("edge menu extents = (%d,%d)-(%d,%d)",
			taskMenu.ViewX, taskMenu.ViewY, taskMenu.ViewX1, taskMenu.ViewY1)
	}
	// Editable details menu has Copy and Edit; hover row 1 selects Edit.
	sendHoverAt(ts, cm, 1, 1)
	if taskMenu.Selected != 1 || taskMenu.Items[1].Label != "Edit" {
		t.Fatalf("details hover selection = %d items=%+v", taskMenu.Selected, taskMenu.Items)
	}
	if _, err := g.View("taskDialogTitle"); err == nil {
		t.Fatal("details hover opened task editor")
	}
	// Hover back row 0 selects Copy.
	sendHoverAt(ts, cm, 1, 0)
	if taskMenu.Selected != 0 {
		t.Fatalf("details hover row 0 selection = %d, want 0", taskMenu.Selected)
	}
}

func TestContextMenuHoverSingleItemMenu(t *testing.T) {
	setupActionBarGlobals(t)
	g, ts := newSimGui(t, func(g *gocui.Gui) error {
		if err := hoverMenuLayout(g); err != nil {
			return err
		}
		details, _ := g.View("details")
		if _, err := g.SetCurrentView("details"); err != nil {
			return err
		}
		if err := updateViews(g); err != nil {
			return err
		}
		target, ok := resolveDetailsTarget(details, tasks[0], len("ID: ")+1, 0)
		if !ok || target.Editable {
			t.Fatalf("ID target = %+v ok=%v", target, ok)
		}
		return openDetailsContextMenu(g, 0, 0, target)
	}, func(g *gocui.Gui) error {
		return initMouseBindings(g)
	})
	if len(taskMenu.Items) != 1 || taskMenu.Items[0].Label != "Copy" {
		t.Fatalf("single item menu = %+v", taskMenu.Items)
	}
	cm, _ := g.View("contextMenu")
	sendHoverAt(ts, cm, 1, 0)
	if taskMenu.Selected != 0 {
		t.Fatalf("single item hover selection = %d, want 0", taskMenu.Selected)
	}
	// A row beyond the item count in the menu view never selects out of range.
	sendHoverAt(ts, cm, 1, 3)
	if taskMenu.Selected != 0 {
		t.Fatalf("out-of-range hover changed selection to %d", taskMenu.Selected)
	}
}

func TestContextMenuHoverMouseDisabled(t *testing.T) {
	oldCfg, oldMenu := cfg, taskMenu
	t.Cleanup(func() {
		cfg, taskMenu = oldCfg, oldMenu
	})
	cfg = configDefaultForMouseTest()
	cfg.UI.Mouse = false
	g, err := gocui.NewGui(gocui.OutputSimulator, true)
	if err != nil {
		t.Fatal(err)
	}
	v, err := g.SetView("contextMenu", 0, 0, 20, 8, 0)
	if err != nil && err != gocui.ErrUnknownView {
		t.Fatal(err)
	}
	if _, err := g.SetCurrentView("contextMenu"); err != nil {
		t.Fatal(err)
	}
	taskMenu = contextMenuState{
		Active: true,
		Kind:   "task",
		Items: []contextMenuItem{
			{Label: "Open", ActionID: "task-open"},
			{Label: "Edit", ActionID: "task-edit"},
		},
		Selected: 0,
	}
	if err := contextMenuMouseMotion(g, v); err != nil {
		t.Fatal(err)
	}
	if taskMenu.Selected != 0 {
		t.Fatalf("disabled mouse hover changed selection to %d", taskMenu.Selected)
	}
}

func configDefaultForMouseTest() *config.TigoConfig {
	return config.DefaultConfig()
}
