package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/MPCodeWriter21/Tigo/internal/gocui"
	"github.com/gdamore/tcell/v2"

	"github.com/MPCodeWriter21/Tigo/internal/config"
	"github.com/MPCodeWriter21/Tigo/pkg/task"
)

type acSimOptions struct {
	parent    string
	text      string
	cursor    int
	mouse     bool
	setupData func(root string)
	open      func(g *gocui.Gui, parent *gocui.View)
}

func setupAutoCompleteMouseSim(t *testing.T, opt acSimOptions) (*gocui.Gui, *gocui.TestingScreen, *gocui.View) {
	t.Helper()
	oldCfg, oldRoot := cfg, tigoRoot
	oldTasks, oldAll, oldCount, oldSelected := tasks, allTasks, allTasksCount, selectedTask
	oldSearch, oldMenu := searchQuery, taskMenu
	oldAC := ac
	t.Cleanup(func() {
		cfg, tigoRoot = oldCfg, oldRoot
		tasks, allTasks, allTasksCount, selectedTask = oldTasks, oldAll, oldCount, oldSelected
		searchQuery, taskMenu = oldSearch, oldMenu
		ac = oldAC
	})

	root := t.TempDir()
	tigoRoot = root
	cfg = config.DefaultConfig()
	cfg.UI.Mouse = opt.mouse
	cfg.ShowClosed = true
	searchQuery = searchQueryType{}
	taskMenu = contextMenuState{}
	tasks = nil
	allTasks = nil
	allTasksCount = 0
	selectedTask = 0
	ac = autoComplete{}
	if opt.setupData != nil {
		opt.setupData(root)
	}

	var parent *gocui.View
	g, ts := newSimGui(t, func(g *gocui.Gui) error {
		for _, spec := range []struct {
			name           string
			x0, y0, x1, y1 int
		}{
			{"tasks", 0, 0, 25, 8},
			{"details", 27, 0, 55, 8},
			{"statusBar", -1, 19, 79, 21},
			{"taskDialogTitle", 2, 10, 30, 12},
			{"taskDialogDescription", 2, 13, 40, 19},
			{"commitSubject", 42, 10, 75, 12},
			{"commitBody", 42, 13, 75, 19},
		} {
			if _, err := g.SetView(spec.name, spec.x0, spec.y0, spec.x1, spec.y1, 0); err != nil && err != gocui.ErrUnknownView {
				return err
			}
		}
		parent, _ = g.View(opt.parent)
		parent.Editable = true
		parent.Wrap = true
		parent.Editor = gocui.EditorFunc(simpleEditor)
		parent.Clear()
		writeThemed(parent, opt.text)
		if err := parent.SetCursor(opt.cursor, 0); err != nil {
			return err
		}
		if _, err := g.SetCurrentView(opt.parent); err != nil {
			return err
		}
		g.Cursor = true
		ac.g = g
		if opt.open != nil {
			opt.open(g, parent)
		}
		return nil
	}, func(g *gocui.Gui) error {
		return initMouseBindings(g)
	})
	return g, ts, parent
}

func taskACSetup(prefix string) func(*gocui.Gui, *gocui.View) {
	return func(g *gocui.Gui, parent *gocui.View) {
		checkTrigger(parent)
	}
}

func setACTasks(count int) {
	tasks = make([]*task.Task, count)
	for i := range count {
		tasks[i] = &task.Task{
			ID:     fmt.Sprintf("20260101-%06d", i+1),
			Title:  fmt.Sprintf("Task %02d", i),
			Status: "OPEN",
		}
	}
	allTasksCount = count
	selectedTask = 0
}

func acView(t *testing.T, g *gocui.Gui) *gocui.View {
	t.Helper()
	v, err := g.View("autoComplete")
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func sendACClick(t *testing.T, av *gocui.View, ts *gocui.TestingScreen, cellX, cellY int) {
	t.Helper()
	x0, y0, _, _ := av.Dimensions()
	x := x0 + 1 + cellX
	y := y0 + 1 + cellY
	ts.SendMouseSync(x, y, tcell.ButtonPrimary, tcell.ModNone)
	ts.SendMouseSync(x, y, tcell.ButtonNone, tcell.ModNone)
}

func sendACHover(t *testing.T, av *gocui.View, ts *gocui.TestingScreen, cellX, cellY int) {
	t.Helper()
	x0, y0, _, _ := av.Dimensions()
	ts.SendMouseSync(x0+1+cellX, y0+1+cellY, tcell.ButtonNone, tcell.ModNone)
}

func TestAutoCompleteMouseTaskAccept(t *testing.T) {
	g, ts, parent := setupAutoCompleteMouseSim(t, acSimOptions{
		parent: "taskDialogDescription",
		text:   "Task(",
		cursor: 5,
		mouse:  true,
		setupData: func(string) {
			setACTasks(2)
		},
		open: taskACSetup(""),
	})
	if !ac.active || len(ac.items) != 2 {
		t.Fatalf("autocomplete state active=%v items=%v", ac.active, ac.items)
	}
	wantItem := ac.items[1]
	av := acView(t, g)
	sendACClick(t, av, ts, 1, 1)
	if ac.active {
		t.Fatal("click acceptance left popup active")
	}
	id, _, _ := strings.Cut(wantItem, "  ")
	if got := parent.Buffer(); got != "Task("+id+")" {
		t.Fatalf("task parent buffer = %q, want %q", got, "Task("+id+")")
	}
	if cur := g.CurrentView(); cur == nil || cur.Name() != "taskDialogDescription" {
		t.Fatalf("focus after accept = %v", cur)
	}
	if _, err := g.View("autoComplete"); err == nil {
		t.Fatal("autoComplete view remains after accept")
	}
}

func TestAutoCompleteMouseFilePathAcceptAndScrolledTask(t *testing.T) {
	t.Run("file path completion", func(t *testing.T) {
		id := "20260101-000001"
		g, ts, parent := setupAutoCompleteMouseSim(t, acSimOptions{
			parent: "commitBody",
			text:   "./",
			cursor: 2,
			mouse:  true,
			setupData: func(root string) {
				dir := filepath.Join(root, id)
				if err := os.MkdirAll(dir, 0755); err != nil {
					t.Fatal(err)
				}
				for _, name := range []string{"alpha.txt", "beta.txt"} {
					if err := os.WriteFile(filepath.Join(dir, name), []byte("x"), 0644); err != nil {
						t.Fatal(err)
					}
				}
				tasks = []*task.Task{{ID: id, Title: "Task", Status: "OPEN"}}
				allTasksCount = 1
				selectedTask = 0
			},
			open: taskACSetup(""),
		})
		if !ac.active || ac.typ != acFilePath || len(ac.items) != 2 {
			t.Fatalf("file autocomplete state active=%v typ=%v items=%v", ac.active, ac.typ, ac.items)
		}
		av := acView(t, g)
		wantItem := ac.items[1]
		sendACClick(t, av, ts, 1, 1)
		if ac.active {
			t.Fatal("file click left popup active")
		}
		if got := parent.Buffer(); got != "./"+wantItem {
			t.Fatalf("file parent buffer = %q, want %q", got, "./"+wantItem)
		}
	})

	t.Run("task completion after popup scroll", func(t *testing.T) {
		g, ts, parent := setupAutoCompleteMouseSim(t, acSimOptions{
			parent: "taskDialogDescription",
			text:   "Task(",
			cursor: 5,
			mouse:  true,
			setupData: func(string) {
				setACTasks(12)
			},
			open: taskACSetup(""),
		})
		av := acView(t, g)
		for range 8 {
			x0, y0, _, _ := av.Dimensions()
			ts.SendMouseSync(x0+2, y0+2, tcell.WheelDown, tcell.ModNone)
		}
		if ac.selected != 8 {
			t.Fatalf("scrolled autocomplete selected = %d, want 8", ac.selected)
		}
		av = acView(t, g)
		_, oy := av.Origin()
		if oy <= 0 {
			t.Fatalf("scrolled autocomplete origin = %d, want >0", oy)
		}
		_, h := av.Size()
		if ac.selected-oy < 0 || ac.selected-oy >= h {
			t.Fatalf("selected %d not visible in origin %d height %d", ac.selected, oy, h)
		}
		// Click visible row 1 -> item index origin+1.
		row := 1
		wantItem := ac.items[oy+row]
		sendACClick(t, av, ts, 1, row)
		if ac.active {
			t.Fatal("scrolled click did not hide popup")
		}
		id, _, _ := strings.Cut(wantItem, "  ")
		want := "Task(" + id + ")"
		if got := parent.Buffer(); got != want {
			t.Fatalf("scrolled task completion = %q, want %q", got, want)
		}
	})
}

func TestAutoCompleteMouseHoverAndEmptyClick(t *testing.T) {
	g, ts, parent := setupAutoCompleteMouseSim(t, acSimOptions{
		parent: "taskDialogDescription",
		text:   "Task(",
		cursor: 5,
		mouse:  true,
		setupData: func(string) {
			setACTasks(2)
		},
		open: taskACSetup(""),
	})
	av := acView(t, g)
	before := parent.Buffer()
	sendACHover(t, av, ts, 1, 1)
	if ac.selected != 1 {
		t.Fatalf("hover selected = %d, want 1", ac.selected)
	}
	if !ac.active {
		t.Fatal("hover accepted/hid popup")
	}
	if parent.Buffer() != before {
		t.Fatalf("hover modified parent text: %q", parent.Buffer())
	}
	if _, err := g.View("autoComplete"); err != nil {
		t.Fatal("hover hid popup view")
	}
	sendACHover(t, av, ts, 1, 0)
	if ac.selected != 0 {
		t.Fatalf("hover back selected = %d, want 0", ac.selected)
	}

	// Empty space inside popup (row 3, only two items) is a no-op.
	if _, err := g.SetView("autoComplete", 2, 2, 30, 10, 0); err != nil && err != gocui.ErrUnknownView {
		t.Fatal(err)
	}
	av = acView(t, g)
	sendACClick(t, av, ts, 1, 3)
	if !ac.active {
		t.Fatal("empty-space click dismissed popup")
	}
	if ac.selected != 0 {
		t.Fatalf("empty-space click changed selection to %d", ac.selected)
	}
	if parent.Buffer() != before {
		t.Fatalf("empty-space click modified parent text: %q", parent.Buffer())
	}
	// Keyboard selection still works after hover/empty click.
	acNext()
	if ac.selected != 1 {
		t.Fatalf("keyboard acNext selected = %d, want 1", ac.selected)
	}
	acPrev()
	if ac.selected != 0 {
		t.Fatalf("keyboard acPrev selected = %d, want 0", ac.selected)
	}
}

func TestAutoCompleteMouseOutsideClickDismissesStale(t *testing.T) {
	g, ts, parent := setupAutoCompleteMouseSim(t, acSimOptions{
		parent: "taskDialogDescription",
		text:   "Task(",
		cursor: 5,
		mouse:  true,
		setupData: func(string) {
			setACTasks(2)
		},
		open: taskACSetup(""),
	})
	parentBefore := parent.Buffer()
	pCx, pCy := parent.Cursor()
	title, err := g.View("taskDialogTitle")
	if err != nil {
		t.Fatal(err)
	}
	x0, y0, _, _ := title.Dimensions()
	ts.SendMouseSync(x0+2, y0+1, tcell.ButtonPrimary, tcell.ModNone)
	ts.SendMouseSync(x0+2, y0+1, tcell.ButtonNone, tcell.ModNone)
	if ac.active {
		t.Fatal("outside click did not dismiss popup")
	}
	if _, err := g.View("autoComplete"); err == nil {
		t.Fatal("autoComplete view remains after outside click")
	}
	if parent.Buffer() != parentBefore {
		t.Fatalf("outside click modified parent text: %q", parent.Buffer())
	}
	if cx, cy := parent.Cursor(); cx != pCx || cy != pCy {
		t.Fatalf("outside click moved parent cursor from %d,%d to %d,%d", pCx, pCy, cx, cy)
	}
	if cur := g.CurrentView(); cur == nil || cur.Name() != "taskDialogDescription" {
		t.Fatalf("outside click changed focus to %v", cur)
	}
	// Stale state cannot be accepted later.
	acAccept(parent)
	if parent.Buffer() != parentBefore {
		t.Fatalf("stale accept modified parent text: %q", parent.Buffer())
	}
}

func TestAutoCompleteMouseDisabled(t *testing.T) {
	g, ts, parent := setupAutoCompleteMouseSim(t, acSimOptions{
		parent: "taskDialogDescription",
		text:   "Task(",
		cursor: 5,
		mouse:  false,
		setupData: func(string) {
			setACTasks(2)
		},
		open: taskACSetup(""),
	})
	av := acView(t, g)
	before := parent.Buffer()
	sendACHover(t, av, ts, 1, 1)
	if ac.selected != 0 {
		t.Fatalf("disabled hover selected = %d, want 0", ac.selected)
	}
	sendACClick(t, av, ts, 1, 1)
	if !ac.active || ac.selected != 0 || parent.Buffer() != before {
		t.Fatalf("disabled click changed state active=%v selected=%d buf=%q", ac.active, ac.selected, parent.Buffer())
	}
	// Direct handlers are no-ops with mouse disabled.
	if err := mouseAutoCompleteLeft(g, av); err != nil {
		t.Fatal(err)
	}
	if err := mouseAutoCompleteMotion(g, av); err != nil {
		t.Fatal(err)
	}
	if !ac.active || ac.selected != 0 || parent.Buffer() != before {
		t.Fatal("disabled direct handlers changed autocomplete state")
	}
	// Keyboard path still works.
	acNext()
	if ac.selected != 1 {
		t.Fatalf("keyboard acNext selected = %d, want 1", ac.selected)
	}
	acAccept(parent)
	if ac.active {
		t.Fatal("keyboard accept did not hide popup")
	}
	if parent.Buffer() == before {
		t.Fatal("keyboard accept did not complete parent text")
	}
}
