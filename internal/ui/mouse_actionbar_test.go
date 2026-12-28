package ui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/MPCodeWriter21/Tigo/internal/gocui"
	"github.com/gdamore/tcell/v2"

	"github.com/MPCodeWriter21/Tigo/internal/config"
	"github.com/MPCodeWriter21/Tigo/pkg/db"
)

func setupActionBarGlobals(t *testing.T) string {
	t.Helper()
	oldRoot, oldTasks, oldAll, oldCount := tigoRoot, tasks, allTasks, allTasksCount
	oldSelected, oldCfg := selectedTask, cfg
	oldSearch, oldMenu := searchQuery, taskMenu
	oldChips := activeActionChips
	oldWarning, oldDeletedID, oldDeletedEntry := themeWarning, lastDeletedID, lastDeletedEntry
	t.Cleanup(func() {
		tigoRoot, tasks, allTasks, allTasksCount = oldRoot, oldTasks, oldAll, oldCount
		selectedTask, cfg = oldSelected, oldCfg
		searchQuery, taskMenu = oldSearch, oldMenu
		activeActionChips = oldChips
		themeWarning, lastDeletedID, lastDeletedEntry = oldWarning, oldDeletedID, oldDeletedEntry
	})
	root := t.TempDir()
	tigoRoot = root
	cfg = config.DefaultConfig()
	cfg.UI.Mouse = true
	cfg.ShowClosed = true
	searchQuery = searchQueryType{}
	taskMenu = contextMenuState{}
	activeActionChips = nil
	themeWarning = ""
	lastDeletedID, lastDeletedEntry = "", ""
	if _, err := db.CreateNewTask(root, "Alpha", 50, nil, "", ""); err != nil {
		t.Fatal(err)
	}
	if err := loadTasks(); err != nil {
		t.Fatal(err)
	}
	selectedTask = 0
	return root
}

func actionBarSimLayout(g *gocui.Gui) error {
	maxX, maxY := g.Size()
	for _, spec := range []struct {
		name           string
		x0, y0, x1, y1 int
	}{
		{"tasks", 0, 0, maxX / 3, maxY - 2},
		{"details", maxX/3 + 1, 0, maxX - 1, maxY - 2},
		{"logs", maxX/3 + 1, maxY / 2, maxX - 1, maxY - 2},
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

func setupActionBarSim(t *testing.T, setup func(*gocui.Gui) error) (*gocui.Gui, *gocui.TestingScreen) {
	t.Helper()
	return newSimGui(t, actionBarSimLayout, func(g *gocui.Gui) error {
		if err := initMouseBindings(g); err != nil {
			return err
		}
		if setup != nil {
			return setup(g)
		}
		return nil
	})
}

func clickStatusBar(t *testing.T, g *gocui.Gui, ts *gocui.TestingScreen, cellX int) {
	t.Helper()
	sb, err := g.View("statusBar")
	if err != nil {
		t.Fatal(err)
	}
	x0, y0, _, _ := sb.Dimensions()
	x := x0 + 1 + cellX
	y := y0 + 1
	ts.SendMouseSync(x, y, tcell.ButtonPrimary, tcell.ModNone)
	ts.SendMouseSync(x, y, tcell.ButtonNone, tcell.ModNone)
}

func TestActionChipsGeometryPrefixAndWidths(t *testing.T) {
	actionText, baseChips := buildActionBarText(true)
	prefix := "Showing 12345 of 67890 | "
	suffix := " | H: Show CLOSED | u: Undo delete 20260101-000001"
	plain := prefix + actionText + suffix
	styled := activeTheme.Footer.Render(prefix+actionText) + activeTheme.Footer.Render(" | ") +
		activeTheme.Warning.Render("main") + activeTheme.Warning.Render(" | ! warning") + suffix
	// Prefix plus suffix around action text; warning and git status appended after.
	styled = activeTheme.Footer.Render(plain) + " | " + activeTheme.Warning.Render("main")
	chips := actionChipsForStatus(styled, actionText, baseChips, displayWidth(plain))
	if len(chips) != len(baseChips) {
		t.Fatalf("chips = %d, want %d", len(chips), len(baseChips))
	}
	prefixWidth := displayWidth(prefix)
	plainRunes := []rune(plain)
	for i, chip := range chips {
		wantStart := prefixWidth + baseChips[i].Start
		if chip.Start != wantStart {
			t.Fatalf("chip %d start = %d, want %d", i, chip.Start, wantStart)
		}
		wantText := fmt.Sprintf("[%s %s]", actionBarItems[i].Key, actionBarItems[i].Label)
		got := string(plainRunes[chip.Start : chip.End+1])
		if got != wantText {
			t.Fatalf("chip %d text at [%d,%d] = %q, want %q", i, chip.Start, chip.End, got, wantText)
		}
	}
	visible := displayWidth(plain)
	for col := range visible {
		_, hit := hitActionChip(chips, col)
		isChip := false
		for _, chip := range chips {
			if col >= chip.Start && col <= chip.End {
				isChip = true
				break
			}
		}
		if hit != isChip {
			t.Fatalf("hit at col %d = %v, want %v", col, hit, isChip)
		}
	}

	// Display-width mapping with wide prefix runes.
	widePrefix := "Showing 日本語 123 of 456 | "
	widePlain := widePrefix + actionText
	wideChips := actionChipsForStatus(widePlain, actionText, baseChips, displayWidth(widePlain))
	if len(wideChips) != len(baseChips) {
		t.Fatalf("wide chips = %d, want %d", len(wideChips), len(baseChips))
	}
	wideOffset := displayWidth(widePrefix)
	if wideChips[0].Start != wideOffset {
		t.Fatalf("wide chip start = %d, want display offset %d", wideChips[0].Start, wideOffset)
	}

	// Terminal width clipping: keep visible extent only.
	clipWidth := chips[1].Start + 4
	clipped := actionChipsForStatus(styled, actionText, baseChips, clipWidth)
	if len(clipped) != 2 {
		t.Fatalf("clipped chips = %+v, want 2 visible", clipped)
	}
	if clipped[0] != chips[0] {
		t.Fatalf("first clipped chip = %+v, want untouched %+v", clipped[0], chips[0])
	}
	if clipped[1].End != clipWidth-1 {
		t.Fatalf("second clipped end = %d, want %d", clipped[1].End, clipWidth-1)
	}
	if tiny := actionChipsForStatus(styled, actionText, baseChips, chips[0].Start); len(tiny) != 0 {
		t.Fatalf("tiny width chips = %+v, want none", tiny)
	}
}

func TestActionBarClickBoundariesAllChips(t *testing.T) {
	type actionExpect struct {
		key  string
		view string
		// title, when non-nil, checks the opened task dialog title buffer.
		title *string
	}
	alpha := "Alpha"
	empty := ""
	expectations := []actionExpect{
		{"n", "taskDialogTitle", &empty},
		{"e", "taskDialogTitle", &alpha},
		{"d", "deleteDialog", nil},
		{"s", "sort", nil},
		{"/", "search", nil},
		{"?", "help", nil},
	}
	for _, exp := range expectations {
		for _, boundary := range []string{"start", "middle", "end"} {
			t.Run(exp.key+"_"+boundary, func(t *testing.T) {
				setupActionBarGlobals(t)
				g, ts := setupActionBarSim(t, nil)
				if len(activeActionChips) != len(actionBarItems) {
					t.Fatalf("active chips = %+v", activeActionChips)
				}
				var chip actionChip
				for _, c := range activeActionChips {
					if c.Key == exp.key {
						chip = c
						break
					}
				}
				if chip.Label == "" {
					t.Fatalf("chip %q not found", exp.key)
				}
				col := chip.Start
				switch boundary {
				case "middle":
					col = (chip.Start + chip.End) / 2
				case "end":
					col = chip.End
				}
				clickStatusBar(t, g, ts, col)
				cur := g.CurrentView()
				if cur == nil || cur.Name() != exp.view {
					t.Fatalf("click at %s (%d) opened %v, want %s", boundary, col, cur, exp.view)
				}
				if exp.title != nil {
					tv, err := g.View("taskDialogTitle")
					if err != nil {
						t.Fatal(err)
					}
					if got := strings.TrimSpace(tv.Buffer()); got != *exp.title {
						t.Fatalf("title buffer = %q, want %q", got, *exp.title)
					}
				}
			})
		}
	}
}

func TestActionBarNonChipClicksDoNothing(t *testing.T) {
	setupActionBarGlobals(t)
	g, ts := setupActionBarSim(t, nil)
	sb, _ := g.View("statusBar")
	line, err := sb.Line(0)
	if err != nil {
		t.Fatal(err)
	}
	plain := stripANSI(line)
	width := displayWidth(plain)
	if len(activeActionChips) == 0 {
		t.Fatal("no active chips")
	}
	for col := range width {
		if _, hit := hitActionChip(activeActionChips, col); hit {
			continue
		}
		clickStatusBar(t, g, ts, col)
		if cur := g.CurrentView(); cur == nil || cur.Name() != "tasks" {
			t.Fatalf("non-chip click col %d changed focus to %v", col, cur)
		}
		for _, name := range []string{"taskDialogTitle", "deleteDialog", "sort", "search", "help"} {
			if _, err := g.View(name); err == nil {
				t.Fatalf("non-chip click col %d opened view %s", col, name)
			}
		}
	}
}

func TestActionBarPrefixCountWidths(t *testing.T) {
	for _, count := range []int{1, 9, 10, 999, 123456} {
		t.Run(fmt.Sprintf("count_%d", count), func(t *testing.T) {
			setupActionBarGlobals(t)
			allTasksCount = count
			g, ts := setupActionBarSim(t, nil)
			prefix := fmt.Sprintf("Showing %d of %d | ", len(tasks), count)
			wantOffset := displayWidth(prefix)
			if len(activeActionChips) != len(actionBarItems) {
				t.Fatalf("active chips = %+v", activeActionChips)
			}
			if activeActionChips[0].Start != wantOffset {
				t.Fatalf("first chip start = %d, want prefix width %d", activeActionChips[0].Start, wantOffset)
			}
			sb, _ := g.View("statusBar")
			line, err := sb.Line(0)
			if err != nil {
				t.Fatal(err)
			}
			runes := []rune(stripANSI(line))
			for i, chip := range activeActionChips {
				want := fmt.Sprintf("[%s %s]", actionBarItems[i].Key, actionBarItems[i].Label)
				if got := string(runes[chip.Start : chip.End+1]); got != want {
					t.Fatalf("count %d chip %d text = %q, want %q", count, i, got, want)
				}
			}
			var helpChip actionChip
			for _, c := range activeActionChips {
				if c.Key == "?" {
					helpChip = c
				}
			}
			clickStatusBar(t, g, ts, helpChip.Start)
			if cur := g.CurrentView(); cur == nil || cur.Name() != "help" {
				t.Fatalf("count %d help click opened %v", count, cur)
			}
		})
	}
}

func TestActionBarHelpOriginAndCursorRestore(t *testing.T) {
	setupActionBarGlobals(t)
	g, ts := newSimGui(t, func(g *gocui.Gui) error {
		if err := actionBarSimLayout(g); err != nil {
			return err
		}
		details, _ := g.View("details")
		if _, err := g.SetCurrentView("details"); err != nil {
			return err
		}
		if err := details.SetCursor(0, 1); err != nil {
			return err
		}
		g.Cursor = true
		return updateViews(g)
	}, func(g *gocui.Gui) error {
		return initMouseBindings(g)
	})
	details, _ := g.View("details")
	beforeX, beforeY := details.Cursor()
	beforeOX, beforeOY := details.Origin()

	var helpChip actionChip
	for _, c := range activeActionChips {
		if c.Key == "?" {
			helpChip = c
		}
	}
	clickStatusBar(t, g, ts, helpChip.Start)
	if cur := g.CurrentView(); cur == nil || cur.Name() != "help" {
		t.Fatalf("help focus = %v, want help", cur)
	}
	hv, err := g.View("help")
	if err != nil {
		t.Fatal(err)
	}
	if buf := hv.Buffer(); !strings.Contains(buf, "Show blame for the current line") ||
		!strings.Contains(buf, "Copy the selected detail to the clipboard") {
		t.Fatalf("help buffer missing details bindings: %q", buf)
	}
	if strings.Contains(hv.Buffer(), "Show blame summary") {
		t.Fatal("help for details unexpectedly used tasks bindings")
	}
	ts.SendKeySync(gocui.KeyEsc)
	if cur := g.CurrentView(); cur == nil || cur.Name() != "details" {
		t.Fatalf("after help close focus = %v, want details", cur)
	}
	if _, err := g.View("help"); err == nil {
		t.Fatal("help view still exists after close")
	}
	if cx, cy := details.Cursor(); cx != beforeX || cy != beforeY {
		t.Fatalf("details cursor = %d,%d, want %d,%d", cx, cy, beforeX, beforeY)
	}
	if ox, oy := details.Origin(); ox != beforeOX || oy != beforeOY {
		t.Fatalf("details origin = %d,%d, want %d,%d", ox, oy, beforeOX, beforeOY)
	}
	if !g.Cursor {
		t.Fatal("help close did not restore terminal cursor visibility")
	}
}

func TestActionBarMouseDisabledHidesChips(t *testing.T) {
	setupActionBarGlobals(t)
	cfg.UI.Mouse = false
	g, ts := setupActionBarSim(t, nil)
	if len(activeActionChips) != 0 {
		t.Fatalf("active chips with mouse disabled = %+v", activeActionChips)
	}
	sb, _ := g.View("statusBar")
	line, err := sb.Line(0)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(line, "[") {
		t.Fatalf("mouse-disabled status line shows chips: %q", line)
	}
	beforeX, beforeY := sb.Cursor()
	for _, col := range []int{0, 5, 15, 25, 35, 45, 55} {
		clickStatusBar(t, g, ts, col)
	}
	if cur := g.CurrentView(); cur == nil || cur.Name() != "tasks" {
		t.Fatalf("mouse-disabled click changed focus to %v", cur)
	}
	for _, name := range []string{"taskDialogTitle", "deleteDialog", "sort", "search", "help"} {
		if _, err := g.View(name); err == nil {
			t.Fatalf("mouse-disabled click opened view %s", name)
		}
	}
	if cx, cy := sb.Cursor(); cx != beforeX || cy != beforeY {
		t.Fatalf("mouse-disabled click moved status cursor to %d,%d", cx, cy)
	}
	if _, err := sb.Line(0); err != nil {
		t.Fatal(err)
	}
}
