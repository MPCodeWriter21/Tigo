package ui

import (
	"sync"
	"testing"

	"github.com/MPCodeWriter21/Tigo/internal/gocui"
	"github.com/gdamore/tcell/v2"

	"github.com/MPCodeWriter21/Tigo/internal/config"
)

func newSimGui(t *testing.T, layout func(*gocui.Gui) error, setup func(*gocui.Gui) error) (*gocui.Gui, *gocui.TestingScreen) {
	t.Helper()
	g, err := gocui.NewGui(gocui.OutputSimulator, true)
	if err != nil {
		t.Fatalf("NewGui: %v", err)
	}
	g.Cursor = true
	g.Mouse = true
	var once sync.Once
	var layoutErr error
	g.SetManagerFunc(func(g *gocui.Gui) error {
		once.Do(func() { layoutErr = layout(g) })
		return layoutErr
	})
	if setup != nil {
		if err := setup(g); err != nil {
			t.Fatalf("setup: %v", err)
		}
	}
	ts := g.GetTestingScreen()
	stop := ts.StartGui()
	t.Cleanup(func() { stop() })
	return g, &ts
}

func TestPassiveMouseMotionDoesNotMutateViews(t *testing.T) {
	oldCfg := cfg
	oldTheme := activeTheme
	t.Cleanup(func() {
		cfg = oldCfg
		activeTheme = oldTheme
	})
	cfg = config.DefaultConfig()
	cfg.UI.Mouse = true

	names := []string{
		"tasks", "details", "logs", "settings", "sort", "commitFiles", "branches",
		"taskDialogTitle", "taskDialogDescription", "taskDialogPriority", "taskDialogDueDate", "taskDialogTags",
		"search", "settingsInput", "commitSubject", "commitBody", "contextMenu", "autoComplete",
	}
	var hovered, clicked int
	var clickedCursor [2]int

	g, ts := newSimGui(t, func(g *gocui.Gui) error {
		const cols, rows = 6, 3
		i := 0
		for _, name := range names {
			col, row := i%cols, i/cols
			x0 := 1 + col*13
			y0 := 1 + row*7
			v, err := g.SetView(name, x0, y0, x0+11, y0+5, 0)
			if err != nil && err != gocui.ErrUnknownView {
				return err
			}
			v.Wrap = name == "details" || name == "taskDialogDescription" || name == "commitBody"
			v.Editable = name == "taskDialogTitle" || name == "taskDialogDescription" ||
				name == "taskDialogPriority" || name == "taskDialogDueDate" || name == "taskDialogTags" ||
				name == "search" || name == "settingsInput" || name == "commitSubject" || name == "commitBody"
			if v.Editable {
				v.Editor = gocui.EditorFunc(oneLineEditor)
			}
			v.WriteString("abcdefgh\nijklmnop\nqrstuvwx\n")
			v.SetOrigin(1, 1)
			v.SetCursor(2, 1)
			if name == "tasks" {
				if _, err := g.SetCurrentView(name); err != nil {
					return err
				}
			}
			i++
		}
		probe, err := g.SetView("probe", 1, 22, 18, 24, 0)
		if err != nil && err != gocui.ErrUnknownView {
			return err
		}
		probe.WriteString("probe line")
		probe.SetOrigin(1, 0)
		probe.SetCursor(1, 0)
		return nil
	}, func(g *gocui.Gui) error {
		if err := initMouseBindings(g); err != nil {
			return err
		}
		if err := g.SetKeybinding("probe", gocui.MouseLeft, gocui.ModNone, func(g *gocui.Gui, v *gocui.View) error {
			clicked++
			cx, cy := v.Cursor()
			clickedCursor = [2]int{cx, cy}
			_, err := g.SetCurrentView(v.Name())
			return err
		}); err != nil {
			return err
		}
		return g.SetKeybinding("logs", gocui.MouseMotion, gocui.ModNone, func(g *gocui.Gui, v *gocui.View) error {
			hovered++
			return nil
		})
	})

	for _, name := range names {
		v, err := g.View(name)
		if err != nil {
			t.Fatalf("view %s missing: %v", name, err)
		}
		beforeX, beforeY := v.Cursor()
		beforeOX, beforeOY := v.Origin()
		beforeBuf := v.Buffer()
		x0, y0, _, _ := v.Dimensions()
		ts.SendMouseSync(x0+4, y0+2, tcell.ButtonNone, tcell.ModNone)
		afterX, afterY := v.Cursor()
		afterOX, afterOY := v.Origin()
		if afterX != beforeX || afterY != beforeY || afterOX != beforeOX || afterOY != beforeOY || v.Buffer() != beforeBuf {
			t.Fatalf("motion over %s mutated state: cursor %d,%d -> %d,%d origin %d,%d -> %d,%d",
				name, beforeX, beforeY, afterX, afterY, beforeOX, beforeOY, afterOX, afterOY)
		}
	}
	if hovered != 1 {
		t.Fatalf("hover binding calls = %d, want 1", hovered)
	}
	if clicked != 0 {
		t.Fatalf("left-click handler fired %d times on motion, want 0", clicked)
	}
	if g.CurrentView() == nil || g.CurrentView().Name() != "tasks" {
		t.Fatalf("current view = %v, want tasks", g.CurrentView())
	}

	// A real click still places the cursor before running the handler.
	probeView, _ := g.View("probe")
	tx0, ty0, _, _ := probeView.Dimensions()
	ts.SendMouseSync(tx0+5, ty0+1, tcell.ButtonPrimary, tcell.ModNone)
	ts.SendMouseSync(tx0+5, ty0+1, tcell.ButtonNone, tcell.ModNone)
	if clicked != 1 {
		t.Fatalf("left-click handler calls = %d, want 1", clicked)
	}
	if clickedCursor != [2]int{4, 0} {
		t.Fatalf("click cursor = %v, want [4 0]", clickedCursor)
	}
	if g.CurrentView() == nil || g.CurrentView().Name() != "probe" {
		t.Fatalf("current view after click = %v, want probe", g.CurrentView())
	}
}

func TestPassiveMotionLeavesTypingCaretAndKeyboardSelection(t *testing.T) {
	oldCfg := cfg
	oldTheme := activeTheme
	t.Cleanup(func() {
		cfg = oldCfg
		activeTheme = oldTheme
	})
	cfg = config.DefaultConfig()
	cfg.UI.Mouse = true

	g, ts := newSimGui(t, func(g *gocui.Gui) error {
		v, err := g.SetView("taskDialogTitle", 1, 1, 20, 3, 0)
		if err != nil && err != gocui.ErrUnknownView {
			return err
		}
		v.Title = "Title"
		v.Editable = true
		v.Editor = gocui.EditorFunc(oneLineEditor)
		v.WriteString("abc")
		v.SetCursor(1, 0)
		if _, err := g.SetCurrentView("taskDialogTitle"); err != nil {
			return err
		}
		return nil
	}, func(g *gocui.Gui) error {
		return initMouseBindings(g)
	})
	v, _ := g.View("taskDialogTitle")
	ts.SendMouseSync(15, 2, tcell.ButtonNone, tcell.ModNone)
	if cx, cy := v.Cursor(); cx != 1 || cy != 0 {
		t.Fatalf("cursor after hover = %d,%d, want 1,0", cx, cy)
	}
	ts.SendStringAsKeys("x")
	ts.WaitSync()
	if got := v.Buffer(); got != "axbc" {
		t.Fatalf("buffer after typing = %q, want %q", got, "axbc")
	}
	if cx, cy := v.Cursor(); cx != 2 || cy != 0 {
		t.Fatalf("caret after typing = %d,%d, want 2,0", cx, cy)
	}
}

func TestMouseDisabledMakesMotionAndClicksInert(t *testing.T) {
	oldCfg := cfg
	oldTheme := activeTheme
	t.Cleanup(func() {
		cfg = oldCfg
		activeTheme = oldTheme
	})
	cfg = config.DefaultConfig()
	cfg.UI.Mouse = false

	var hovered, clicked int
	g, ts := newSimGui(t, func(g *gocui.Gui) error {
		v, err := g.SetView("tasks", 1, 1, 20, 6, 0)
		if err != nil && err != gocui.ErrUnknownView {
			return err
		}
		v.WriteString("one\ntwo\nthree\n")
		v.SetCursor(0, 0)
		_, err = g.SetCurrentView("tasks")
		return err
	}, func(g *gocui.Gui) error {
		if err := initMouseBindings(g); err != nil {
			return err
		}
		if err := g.SetKeybinding("tasks", gocui.MouseLeft, gocui.ModNone, func(g *gocui.Gui, v *gocui.View) error {
			clicked++
			return nil
		}); err != nil {
			return err
		}
		return g.SetKeybinding("tasks", gocui.MouseMotion, gocui.ModNone, func(g *gocui.Gui, v *gocui.View) error {
			hovered++
			return nil
		})
	})
	v, _ := g.View("tasks")
	ts.SendMouseSync(5, 3, tcell.ButtonNone, tcell.ModNone)
	ts.SendMouseSync(5, 3, tcell.ButtonPrimary, tcell.ModNone)
	ts.SendMouseSync(5, 3, tcell.ButtonNone, tcell.ModNone)
	if hovered != 0 || clicked != 0 {
		t.Fatalf("mouse-disabled handlers ran: hover=%d click=%d", hovered, clicked)
	}
	if cx, cy := v.Cursor(); cx != 0 || cy != 0 {
		t.Fatalf("mouse-disabled cursor = %d,%d, want 0,0", cx, cy)
	}
}
