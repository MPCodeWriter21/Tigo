package ui

import (
	"strings"
	"testing"
	"time"

	"github.com/MPCodeWriter21/Tigo/internal/gocui"
	"github.com/gdamore/tcell/v2"

	"github.com/MPCodeWriter21/Tigo/internal/config"
)

func setupCommitMouseSim(t *testing.T, origin int, mouse bool) (*gocui.Gui, *gocui.TestingScreen, *gocui.View) {
	t.Helper()
	oldCfg, oldRoot := cfg, tigoRoot
	oldCommit := commitFiles
	oldAll, oldTasks, oldCount := allTasks, tasks, allTasksCount
	oldSelected, oldSearch := selectedTask, searchQuery
	oldGitRepo, oldGitDirty := gitRepo, gitDirty
	oldAllFn, oldFilesFn := gitCommitAll, gitCommitFiles
	oldChanges := sessionChanges
	t.Cleanup(func() {
		cfg, tigoRoot = oldCfg, oldRoot
		commitFiles = oldCommit
		allTasks, tasks, allTasksCount = oldAll, oldTasks, oldCount
		selectedTask, searchQuery = oldSelected, oldSearch
		gitRepo, gitDirty = oldGitRepo, oldGitDirty
		gitCommitAll, gitCommitFiles = oldAllFn, oldFilesFn
		sessionChanges = oldChanges
	})

	root := t.TempDir()
	tigoRoot = root
	cfg = config.DefaultConfig()
	cfg.UI.Mouse = mouse
	cfg.ShowClosed = true
	allTasks = nil
	searchQuery = searchQueryType{}
	selectedTask = 0
	gitRepo = false
	gitDirty = false
	commitFiles = []commitFileItem{
		{path: "a.txt", status: " M", selected: true},
		{path: "b.txt", status: "??", selected: true},
		{path: "c.txt", status: "A ", selected: true},
		{path: "d.txt", status: " D", selected: true},
		{path: "e.txt", status: "R ", selected: true},
		{path: "f.txt", status: " M", selected: true},
	}
	gitCommitAll = func(string, string) (string, error) { return "", nil }
	gitCommitFiles = func(string, string, []string) (string, error) { return "", nil }

	g, err := gocui.NewGui(gocui.OutputSimulator, true)
	if err != nil {
		t.Fatal(err)
	}
	var cf *gocui.View
	g.SetManagerFunc(func(g *gocui.Gui) error {
		if cf != nil {
			return nil
		}
		for _, spec := range []struct {
			name           string
			x0, y0, x1, y1 int
		}{
			{"tasks", 0, 0, 25, 9},
			{"details", 26, 0, 60, 9},
			{"logs", 0, 19, 25, 22},
			{"statusBar", -1, 17, 79, 19},
			{"commitFiles", 2, 10, 22, 17},
			{"commitSubject", 24, 10, 50, 12},
			{"commitBody", 24, 12, 50, 17},
		} {
			v, err := g.SetView(spec.name, spec.x0, spec.y0, spec.x1, spec.y1, 0)
			if err != nil && err != gocui.ErrUnknownView {
				return err
			}
			if spec.name == "commitFiles" {
				cf = v
			}
		}
		cf.Title = "Files to Commit"
		cf.Wrap = false
		cf.Highlight = false
		cf.Clear()
		for _, item := range commitFiles {
			renderCommitFileLine(cf, item)
		}
		_ = cf.SetOrigin(0, origin)
		_ = cf.SetCursor(0, 1)
		subject, _ := g.View("commitSubject")
		subject.Editable = true
		subject.Editor = gocui.EditorFunc(oneLineEditor)
		writeThemed(subject, "subject")
		body, _ := g.View("commitBody")
		body.Editable = true
		body.Wrap = true
		body.Editor = gocui.EditorFunc(simpleEditor)
		writeThemed(body, "body")
		if _, err := g.SetCurrentView("commitSubject"); err != nil {
			return err
		}
		g.Cursor = true
		return nil
	})
	g.Cursor = true
	g.Mouse = true
	if err := initMouseBindings(g); err != nil {
		t.Fatal(err)
	}
	ts := g.GetTestingScreen()
	stop := ts.StartGui()
	t.Cleanup(func() { stop() })
	return g, &ts, cf
}

func sendCommitClick(t *testing.T, v *gocui.View, ts *gocui.TestingScreen, cellX, cellY int) {
	t.Helper()
	x0, y0, _, _ := v.Dimensions()
	x := x0 + 1 + cellX
	y := y0 + 1 + cellY
	ts.SendMouseSync(x, y, tcell.ButtonPrimary, tcell.ModNone)
	ts.SendMouseSync(x, y, tcell.ButtonNone, tcell.ModNone)
}

func TestCommitFilesMouseTogglesAndOrigin(t *testing.T) {
	g, ts, cf := setupCommitMouseSim(t, 2, true)

	// Empty space below the visible file rows does nothing and does not focus.
	sendCommitClick(t, cf, ts, 2, 4)
	if cur := g.CurrentView(); cur == nil || cur.Name() != "commitSubject" {
		t.Fatalf("empty click focus = %v, want commitSubject", cur)
	}
	for i, item := range commitFiles {
		if !item.selected {
			t.Fatalf("empty click toggled file %d", i)
		}
	}
	// Frame/title click also does nothing.
	x0, y0, _, _ := cf.Dimensions()
	ts.SendMouseSync(x0+2, y0, tcell.ButtonPrimary, tcell.ModNone)
	ts.SendMouseSync(x0+2, y0, tcell.ButtonNone, tcell.ModNone)
	if cur := g.CurrentView(); cur == nil || cur.Name() != "commitSubject" {
		t.Fatalf("frame click focus = %v", cur)
	}

	// Click logical row 3 (origin 2, cellY 1).
	sendCommitClick(t, cf, ts, 2, 1)
	if cur := g.CurrentView(); cur == nil || cur.Name() != "commitFiles" {
		t.Fatalf("row click focus = %v, want commitFiles", cur)
	}
	if g.Cursor {
		t.Fatal("commitFiles focus left terminal cursor visible")
	}
	if commitFiles[3].selected {
		t.Fatal("clicked row 3 was not toggled off")
	}
	for i, item := range commitFiles {
		if i != 3 && !item.selected {
			t.Fatalf("click toggled unrelated file %d", i)
		}
	}
	if ox, oy := cf.Origin(); ox != 0 || oy != 2 {
		t.Fatalf("origin after click = %d,%d, want 0,2", ox, oy)
	}
	if cx, cy := cf.Cursor(); cx != 0 || cy != 1 {
		t.Fatalf("cursor after click = %d,%d, want 0,1", cx, cy)
	}
	line3, _ := cf.Line(3)
	if !strings.Contains(line3, "[ ]") {
		t.Fatalf("row 3 rendered = %q, want unchecked checkbox", line3)
	}
	line2, _ := cf.Line(2)
	if !strings.Contains(line2, "[x]") {
		t.Fatalf("row 2 rendered = %q, want checked checkbox", line2)
	}

	// Repeated click toggles back.
	sendCommitClick(t, cf, ts, 2, 1)
	if !commitFiles[3].selected {
		t.Fatal("second click did not toggle row 3 back on")
	}
	if ox, oy := cf.Origin(); oy != 2 {
		t.Fatalf("origin after second click = %d,%d, want oy 2", ox, oy)
	}

	// Click last row (logical 5, cellY 3).
	sendCommitClick(t, cf, ts, 1, 3)
	if commitFiles[5].selected {
		t.Fatal("last row click did not toggle row 5")
	}
	if ox, oy := cf.Origin(); oy != 2 {
		t.Fatalf("origin after last row click = %d,%d, want oy 2", ox, oy)
	}
	if commitFiles[0].selected == false || commitFiles[1].selected == false {
		t.Fatal("last row click toggled wrong row")
	}

	// submitCommit must use clicked selections. Stub commit functions.
	calledAll := false
	var gotFiles []string
	gitCommitAll = func(string, string) (string, error) {
		calledAll = true
		return "", nil
	}
	gitCommitFiles = func(_ string, _ string, files []string) (string, error) {
		gotFiles = append([]string(nil), files...)
		return "", nil
	}
	if err := submitCommit(g, cf); err != nil {
		t.Fatal(err)
	}
	if calledAll {
		t.Fatal("submitCommit used commit-all despite one unselected file")
	}
	wantFiles := []string{"a.txt", "b.txt", "c.txt", "d.txt", "e.txt"}
	if strings.Join(gotFiles, ",") != strings.Join(wantFiles, ",") {
		t.Fatalf("submitCommit files = %v, want %v", gotFiles, wantFiles)
	}
}

func TestCommitFilesKeyboardAndMouseDisabled(t *testing.T) {
	t.Run("keyboard toggle and close intact", func(t *testing.T) {
		g, _, cf := setupCommitMouseSim(t, 0, true)
		if err := cf.SetCursor(0, 1); err != nil {
			t.Fatal(err)
		}
		if err := toggleCommitFile(g, cf); err != nil {
			t.Fatal(err)
		}
		if commitFiles[1].selected {
			t.Fatal("keyboard toggle did not change row 1")
		}
		if err := closeCommitDialog(g, cf); err != nil {
			t.Fatal(err)
		}
		if _, err := g.View("commitFiles"); err == nil {
			t.Fatal("closeCommitDialog left commitFiles view")
		}
		if cur := g.CurrentView(); cur == nil || cur.Name() != "tasks" {
			t.Fatalf("close focus = %v, want tasks", cur)
		}
	})

	t.Run("mouse disabled", func(t *testing.T) {
		g, ts, cf := setupCommitMouseSim(t, 0, false)
		sendCommitClick(t, cf, ts, 2, 1)
		if cur := g.CurrentView(); cur == nil || cur.Name() != "commitSubject" {
			t.Fatalf("disabled click focus = %v", cur)
		}
		for i, item := range commitFiles {
			if !item.selected {
				t.Fatalf("disabled click toggled %d", i)
			}
		}
		if err := cf.SetCursor(0, 1); err != nil {
			t.Fatal(err)
		}
		if err := mouseCommitFilesLeft(g, cf); err != nil {
			t.Fatal(err)
		}
		if !commitFiles[1].selected {
			t.Fatal("disabled direct handler toggled row 1")
		}
	})
}

func setupBranchMouseSim(t *testing.T, list []string, current string, mouse bool) (*gocui.Gui, *gocui.TestingScreen, *gocui.View) {
	t.Helper()
	oldCfg, oldRoot := cfg, tigoRoot
	oldBranches, oldCurrent, oldSelected := branches, currentBranch, selectedBranch
	oldSwitch := gitSwitchBranch
	oldClickAt, oldClickRow := lastBranchClickAt, lastBranchClickRow
	oldAll, oldTasks, oldCount := allTasks, tasks, allTasksCount
	oldSelectedTask := selectedTask
	oldSearch, oldMenu := searchQuery, taskMenu
	oldGitRepo := gitRepo
	oldMsgOrigins := messageBoxOrigins
	t.Cleanup(func() {
		cfg, tigoRoot = oldCfg, oldRoot
		branches, currentBranch, selectedBranch = oldBranches, oldCurrent, oldSelected
		gitSwitchBranch = oldSwitch
		lastBranchClickAt, lastBranchClickRow = oldClickAt, oldClickRow
		allTasks, tasks, allTasksCount = oldAll, oldTasks, oldCount
		selectedTask = oldSelectedTask
		searchQuery, taskMenu = oldSearch, oldMenu
		gitRepo = oldGitRepo
		messageBoxOrigins = oldMsgOrigins
	})

	root := t.TempDir()
	tigoRoot = root
	cfg = config.DefaultConfig()
	cfg.UI.Mouse = mouse
	cfg.ShowClosed = true
	allTasks = nil
	searchQuery = searchQueryType{}
	taskMenu = contextMenuState{}
	selectedTask = 0
	branches = append([]string(nil), list...)
	currentBranch = current
	selectedBranch = 0
	lastBranchClickAt = time.Time{}
	lastBranchClickRow = 0
	gitRepo = true
	gitSwitchBranch = func(string, string) (string, error) { return "", nil }

	g, err := gocui.NewGui(gocui.OutputSimulator, true)
	if err != nil {
		t.Fatal(err)
	}
	var bv *gocui.View
	g.SetManagerFunc(func(g *gocui.Gui) error {
		if bv != nil {
			return nil
		}
		for _, spec := range []struct {
			name           string
			x0, y0, x1, y1 int
		}{
			{"tasks", 0, 0, 25, 9},
			{"details", 26, 0, 60, 9},
			{"logs", 0, 19, 25, 22},
			{"statusBar", -1, 17, 79, 19},
			{"branches", 30, 10, 52, 16},
		} {
			v, err := g.SetView(spec.name, spec.x0, spec.y0, spec.x1, spec.y1, 0)
			if err != nil && err != gocui.ErrUnknownView {
				return err
			}
			if spec.name == "branches" {
				bv = v
			}
		}
		bv.Title = "Switch Branch"
		bv.Highlight = true
		bv.Wrap = false
		renderBranches(bv)
		_ = bv.SetOrigin(0, 0)
		_ = bv.SetCursor(0, 0)
		if _, err := g.SetCurrentView("tasks"); err != nil {
			return err
		}
		g.Cursor = true
		return nil
	})
	g.Cursor = true
	g.Mouse = true
	if err := initMouseBindings(g); err != nil {
		t.Fatal(err)
	}
	ts := g.GetTestingScreen()
	stop := ts.StartGui()
	t.Cleanup(func() { stop() })
	return g, &ts, bv
}

func sendBranchClick(t *testing.T, v *gocui.View, ts *gocui.TestingScreen, cellX, cellY int) {
	t.Helper()
	x0, y0, _, _ := v.Dimensions()
	x := x0 + 1 + cellX
	y := y0 + 1 + cellY
	ts.SendMouseSync(x, y, tcell.ButtonPrimary, tcell.ModNone)
	ts.SendMouseSync(x, y, tcell.ButtonNone, tcell.ModNone)
}

func TestBranchesMouseSelectionScrollAndClose(t *testing.T) {
	g, ts, bv := setupBranchMouseSim(t, []string{"main", "one", "two", "three", "four", "five", "six", "seven"}, "main", true)
	switches := 0
	var switchedTo string
	gitSwitchBranch = func(_ string, target string) (string, error) {
		switches++
		switchedTo = target
		return "", nil
	}

	// Single click selects and focuses, but does not switch.
	sendBranchClick(t, bv, ts, 2, 4)
	if cur := g.CurrentView(); cur == nil || cur.Name() != "branches" {
		t.Fatalf("branch click focus = %v, want branches", cur)
	}
	if selectedBranch != 4 {
		t.Fatalf("selectedBranch = %d, want 4", selectedBranch)
	}
	if cx, cy := bv.Cursor(); cx != 0 || cy != 4 {
		t.Fatalf("branch cursor = %d,%d, want 0,4", cx, cy)
	}
	if ox, oy := bv.Origin(); ox != 0 || oy != 0 {
		t.Fatalf("branch origin = %d,%d, want 0,0", ox, oy)
	}
	if switches != 0 {
		t.Fatalf("single click switched branch %q", switchedTo)
	}
	if _, err := g.View("messageBox"); err == nil {
		t.Fatal("single click opened message box")
	}

	// Scrolled click: origin 3, click viewport row 4 -> logical row 7.
	if err := bv.SetOrigin(0, 3); err != nil {
		t.Fatal(err)
	}
	sendBranchClick(t, bv, ts, 1, 4)
	if selectedBranch != 7 {
		t.Fatalf("scrolled selectedBranch = %d, want 7", selectedBranch)
	}
	if ox, oy := bv.Origin(); ox != 0 || oy != 3 {
		t.Fatalf("scrolled origin = %d,%d, want 0,3", ox, oy)
	}
	if cx, cy := bv.Cursor(); cx != 0 || cy != 4 {
		t.Fatalf("scrolled cursor = %d,%d, want 0,4", cx, cy)
	}
	if !bv.Highlight {
		t.Fatal("branches highlight disabled after click")
	}

	// Clicking a row above origin scrolls origin up to keep it visible.
	sendBranchClick(t, bv, ts, 1, 0)
	if selectedBranch != 3 || bv.Highlight == false {
		t.Fatalf("click row 3 selected=%d", selectedBranch)
	}

	// Close path restores tasks focus.
	if err := deleteViewDefault(g, bv); err != nil {
		t.Fatal(err)
	}
	if cur := g.CurrentView(); cur == nil || cur.Name() != "tasks" {
		t.Fatalf("branch close focus = %v, want tasks", cur)
	}
	if _, err := g.View("branches"); err == nil {
		t.Fatal("branches view remained after close")
	}
}

func TestBranchesDoubleClickActivatesAndKeyboardStillWorks(t *testing.T) {
	g, ts, bv := setupBranchMouseSim(t, []string{"main", "one", "two", "three", "four", "five"}, "main", true)
	var calls []string
	gitSwitchBranch = func(_ string, target string) (string, error) {
		calls = append(calls, target)
		return "", nil
	}
	// Two clicks on row 2 within double-click window activate branch switch.
	sendBranchClick(t, bv, ts, 2, 2)
	sendBranchClick(t, bv, ts, 2, 2)
	if len(calls) != 1 || calls[0] != "two" {
		t.Fatalf("double-click switch calls = %v, want [two]", calls)
	}
	if cur := g.CurrentView(); cur == nil || cur.Name() != "tasks" {
		t.Fatalf("after double-click focus = %v, want tasks", cur)
	}
	if _, err := g.View("branches"); err == nil {
		t.Fatal("branches view remains after double-click switch")
	}

	// Keyboard navigation on a fresh popup still works.
	g2, _, bv2 := setupBranchMouseSim(t, []string{"main", "one", "two"}, "main", true)
	if err := branchesDown(g2, bv2); err != nil {
		t.Fatal(err)
	}
	if selectedBranch != 1 {
		t.Fatalf("branchesDown selected = %d, want 1", selectedBranch)
	}
	if err := branchesUp(g2, bv2); err != nil {
		t.Fatal(err)
	}
	if selectedBranch != 0 {
		t.Fatalf("branchesUp selected = %d, want 0", selectedBranch)
	}
}

func TestBranchesOutOfRangeAndMouseDisabled(t *testing.T) {
	t.Run("out of range and frame", func(t *testing.T) {
		g, ts, bv := setupBranchMouseSim(t, []string{"main", "one", "two"}, "main", true)
		switches := 0
		gitSwitchBranch = func(string, string) (string, error) {
			switches++
			return "", nil
		}
		sendBranchClick(t, bv, ts, 2, 4)
		if cur := g.CurrentView(); cur == nil || cur.Name() != "tasks" {
			t.Fatalf("empty row click focus = %v", cur)
		}
		if selectedBranch != 0 || switches != 0 {
			t.Fatalf("empty row click selected=%d switches=%d", selectedBranch, switches)
		}
		x0, y0, _, _ := bv.Dimensions()
		ts.SendMouseSync(x0+2, y0, tcell.ButtonPrimary, tcell.ModNone)
		ts.SendMouseSync(x0+2, y0, tcell.ButtonNone, tcell.ModNone)
		if cur := g.CurrentView(); cur == nil || cur.Name() != "tasks" {
			t.Fatalf("frame click focus = %v", cur)
		}
		if selectedBranch != 0 || switches != 0 {
			t.Fatalf("frame click selected=%d switches=%d", selectedBranch, switches)
		}
	})

	t.Run("mouse disabled", func(t *testing.T) {
		g, ts, bv := setupBranchMouseSim(t, []string{"main", "one", "two"}, "main", false)
		switches := 0
		gitSwitchBranch = func(string, string) (string, error) {
			switches++
			return "", nil
		}
		sendBranchClick(t, bv, ts, 2, 1)
		if cur := g.CurrentView(); cur == nil || cur.Name() != "tasks" {
			t.Fatalf("disabled click focus = %v", cur)
		}
		if selectedBranch != 0 || switches != 0 {
			t.Fatalf("disabled click selected=%d switches=%d", selectedBranch, switches)
		}
		if err := mouseBranchesLeft(g, bv); err != nil {
			t.Fatal(err)
		}
		if selectedBranch != 0 || switches != 0 {
			t.Fatalf("disabled handler selected=%d switches=%d", selectedBranch, switches)
		}
		if err := branchesDown(g, bv); err != nil {
			t.Fatal(err)
		}
		if selectedBranch != 1 {
			t.Fatalf("keyboard branchesDown selected = %d, want 1", selectedBranch)
		}
	})
}
