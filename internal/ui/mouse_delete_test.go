package ui

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/MPCodeWriter21/Tigo/internal/gocui"

	"github.com/MPCodeWriter21/Tigo/internal/config"
	"github.com/MPCodeWriter21/Tigo/pkg/db"
)

func setupDeleteDialogTest(t *testing.T) (*gocui.Gui, *gocui.View, string) {
	t.Helper()
	oldRoot, oldTasks, oldAll, oldCount := tigoRoot, tasks, allTasks, allTasksCount
	oldSelected, oldCfg := selectedTask, cfg
	oldSearch := searchQuery
	t.Cleanup(func() {
		tigoRoot, tasks, allTasks, allTasksCount = oldRoot, oldTasks, oldAll, oldCount
		selectedTask, cfg = oldSelected, oldCfg
		searchQuery = oldSearch
	})

	root := t.TempDir()
	tigoRoot = root
	cfg = config.DefaultConfig()
	cfg.UI.Mouse = true
	searchQuery = searchQueryType{}
	selectedTask = 0

	id := "20260101-000001"
	dir := filepath.Join(root, id)
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	content := "# Delete Me\n\n- STATUS: OPEN\n- PRIORITY: 50\n\nbody\n"
	if err := os.WriteFile(filepath.Join(dir, "TASK.md"), []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	if err := loadTasks(); err != nil {
		t.Fatal(err)
	}

	g, err := gocui.NewGui(gocui.OutputSimulator, true)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"tasks", "details", "statusBar"} {
		if _, err := g.SetView(name, 0, 0, 30, 8, 0); err != nil && err != gocui.ErrUnknownView {
			t.Fatal(err)
		}
	}
	dv, err := g.SetView("deleteDialog", 5, 5, 50, 7, 0)
	if err != nil && err != gocui.ErrUnknownView {
		t.Fatal(err)
	}
	writelnThemed(dv, "Move this task to trash? [Enter] Delete  [Esc] Cancel")
	if _, err := g.SetCurrentView("deleteDialog"); err != nil {
		t.Fatal(err)
	}
	return g, dv, dir
}

func TestDeleteDialogButtonsANSIUnicodeDisplayColumns(t *testing.T) {
	line := "\x1b[38;2;1;2;3m削除しますか？ [Enter] Delete  [Esc] Cancel\x1b[0m"
	confirm, cancel, hasConfirm, hasCancel := deleteDialogButtons(line)
	if !hasConfirm || !hasCancel {
		t.Fatalf("hitboxes missing: confirm=%v cancel=%v", hasConfirm, hasCancel)
	}
	prefix := displayWidth("削除しますか？ ")
	if confirm.Start != prefix || confirm.End != prefix+displayWidth("[Enter] Delete") {
		t.Fatalf("confirm span = %+v, want [%d,%d)", confirm, prefix, prefix+displayWidth("[Enter] Delete"))
	}
	if cancel.Start != confirm.End+2 || cancel.End != cancel.Start+displayWidth("[Esc] Cancel") {
		t.Fatalf("cancel span = %+v, confirm=%+v", cancel, confirm)
	}
}

func TestDeleteDialogMouseSafety(t *testing.T) {
	t.Run("non-confirm clicks do nothing", func(t *testing.T) {
		g, dv, dir := setupDeleteDialogTest(t)
		line, _ := dv.Line(0)
		confirm, cancel, _, _ := deleteDialogButtons(line)
		for _, col := range []int{0, confirm.Start - 1, confirm.End, confirm.End + 1, cancel.End} {
			if err := dv.SetCursor(col, 0); err != nil {
				t.Fatal(err)
			}
			if err := deleteDialogMouseLeft(g, dv); err != nil {
				t.Fatalf("col %d: %v", col, err)
			}
			if _, err := os.Stat(dir); err != nil {
				t.Fatalf("col %d deleted task: %v", col, err)
			}
			if _, err := g.View("deleteDialog"); err != nil {
				t.Fatalf("col %d unexpectedly closed dialog: %v", col, err)
			}
		}
	})

	t.Run("cancel hitbox cancels", func(t *testing.T) {
		g, dv, dir := setupDeleteDialogTest(t)
		line, _ := dv.Line(0)
		_, cancel, _, _ := deleteDialogButtons(line)
		if err := dv.SetCursor(cancel.End-1, 0); err != nil {
			t.Fatal(err)
		}
		if err := deleteDialogMouseLeft(g, dv); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(dir); err != nil {
			t.Fatalf("cancel deleted task: %v", err)
		}
		if _, err := g.View("deleteDialog"); err == nil {
			t.Fatal("cancel did not close dialog")
		}
	})

	t.Run("confirm hitbox confirms", func(t *testing.T) {
		g, dv, dir := setupDeleteDialogTest(t)
		line, _ := dv.Line(0)
		confirm, _, _, _ := deleteDialogButtons(line)
		if err := dv.SetCursor(confirm.Start, 0); err != nil {
			t.Fatal(err)
		}
		if err := deleteDialogMouseLeft(g, dv); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(dir); !os.IsNotExist(err) {
			t.Fatalf("confirm left task directory present: %v", err)
		}
		if matches, _ := filepath.Glob(filepath.Join(db.TrashDir(tigoRoot), "*.json")); len(matches) == 0 {
			t.Fatal("confirm did not create a trash entry")
		}
	})

	t.Run("line error never confirms", func(t *testing.T) {
		g, dv, dir := setupDeleteDialogTest(t)
		dv.Clear()
		// Clear leaves an empty buffer; make Line(0) fail explicitly.
		dv.SetLine(0, "")
		// Replace with a view whose first line lookup fails by deleting all lines is not exposed;
		// a fresh view has no lines and Line(0) returns ErrInvalidPoint.
		g2, err := gocui.NewGui(gocui.OutputSimulator, true)
		if err != nil {
			t.Fatal(err)
		}
		empty, err := g2.SetView("deleteDialog", 5, 5, 50, 7, 0)
		if err != nil && err != gocui.ErrUnknownView {
			t.Fatal(err)
		}
		if _, err := empty.Line(0); err == nil {
			t.Fatal("expected Line(0) error on empty view")
		}
		if err := deleteDialogMouseLeft(g2, empty); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(dir); err != nil {
			t.Fatalf("line error deleted task: %v", err)
		}
		if _, err := g2.View("deleteDialog"); err != nil {
			t.Fatalf("line error closed dialog: %v", err)
		}
		_ = g
		_ = dv
	})

	t.Run("mouse disabled no-op", func(t *testing.T) {
		g, dv, dir := setupDeleteDialogTest(t)
		cfg.UI.Mouse = false
		line, _ := dv.Line(0)
		confirm, _, _, _ := deleteDialogButtons(line)
		if err := dv.SetCursor(confirm.Start, 0); err != nil {
			t.Fatal(err)
		}
		if err := deleteDialogMouseLeft(g, dv); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(dir); err != nil {
			t.Fatalf("disabled mouse deleted task: %v", err)
		}
		if _, err := g.View("deleteDialog"); err != nil {
			t.Fatalf("disabled mouse closed dialog: %v", err)
		}
	})
}
