package ui

import (
	"testing"

	"github.com/MPCodeWriter21/Tigo/internal/gocui"
	"github.com/gdamore/tcell/v2"

	"github.com/MPCodeWriter21/Tigo/internal/config"
)

func setupMouseGlobals(t *testing.T) func() {
	t.Helper()
	oldCfg := cfg
	oldTheme := activeTheme
	oldChips := activeActionChips
	oldSelected := selectedTask
	oldMenu := taskMenu
	t.Cleanup(func() {
		cfg = oldCfg
		activeTheme = oldTheme
		activeActionChips = oldChips
		selectedTask = oldSelected
		taskMenu = oldMenu
	})
	cfg = config.DefaultConfig()
	cfg.UI.Mouse = true
	return func() {}
}

func modalTestLayout(modalView string) func(*gocui.Gui) error {
	return func(g *gocui.Gui) error {
		views := []struct {
			name           string
			x0, y0, x1, y1 int
		}{
			{"tasks", 0, 0, 20, 5},
			{"details", 22, 0, 60, 5},
			{"logs", 0, 6, 20, 10},
			{"statusBar", -1, 20, 79, 22},
		}
		for _, spec := range views {
			if _, err := g.SetView(spec.name, spec.x0, spec.y0, spec.x1, spec.y1, 0); err != nil && err != gocui.ErrUnknownView {
				return err
			}
		}
		mv, err := g.SetView(modalView, 30, 10, 55, 16, 0)
		if err != nil && err != gocui.ErrUnknownView {
			return err
		}
		mv.WriteString("modal content\n")
		if _, err := g.SetCurrentView(modalView); err != nil {
			return err
		}
		return nil
	}
}

func TestModalTrapsBackgroundMouseClicks(t *testing.T) {
	setupMouseGlobals(t)
	modals := []struct {
		name string
		view string
	}{
		{"task dialog", "taskDialogTitle"},
		{"settings", "settings"},
		{"settings input", "settingsInput"},
		{"commit", "commitFiles"},
		{"branch", "branches"},
		{"sort", "sort"},
		{"delete confirm", "deleteDialog"},
		{"message box", "messageBox"},
	}
	for _, modal := range modals {
		t.Run(modal.name, func(t *testing.T) {
			backgroundClicks := 0
			g, ts := newSimGui(t, modalTestLayout(modal.view), func(g *gocui.Gui) error {
				for _, bg := range []string{"tasks", "details", "logs"} {
					name := bg
					if err := g.SetKeybinding(name, gocui.MouseLeft, gocui.ModNone, func(g *gocui.Gui, v *gocui.View) error {
						backgroundClicks++
						selectedTask = 42
						_, err := g.SetCurrentView(name)
						return err
					}); err != nil {
						return err
					}
				}
				if err := initMouseBindings(g); err != nil {
					return err
				}
				activeActionChips = []actionChip{{Key: "?", Label: "Help", Start: 0, End: 12}}
				return nil
			})
			selectedTask = 0

			for _, bg := range []string{"tasks", "details", "logs"} {
				v, err := g.View(bg)
				if err != nil {
					t.Fatal(err)
				}
				x0, y0, _, _ := v.Dimensions()
				ts.SendMouseSync(x0+2, y0+2, tcell.ButtonPrimary, tcell.ModNone)
				ts.SendMouseSync(x0+2, y0+2, tcell.ButtonNone, tcell.ModNone)
			}
			// Status bar click would launch Help if it leaked through.
			ts.SendMouseSync(2, 21, tcell.ButtonPrimary, tcell.ModNone)
			ts.SendMouseSync(2, 21, tcell.ButtonNone, tcell.ModNone)
			// Right click and wheel over background are consumed too.
			ts.SendMouseSync(3, 2, tcell.ButtonSecondary, tcell.ModNone)
			ts.SendMouseSync(3, 2, tcell.ButtonNone, tcell.ModNone)
			ts.SendMouseSync(3, 2, tcell.WheelDown, tcell.ModNone)

			if backgroundClicks != 0 {
				t.Fatalf("background handlers ran %d times behind %s", backgroundClicks, modal.name)
			}
			if selectedTask != 0 {
				t.Fatalf("background selection changed to %d behind %s", selectedTask, modal.name)
			}
			if cur := g.CurrentView(); cur == nil || cur.Name() != modal.view {
				t.Fatalf("current view = %v, want %s", cur, modal.view)
			}
			if _, err := g.View(modal.view); err != nil {
				t.Fatalf("modal view %s disappeared: %v", modal.view, err)
			}
			if _, err := g.View("help"); err == nil {
				t.Fatalf("help opened behind %s", modal.name)
			}
		})
	}
}

func TestNestedMessageBoxRestoresModalFocusAndCursor(t *testing.T) {
	setupMouseGlobals(t)
	layout := func(g *gocui.Gui) error {
		if _, err := g.SetView("tasks", 0, 0, 20, 5, 0); err != nil && err != gocui.ErrUnknownView {
			return err
		}
		if _, err := g.SetView("details", 22, 0, 60, 5, 0); err != nil && err != gocui.ErrUnknownView {
			return err
		}
		if _, err := g.SetView("logs", 0, 6, 20, 10, 0); err != nil && err != gocui.ErrUnknownView {
			return err
		}
		if _, err := g.SetView("statusBar", -1, 20, 79, 22, 0); err != nil && err != gocui.ErrUnknownView {
			return err
		}
		title, err := g.SetView("taskDialogTitle", 25, 10, 55, 13, 0)
		if err != nil && err != gocui.ErrUnknownView {
			return err
		}
		title.Editable = true
		title.WriteString("a title")
		if err := title.SetCursor(3, 0); err != nil {
			return err
		}
		if _, err := g.SetCurrentView("taskDialogTitle"); err != nil {
			return err
		}
		g.Cursor = true
		return promptMessageBox(g, "Validation", "title cannot be empty", "taskDialogTitle", true)
	}
	g, ts := newSimGui(t, layout, func(g *gocui.Gui) error {
		return initMouseBindings(g)
	})

	title, _ := g.View("taskDialogTitle")
	if cur := g.CurrentView(); cur == nil || cur.Name() != "messageBox" {
		t.Fatalf("current view = %v, want messageBox", cur)
	}
	// Background click is consumed and leaves focus/caret on the message box.
	ts.SendMouseSync(5, 2, tcell.ButtonPrimary, tcell.ModNone)
	ts.SendMouseSync(5, 2, tcell.ButtonNone, tcell.ModNone)
	if cx, cy := title.Cursor(); cx != 3 || cy != 0 {
		t.Fatalf("origin cursor changed to %d,%d, want 3,0", cx, cy)
	}
	if cur := g.CurrentView(); cur == nil || cur.Name() != "messageBox" {
		t.Fatalf("background click moved focus to %v", cur)
	}

	mb, err := g.View("messageBox")
	if err != nil {
		t.Fatal(err)
	}
	x0, y0, _, _ := mb.Dimensions()
	ts.SendMouseSync(x0+2, y0+1, tcell.ButtonPrimary, tcell.ModNone)
	ts.SendMouseSync(x0+2, y0+1, tcell.ButtonNone, tcell.ModNone)

	if _, err := g.View("messageBox"); err == nil {
		t.Fatal("message box did not close on inside click")
	}
	if cur := g.CurrentView(); cur == nil || cur.Name() != "taskDialogTitle" {
		t.Fatalf("after close current view = %v, want taskDialogTitle", cur)
	}
	if _, err := g.View("taskDialogTitle"); err != nil {
		t.Fatalf("originating modal view gone: %v", err)
	}
	if cx, cy := title.Cursor(); cx != 3 || cy != 0 {
		t.Fatalf("after close cursor = %d,%d, want 3,0", cx, cy)
	}
	if !g.Cursor {
		t.Fatal("originating editor cursor visibility was not restored")
	}
}
