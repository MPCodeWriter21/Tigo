package ui

import (
	"testing"

	"github.com/MPCodeWriter21/Tigo/internal/gocui"
	"github.com/gdamore/tcell/v2"

	"github.com/MPCodeWriter21/Tigo/internal/config"
)

func clickViewContent(t *testing.T, ts *gocui.TestingScreen, v *gocui.View, cellX, cellY int) {
	t.Helper()
	x0, y0, _, _ := v.Dimensions()
	ts.SendMouseSync(x0+1+cellX, y0+1+cellY, tcell.ButtonPrimary, tcell.ModNone)
	ts.SendMouseSync(x0+1+cellX, y0+1+cellY, tcell.ButtonNone, tcell.ModNone)
}

func TestEditableTaskDialogClicksFocusAndPlaceCaret(t *testing.T) {
	oldCfg, oldTheme := cfg, activeTheme
	t.Cleanup(func() { cfg, activeTheme = oldCfg, oldTheme })
	cfg = config.DefaultConfig()
	cfg.UI.Mouse = true

	g, ts := newSimGui(t, func(g *gocui.Gui) error {
		add := func(name string, x0, y0, x1, y1 int, wrap bool, text string, editor gocui.Editor) *gocui.View {
			v, err := g.SetView(name, x0, y0, x1, y1, 0)
			if err != nil && err != gocui.ErrUnknownView {
				t.Fatal(err)
			}
			v.Editable = true
			v.Wrap = wrap
			v.Editor = editor
			writeThemed(v, text)
			return v
		}
		title := add("taskDialogTitle", 1, 1, 20, 3, false, "Alpha", gocui.EditorFunc(oneLineEditor))
		desc := add("taskDialogDescription", 1, 4, 12, 10, true, "abcdefghijkl\nsecond", gocui.EditorFunc(simpleEditor))
		priority := add("taskDialogPriority", 22, 1, 31, 3, false, "50", gocui.EditorFunc(simpleEditor))
		due := add("taskDialogDueDate", 22, 4, 31, 6, false, "tomorrow", gocui.EditorFunc(oneLineEditor))
		tags := add("taskDialogTags", 22, 7, 31, 9, false, "one, two", gocui.EditorFunc(oneLineEditor))
		if err := title.SetCursor(len("Alpha"), 0); err != nil {
			t.Fatal(err)
		}
		if err := desc.SetCursor(len("second"), 1); err != nil {
			t.Fatal(err)
		}
		if _, err := g.SetCurrentView("taskDialogTitle"); err != nil {
			t.Fatal(err)
		}
		_ = priority
		_ = due
		_ = tags
		return nil
	}, func(g *gocui.Gui) error {
		return initMouseBindings(g)
	})

	desc, _ := g.View("taskDialogDescription")
	priority, _ := g.View("taskDialogPriority")
	due, _ := g.View("taskDialogDueDate")
	tags, _ := g.View("taskDialogTags")

	// Description wraps at width 10: row0 abcdefghij, row1 kl, row2 second.
	clickViewContent(t, ts, desc, 1, 1)
	if cur := g.CurrentView(); cur == nil || cur.Name() != "taskDialogDescription" {
		t.Fatalf("description focus = %v", cur)
	}
	if cx, cy := desc.Cursor(); cx != 11 || cy != 0 {
		t.Fatalf("description wrapped cursor = %d,%d, want 11,0", cx, cy)
	}
	if !g.Cursor {
		t.Fatal("description click did not enable terminal cursor")
	}
	// Type at mapped caret; it must edit the description view.
	ts.SendStringAsKeys("Q")
	ts.WaitSync()
	if got := desc.BufferLines()[0]; got != "abcdefghijkQl" {
		t.Fatalf("description line after typing = %q, want %q", got, "abcdefghijkQl")
	}

	clickViewContent(t, ts, desc, 3, 2)
	if cx, cy := desc.Cursor(); cx != 3 || cy != 1 {
		t.Fatalf("description second line cursor = %d,%d, want 3,1", cx, cy)
	}
	// Clicking past line end on a wrapped row clamps to that line's end.
	clickViewContent(t, ts, desc, 9, 1)
	if cx, cy := desc.Cursor(); cx != 13 || cy != 0 {
		t.Fatalf("description clamp cursor = %d,%d, want 13,0", cx, cy)
	}

	for _, tc := range []struct {
		name string
		v    *gocui.View
		x, y int
		want [2]int
	}{
		{"taskDialogPriority", priority, 1, 0, [2]int{1, 0}},
		{"taskDialogDueDate", due, 4, 0, [2]int{4, 0}},
		{"taskDialogTags", tags, 6, 0, [2]int{6, 0}},
	} {
		clickViewContent(t, ts, tc.v, tc.x, tc.y)
		if cur := g.CurrentView(); cur == nil || cur.Name() != tc.name {
			t.Fatalf("%s focus = %v", tc.name, cur)
		}
		if cx, cy := tc.v.Cursor(); cx != tc.want[0] || cy != tc.want[1] {
			t.Fatalf("%s cursor = %d,%d, want %v", tc.name, cx, cy, tc.want)
		}
	}

	// Refocus title and place the caret inside it, then type.
	title, _ := g.View("taskDialogTitle")
	clickViewContent(t, ts, title, 2, 0)
	if cur := g.CurrentView(); cur == nil || cur.Name() != "taskDialogTitle" {
		t.Fatalf("title refocus = %v", cur)
	}
	if cx, cy := title.Cursor(); cx != 2 || cy != 0 {
		t.Fatalf("title cursor = %d,%d, want 2,0", cx, cy)
	}
	ts.SendStringAsKeys("X")
	ts.WaitSync()
	if got := title.Buffer(); got != "AlXpha" {
		t.Fatalf("title buffer after typing = %q, want %q", got, "AlXpha")
	}
}

func TestEditableSingleLineUnicodeAndOutOfRangeClamp(t *testing.T) {
	oldCfg, oldTheme := cfg, activeTheme
	t.Cleanup(func() { cfg, activeTheme = oldCfg, oldTheme })
	cfg = config.DefaultConfig()
	cfg.UI.Mouse = true

	g, ts := newSimGui(t, func(g *gocui.Gui) error {
		v, err := g.SetView("search", 1, 1, 12, 6, 0)
		if err != nil && err != gocui.ErrUnknownView {
			t.Fatal(err)
		}
		v.Editable = true
		v.Editor = gocui.EditorFunc(oneLineEditor)
		writeThemed(v, "你好abc")
		if _, err := g.SetCurrentView("search"); err != nil {
			t.Fatal(err)
		}
		return nil
	}, func(g *gocui.Gui) error {
		return initMouseBindings(g)
	})
	search, _ := g.View("search")

	// Display column 2 is after the first wide rune (rune offset 1).
	clickViewContent(t, ts, search, 2, 0)
	if cx, cy := search.Cursor(); cx != 1 || cy != 0 {
		t.Fatalf("unicode cursor = %d,%d, want 1,0", cx, cy)
	}
	ts.SendStringAsKeys("X")
	ts.WaitSync()
	if got := search.Buffer(); got != "你X好abc" {
		t.Fatalf("unicode buffer = %q, want %q", got, "你X好abc")
	}

	// Clicking beyond the line or on blank rows clamps to line end.
	clickViewContent(t, ts, search, 9, 0)
	if cx, cy := search.Cursor(); cx != 6 || cy != 0 {
		t.Fatalf("far-right clamp cursor = %d,%d, want 6,0", cx, cy)
	}
	clickViewContent(t, ts, search, 9, 3)
	if cx, cy := search.Cursor(); cx != 6 || cy != 0 {
		t.Fatalf("blank-row clamp cursor = %d,%d, want 6,0", cx, cy)
	}
}

func TestSearchRefocusesAfterAnotherView(t *testing.T) {
	oldCfg, oldTheme := cfg, activeTheme
	t.Cleanup(func() { cfg, activeTheme = oldCfg, oldTheme })
	cfg = config.DefaultConfig()
	cfg.UI.Mouse = true

	g, ts := newSimGui(t, func(g *gocui.Gui) error {
		for _, spec := range []struct {
			name string
			x0   int
		}{{"tasks", 1}, {"logs", 25}, {"search", 50}} {
			v, err := g.SetView(spec.name, spec.x0, 1, spec.x0+14, 4, 0)
			if err != nil && err != gocui.ErrUnknownView {
				t.Fatal(err)
			}
			if spec.name == "search" {
				v.Editable = true
				v.Editor = gocui.EditorFunc(oneLineEditor)
				writeThemed(v, "alpha")
			}
			if spec.name == "tasks" {
				if _, err := g.SetCurrentView("tasks"); err != nil {
					t.Fatal(err)
				}
			}
		}
		return nil
	}, func(g *gocui.Gui) error {
		return initMouseBindings(g)
	})
	logs, _ := g.View("logs")
	search, _ := g.View("search")
	clickViewContent(t, ts, search, 3, 0)
	if cur := g.CurrentView(); cur == nil || cur.Name() != "search" {
		t.Fatalf("search focus = %v", cur)
	}
	if cx, _ := search.Cursor(); cx != 3 {
		t.Fatalf("search cursor = %d, want 3", cx)
	}
	clickViewContent(t, ts, logs, 1, 1)
	if cur := g.CurrentView(); cur == nil || cur.Name() != "logs" {
		t.Fatalf("logs focus = %v", cur)
	}
	clickViewContent(t, ts, search, 1, 0)
	if cur := g.CurrentView(); cur == nil || cur.Name() != "search" {
		t.Fatalf("search refocus = %v", cur)
	}
	if cx, _ := search.Cursor(); cx != 1 {
		t.Fatalf("search refocus cursor = %d, want 1", cx)
	}
}

func TestSettingsInputAndCommitEditorsAcceptClicks(t *testing.T) {
	oldCfg, oldTheme := cfg, activeTheme
	t.Cleanup(func() { cfg, activeTheme = oldCfg, oldTheme })
	cfg = config.DefaultConfig()
	cfg.UI.Mouse = true

	t.Run("settingsInput", func(t *testing.T) {
		g, ts := newSimGui(t, func(g *gocui.Gui) error {
			settings, err := g.SetView("settings", 1, 1, 30, 8, 0)
			if err != nil && err != gocui.ErrUnknownView {
				t.Fatal(err)
			}
			_ = settings
			input, err := g.SetView("settingsInput", 1, 10, 30, 12, 0)
			if err != nil && err != gocui.ErrUnknownView {
				t.Fatal(err)
			}
			input.Editable = true
			input.Editor = gocui.EditorFunc(oneLineEditor)
			writeThemed(input, "value")
			if _, err := g.SetCurrentView("settingsInput"); err != nil {
				t.Fatal(err)
			}
			return nil
		}, func(g *gocui.Gui) error {
			return initMouseBindings(g)
		})
		input, _ := g.View("settingsInput")
		clickViewContent(t, ts, input, 2, 0)
		if cur := g.CurrentView(); cur == nil || cur.Name() != "settingsInput" {
			t.Fatalf("settingsInput focus = %v", cur)
		}
		if cx, cy := input.Cursor(); cx != 2 || cy != 0 {
			t.Fatalf("settingsInput cursor = %d,%d, want 2,0", cx, cy)
		}
		ts.SendStringAsKeys("Z")
		ts.WaitSync()
		if got := input.Buffer(); got != "vaZlue" {
			t.Fatalf("settingsInput buffer = %q, want %q", got, "vaZlue")
		}
	})

	t.Run("commit fields", func(t *testing.T) {
		g, ts := newSimGui(t, func(g *gocui.Gui) error {
			files, err := g.SetView("commitFiles", 1, 1, 15, 8, 0)
			if err != nil && err != gocui.ErrUnknownView {
				t.Fatal(err)
			}
			_ = files
			subject, err := g.SetView("commitSubject", 17, 1, 37, 3, 0)
			if err != nil && err != gocui.ErrUnknownView {
				t.Fatal(err)
			}
			subject.Editable = true
			subject.Editor = gocui.EditorFunc(oneLineEditor)
			writeThemed(subject, "subject text")
			body, err := g.SetView("commitBody", 17, 4, 27, 12, 0)
			if err != nil && err != gocui.ErrUnknownView {
				t.Fatal(err)
			}
			body.Editable = true
			body.Wrap = true
			body.Editor = gocui.EditorFunc(simpleEditor)
			writeThemed(body, "line one\nline two")
			if _, err := g.SetCurrentView("commitSubject"); err != nil {
				t.Fatal(err)
			}
			return nil
		}, func(g *gocui.Gui) error {
			return initMouseBindings(g)
		})
		subject, _ := g.View("commitSubject")
		body, _ := g.View("commitBody")
		clickViewContent(t, ts, body, 2, 1)
		if cur := g.CurrentView(); cur == nil || cur.Name() != "commitBody" {
			t.Fatalf("commitBody focus = %v", cur)
		}
		if cx, cy := body.Cursor(); cx != 2 || cy != 1 {
			t.Fatalf("commitBody cursor = %d,%d, want 2,1", cx, cy)
		}
		clickViewContent(t, ts, subject, 3, 0)
		if cur := g.CurrentView(); cur == nil || cur.Name() != "commitSubject" {
			t.Fatalf("commitSubject refocus = %v", cur)
		}
		if cx, _ := subject.Cursor(); cx != 3 {
			t.Fatalf("commitSubject cursor = %d, want 3", cx)
		}
		// Wrapped commit body maps continuation rows to the same logical line.
		// Width is 8: row0 "line one", row1 "line two" (second logical line).
		// Make width smaller by using another click on row 1: still logical line 1.
		clickViewContent(t, ts, body, 4, 1)
		if cx, cy := body.Cursor(); cx != 4 || cy != 1 {
			t.Fatalf("commitBody second cursor = %d,%d, want 4,1", cx, cy)
		}
	})
}
