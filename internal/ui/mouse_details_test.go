package ui

import (
	"strings"
	"testing"

	"github.com/MPCodeWriter21/Tigo/internal/gocui"
	"github.com/gdamore/tcell/v2"

	"github.com/MPCodeWriter21/Tigo/internal/config"
	"github.com/MPCodeWriter21/Tigo/pkg/db"
	"github.com/MPCodeWriter21/Tigo/pkg/task"
)

type detailsFixture struct {
	g         *gocui.Gui
	details   *gocui.View
	root      string
	alphaID   string
	betaID    string
	beta      *task.Task
	clipboard *string
	copyCount *int
	restoreFn func()
}

func setupDetailsFixture(t *testing.T, width int, desc string) *detailsFixture {
	t.Helper()
	oldRoot, oldTasks, oldAll, oldCount := tigoRoot, tasks, allTasks, allTasksCount
	oldSelected, oldCfg := selectedTask, cfg
	oldSearch, oldMenu := searchQuery, taskMenu
	oldClipboard := clipboardWrite
	oldDetail := currentDetail
	t.Cleanup(func() {
		tigoRoot, tasks, allTasks, allTasksCount = oldRoot, oldTasks, oldAll, oldCount
		selectedTask, cfg = oldSelected, oldCfg
		searchQuery, taskMenu = oldSearch, oldMenu
		clipboardWrite = oldClipboard
		currentDetail = oldDetail
	})

	root := t.TempDir()
	tigoRoot = root
	cfg = config.DefaultConfig()
	cfg.UI.Mouse = true
	cfg.ShowClosed = true
	searchQuery = searchQueryType{}
	taskMenu = contextMenuState{}

	alphaID, err := db.CreateNewTask(root, "Alpha Task", 10, []string{"a"}, "", "alpha")
	if err != nil {
		t.Fatal(err)
	}
	betaID, err := db.CreateNewTask(root, "Beta Task", 75, []string{"one", "two"}, "2030-01-02", desc)
	if err != nil {
		t.Fatal(err)
	}
	if err := loadTasks(); err != nil {
		t.Fatal(err)
	}
	selectedTask = indexOfTaskID(betaID)

	g, err := gocui.NewGui(gocui.OutputSimulator, true)
	if err != nil {
		t.Fatal(err)
	}
	for _, spec := range []struct {
		name           string
		x0, y0, x1, y1 int
	}{
		{"tasks", 42, 0, 78, 8},
		{"details", 0, 0, width, 14},
		{"logs", 42, 9, 78, 15},
		{"statusBar", -1, 20, 79, 22},
	} {
		if _, err := g.SetView(spec.name, spec.x0, spec.y0, spec.x1, spec.y1, 0); err != nil && err != gocui.ErrUnknownView {
			t.Fatal(err)
		}
	}
	details, _ := g.View("details")
	details.Wrap = true
	if _, err := g.SetCurrentView("tasks"); err != nil {
		t.Fatal(err)
	}
	if err := updateViews(g); err != nil {
		t.Fatal(err)
	}
	selected := tasks[indexOfTaskID(betaID)]
	copied := ""
	copyCount := 0
	clipboardWrite = func(s string) error {
		copied = s
		copyCount++
		return nil
	}
	return &detailsFixture{
		g: g, details: details, root: root, alphaID: alphaID, betaID: betaID, beta: selected,
		clipboard: &copied, copyCount: &copyCount,
	}
}

func detailsLineIndex(lines []string, prefix string) int {
	for i, line := range lines {
		if strings.HasPrefix(stripANSI(line), prefix) {
			return i
		}
	}
	return -1
}

func visualRowOfBufferLine(v *gocui.View, lineIdx int) int {
	lines := v.BufferLines()
	width, _ := v.Size()
	row := 0
	for i, line := range lines {
		if i == lineIdx {
			return row
		}
		row += len(wrapRunes([]rune(line), width))
	}
	return row
}

func TestResolveDetailsTargetFields(t *testing.T) {
	desc := "first line\nlink https://example.com/path here\nsee " + "20260101-000001"
	fx := setupDetailsFixture(t, 50, desc)
	// Rebuild with the real Alpha task ID embedded in the description.
	_ = fx
	t.Run("fields", func(t *testing.T) {
		fx := setupDetailsFixture(t, 50, "first line\nsecond line\nthird line")
		details := fx.details
		lines := details.BufferLines()
		clickValue := func(prefix, value string, offset int) detailsTarget {
			t.Helper()
			lineIdx := detailsLineIndex(lines, prefix)
			if lineIdx < 0 {
				t.Fatalf("line prefix %q not found in %#v", prefix, lines)
			}
			cellX := len([]rune(prefix)) + offset
			target, ok := resolveDetailsTarget(details, fx.beta, cellX, lineIdx)
			if !ok {
				t.Fatalf("resolve %s failed", prefix)
			}
			if target.TaskID != fx.betaID {
				t.Fatalf("%s target task = %q, want %q", prefix, target.TaskID, fx.betaID)
			}
			if target.Value != value {
				t.Fatalf("%s value = %q, want %q", prefix, target.Value, value)
			}
			return target
		}

		idTarget := clickValue("ID: ", fx.betaID, 3)
		if idTarget.Field != detailFieldID || idTarget.Editable {
			t.Fatalf("ID target = %+v, want non-editable ID", idTarget)
		}
		if idTarget.CaretCol != 3 {
			t.Fatalf("ID caret col = %d, want 3", idTarget.CaretCol)
		}

		titleTarget := clickValue("Title: ", "Beta Task", 5)
		if titleTarget.Field != detailFieldTitle || !titleTarget.Editable || titleTarget.CaretCol != 5 {
			t.Fatalf("Title target = %+v", titleTarget)
		}
		// Clicking the label clamps the caret to the start of the value.
		labelLine := detailsLineIndex(lines, "Title: ")
		labelTarget, _ := resolveDetailsTarget(details, fx.beta, 2, labelLine)
		if labelTarget.CaretCol != 0 {
			t.Fatalf("label click caret col = %d, want 0", labelTarget.CaretCol)
		}
		// Clicking past the end clamps to the value length.
		farTarget, _ := resolveDetailsTarget(details, fx.beta, 90, labelLine)
		if farTarget.CaretCol != len("Beta Task") {
			t.Fatalf("far click caret col = %d, want %d", farTarget.CaretCol, len("Beta Task"))
		}

		statusTarget := clickValue("Status: ", "OPEN", 2)
		if statusTarget.Field != detailFieldStatus || statusTarget.Editable {
			t.Fatalf("Status target = %+v, want non-editable Status", statusTarget)
		}
		priorityTarget := clickValue("Priority: ", "75", 1)
		if priorityTarget.Field != detailFieldPriority || !priorityTarget.Editable || priorityTarget.CaretCol != 1 {
			t.Fatalf("Priority target = %+v", priorityTarget)
		}
		dueTarget := clickValue("Due Date: ", "2030-01-02", 4)
		if dueTarget.Field != detailFieldDueDate || !dueTarget.Editable || dueTarget.CaretCol != 4 {
			t.Fatalf("Due target = %+v", dueTarget)
		}

		// Tags line: click inside first and second tags.
		tagsLineIdx := detailsLineIndex(lines, "Tags: ")
		if tagsLineIdx < 0 {
			t.Fatalf("tags line missing: %#v", lines)
		}
		tagOne, _ := resolveDetailsTarget(details, fx.beta, len("Tags: ")+1, tagsLineIdx)
		if tagOne.Field != detailFieldTags || !tagOne.Editable || tagOne.Value != "one" || tagOne.CaretCol != 1 {
			t.Fatalf("first tag target = %+v", tagOne)
		}
		tagTwo, _ := resolveDetailsTarget(details, fx.beta, len("Tags: ")+4, tagsLineIdx)
		if tagTwo.Value != "two" || tagTwo.CaretCol != 5 {
			t.Fatalf("second tag target = %+v, want value two caret 5", tagTwo)
		}

		// Description lines.
		descHeader := detailsLineIndex(lines, "Description:")
		if descHeader < 0 {
			t.Fatalf("description header missing: %#v", lines)
		}
		descLine0, _ := resolveDetailsTarget(details, fx.beta, 3, descHeader+1)
		if descLine0.Field != detailFieldDescription || !descLine0.Editable || descLine0.Value != "first line" || descLine0.CaretLine != 0 || descLine0.CaretCol != 3 {
			t.Fatalf("description line 0 target = %+v", descLine0)
		}
		descLine1, _ := resolveDetailsTarget(details, fx.beta, 6, descHeader+2)
		if descLine1.Value != "second line" || descLine1.CaretLine != 1 || descLine1.CaretCol != 6 {
			t.Fatalf("description line 1 target = %+v", descLine1)
		}
		headerTarget, _ := resolveDetailsTarget(details, fx.beta, 4, descHeader)
		if headerTarget.Field != detailFieldDescription || headerTarget.Value != "first line\nsecond line\nthird line" || headerTarget.CaretLine != 0 || headerTarget.CaretCol != 0 {
			t.Fatalf("description header target = %+v", headerTarget)
		}
	})

	t.Run("link copy does not follow", func(t *testing.T) {
		desc := "link https://example.com/path here"
		fx := setupDetailsFixture(t, 60, desc)
		lines := fx.details.BufferLines()
		header := detailsLineIndex(lines, "Description:")
		line := "link https://example.com/path here"
		col := strings.Index(line, "https://") + 4
		target, ok := resolveDetailsTarget(fx.details, fx.beta, col, header+1)
		if !ok {
			t.Fatal("resolve link target failed")
		}
		if target.Field != detailFieldDescription || target.Value != "https://example.com/path" {
			t.Fatalf("link target = %+v, want URL copy value", target)
		}
		if target.CaretLine != 0 || target.CaretCol != col {
			t.Fatalf("link caret = %d,%d, want 0,%d", target.CaretLine, target.CaretCol, col)
		}
	})

	t.Run("task ID in description is description text", func(t *testing.T) {
		fx := setupDetailsFixture(t, 60, "placeholder")
		desc := "see " + fx.alphaID + " for context"
		fx.beta.Description = desc
		if err := updateViews(fx.g); err != nil {
			t.Fatal(err)
		}
		lines := fx.details.BufferLines()
		header := detailsLineIndex(lines, "Description:")
		col := len([]rune("see ")) + 3
		target, ok := resolveDetailsTarget(fx.details, fx.beta, col, header+1)
		if !ok {
			t.Fatal("resolve task ID target failed")
		}
		if target.Field != detailFieldDescription || target.CaretLine != 0 || target.CaretCol != col {
			t.Fatalf("task ID description target = %+v", target)
		}
		if target.Value != desc {
			t.Fatalf("task ID description copy = %q, want whole line", target.Value)
		}
	})
}

func TestResolveDetailsTargetScrollAndWrappedDescription(t *testing.T) {
	desc := "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789\nsecond line"
	fx := setupDetailsFixture(t, 13, desc)
	loaded := tasks[indexOfTaskID(fx.betaID)]
	loaded.DueDate = ""
	loaded.DueDateTime = nil
	if err := updateViews(fx.g); err != nil {
		t.Fatal(err)
	}
	details := fx.details
	lines := details.BufferLines()
	priorityLine := detailsLineIndex(lines, "Priority: ")
	tagsLine := detailsLineIndex(lines, "Tags: ")
	header := detailsLineIndex(lines, "Description:")
	if priorityLine < 0 || tagsLine < 0 || header < 0 {
		t.Fatalf("details lines missing: %#v", lines)
	}
	if header != 6 {
		t.Fatalf("description header line = %d, want 6", header)
	}
	// Simulate a scrolled view: origin oy=3 scrolls off the first visual rows.
	if err := details.SetOrigin(0, 3); err != nil {
		t.Fatal(err)
	}
	priorityCellY := visualRowOfBufferLine(details, priorityLine) - 3
	priority, ok := resolveDetailsTarget(details, loaded, len("Priority: ")+1, priorityCellY)
	if !ok || priority.Field != detailFieldPriority || priority.Value != "75" || priority.CaretCol != 1 {
		t.Fatalf("scrolled priority target = %+v ok=%v cellY=%d", priority, ok, priorityCellY)
	}
	tagsCellY := visualRowOfBufferLine(details, tagsLine) - 3
	tags, ok := resolveDetailsTarget(details, loaded, len("Tags: ")+4, tagsCellY)
	if !ok || tags.Field != detailFieldTags || tags.Value != "two" {
		t.Fatalf("scrolled tags target = %+v ok=%v cellY=%d", tags, ok, tagsCellY)
	}
	headerCellY := visualRowOfBufferLine(details, header) - 3
	descTarget, ok := resolveDetailsTarget(details, loaded, 0, headerCellY)
	if !ok || descTarget.Field != detailFieldDescription || descTarget.CaretLine != 0 || descTarget.CaretCol != 0 {
		t.Fatalf("scrolled description header target = %+v ok=%v", descTarget, ok)
	}
	descLine0Row := visualRowOfBufferLine(details, header+1)
	// Width 12 wraps the 36-rune first line into three visual chunks.
	chunk1, ok := resolveDetailsTarget(details, loaded, 6, descLine0Row+1-3)
	if !ok || chunk1.Field != detailFieldDescription || chunk1.CaretLine != 0 || chunk1.CaretCol != 12+6 {
		t.Fatalf("wrapped chunk1 target = %+v ok=%v", chunk1, ok)
	}
	chunk2, ok := resolveDetailsTarget(details, loaded, 3, descLine0Row+2-3)
	if !ok || chunk2.CaretCol != 24+3 {
		t.Fatalf("wrapped chunk2 target = %+v ok=%v", chunk2, ok)
	}
	secondRow := visualRowOfBufferLine(details, header+2)
	second, ok := resolveDetailsTarget(details, loaded, 4, secondRow-3)
	if !ok || second.CaretLine != 1 || second.CaretCol != 4 || second.Value != "second line" {
		t.Fatalf("second wrapped line target = %+v ok=%v", second, ok)
	}
	// Clicking past the end of a short wrapped line clamps to its logical end.
	clamped, ok := resolveDetailsTarget(details, loaded, 11, secondRow-3)
	if !ok || clamped.CaretLine != 1 || clamped.CaretCol != len("second line") {
		t.Fatalf("wrapped clamp target = %+v ok=%v", clamped, ok)
	}
	// Selecting the description line can add a highlight space in the view
	// buffer; clamping still uses the real task value length.
	if _, err := fx.g.SetCurrentView("details"); err != nil {
		t.Fatal(err)
	}
	if err := details.SetCursor(0, header+2); err != nil {
		t.Fatal(err)
	}
	if err := updateViews(fx.g); err != nil {
		t.Fatal(err)
	}
	_ = details.SetOrigin(0, 3)
	selectedClamp, ok := resolveDetailsTarget(details, loaded, 11, secondRow-3)
	if !ok || selectedClamp.CaretLine != 1 || selectedClamp.CaretCol != len("second line") {
		t.Fatalf("selected wrapped clamp target = %+v ok=%v", selectedClamp, ok)
	}
}

func TestDetailsContextMenuCopyTargets(t *testing.T) {
	fx := setupDetailsFixture(t, 60, "first line\nlink https://example.com/path here")
	lines := fx.details.BufferLines()
	header := detailsLineIndex(lines, "Description:")
	tagsLine := detailsLineIndex(lines, "Tags: ")
	cases := []struct {
		name string
		x, y int
		want string
	}{
		{"ID", 6, detailsLineIndex(lines, "ID: "), fx.betaID},
		{"Title", len("Title: ") + 4, detailsLineIndex(lines, "Title: "), "Beta Task"},
		{"Status", len("Status: "), detailsLineIndex(lines, "Status: "), "OPEN"},
		{"Priority", len("Priority: ") + 1, detailsLineIndex(lines, "Priority: "), "75"},
		{"Due Date", len("Due Date: ") + 5, detailsLineIndex(lines, "Due Date: "), "2030-01-02"},
		{"Tags", len("Tags: ") + 4, tagsLine, "two"},
		{"Description line", 3, header + 1, "first line"},
		{"Description URL", len("link ") + 3, header + 2, "https://example.com/path"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// Reset clipboard counter and selection each run.
			*fx.copyCount = 0
			*fx.clipboard = ""
			selectedTask = indexOfTaskID(fx.betaID)
			if err := updateViews(fx.g); err != nil {
				t.Fatal(err)
			}
			target, ok := resolveDetailsTarget(fx.details, fx.beta, tc.x, tc.y)
			if !ok {
				t.Fatal("resolve target failed")
			}
			if err := openDetailsContextMenu(fx.g, 2, 2, target); err != nil {
				t.Fatal(err)
			}
			if taskMenu.Kind != "details" || taskMenu.TaskID != fx.betaID {
				t.Fatalf("menu state = %+v", taskMenu)
			}
			selectMenuLabel(t, "Copy")
			// Change ambient selection before executing; copied value must be
			// the captured target's value.
			selectedTask = indexOfTaskID(fx.alphaID)
			if err := contextMenuExecute(fx.g, nil); err != nil {
				t.Fatal(err)
			}
			if *fx.copyCount != 1 {
				t.Fatalf("clipboard writes = %d, want 1", *fx.copyCount)
			}
			if *fx.clipboard != tc.want {
				t.Fatalf("copied = %q, want %q", *fx.clipboard, tc.want)
			}
			if taskMenu.Active {
				t.Fatal("menu still active after copy")
			}
			if cur := fx.g.CurrentView(); cur == nil || cur.Name() != "details" {
				t.Fatalf("focus after copy = %v, want details", cur)
			}
			if fx.details.Buffer() == "" {
				t.Fatal("details buffer unexpectedly cleared")
			}
		})
	}
}

func TestDetailsContextMenuEditFocusAndActions(t *testing.T) {
	t.Run("title caret and captured task", func(t *testing.T) {
		fx := setupDetailsFixture(t, 60, "first line\nsecond line")
		lines := fx.details.BufferLines()
		titleLine := detailsLineIndex(lines, "Title: ")
		target, ok := resolveDetailsTarget(fx.details, fx.beta, len("Title: ")+5, titleLine)
		if !ok {
			t.Fatal("resolve title failed")
		}
		if err := openDetailsContextMenu(fx.g, 1, 1, target); err != nil {
			t.Fatal(err)
		}
		selectMenuLabel(t, "Edit")
		selectedTask = indexOfTaskID(fx.alphaID)
		if err := contextMenuExecute(fx.g, nil); err != nil {
			t.Fatal(err)
		}
		if cur := fx.g.CurrentView(); cur == nil || cur.Name() != "taskDialogTitle" {
			t.Fatalf("edit focus = %v, want taskDialogTitle", cur)
		}
		title, _ := fx.g.View("taskDialogTitle")
		if strings.TrimSpace(title.Buffer()) != "Beta Task" {
			t.Fatalf("edit buffer = %q, want Beta Task", title.Buffer())
		}
		if cx, cy := title.Cursor(); cx != 5 || cy != 0 {
			t.Fatalf("title caret = %d,%d, want 5,0", cx, cy)
		}
		expectedTask := indexOfTaskID(fx.betaID)
		if selectedTask != expectedTask {
			t.Fatalf("selectedTask = %d, want captured %d", selectedTask, expectedTask)
		}
		title.EditWrite('X')
		if got := title.Buffer(); got != "Beta XTask" {
			t.Fatalf("edit after typing = %q, want %q", got, "Beta XTask")
		}
	})

	t.Run("priority caret accounts for centered padding", func(t *testing.T) {
		fx := setupDetailsFixture(t, 60, "desc")
		lines := fx.details.BufferLines()
		line := detailsLineIndex(lines, "Priority: ")
		target, _ := resolveDetailsTarget(fx.details, fx.beta, len("Priority: ")+1, line)
		if err := openDetailsContextMenu(fx.g, 1, 1, target); err != nil {
			t.Fatal(err)
		}
		selectMenuLabel(t, "Edit")
		if err := contextMenuExecute(fx.g, nil); err != nil {
			t.Fatal(err)
		}
		pv, err := fx.g.View("taskDialogPriority")
		if err != nil {
			t.Fatal(err)
		}
		buf := pv.Buffer()
		start := strings.Index(buf, "75")
		if start < 0 {
			t.Fatalf("priority dialog buffer = %q", buf)
		}
		wantCol := len([]rune(buf[:start])) + 1
		if cx, cy := pv.Cursor(); cx != wantCol || cy != 0 {
			t.Fatalf("priority caret = %d,%d, want %d,0", cx, cy, wantCol)
		}
	})

	t.Run("due date caret", func(t *testing.T) {
		fx := setupDetailsFixture(t, 60, "desc")
		lines := fx.details.BufferLines()
		dueLine := detailsLineIndex(lines, "Due Date: ")
		dueTarget, _ := resolveDetailsTarget(fx.details, fx.beta, len("Due Date: ")+4, dueLine)
		if err := openDetailsContextMenu(fx.g, 1, 1, dueTarget); err != nil {
			t.Fatal(err)
		}
		selectMenuLabel(t, "Edit")
		if err := contextMenuExecute(fx.g, nil); err != nil {
			t.Fatal(err)
		}
		dueView, err := fx.g.View("taskDialogDueDate")
		if err != nil {
			t.Fatal(err)
		}
		if cx, cy := dueView.Cursor(); cx != 4 || cy != 0 {
			t.Fatalf("due caret = %d,%d, want 4,0", cx, cy)
		}
	})

	t.Run("tags caret", func(t *testing.T) {
		fx := setupDetailsFixture(t, 60, "desc")
		lines := fx.details.BufferLines()
		tagsLine := detailsLineIndex(lines, "Tags: ")
		tagsTarget, _ := resolveDetailsTarget(fx.details, fx.beta, len("Tags: ")+4, tagsLine)
		if err := openDetailsContextMenu(fx.g, 1, 1, tagsTarget); err != nil {
			t.Fatal(err)
		}
		selectMenuLabel(t, "Edit")
		if err := contextMenuExecute(fx.g, nil); err != nil {
			t.Fatal(err)
		}
		tagsView, err := fx.g.View("taskDialogTags")
		if err != nil {
			t.Fatal(err)
		}
		if cx, cy := tagsView.Cursor(); cx != 5 || cy != 0 {
			t.Fatalf("tags caret = %d,%d, want 5,0", cx, cy)
		}
		if got := strings.TrimSpace(tagsView.Buffer()); got != "one, two" {
			t.Fatalf("tags dialog buffer = %q", got)
		}
	})

	t.Run("wrapped scrolled description caret", func(t *testing.T) {
		desc := "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789\nsecond line"
		fx := setupDetailsFixture(t, 13, desc)
		loaded := tasks[indexOfTaskID(fx.betaID)]
		loaded.DueDate = ""
		loaded.DueDateTime = nil
		if err := updateViews(fx.g); err != nil {
			t.Fatal(err)
		}
		lines := fx.details.BufferLines()
		header := detailsLineIndex(lines, "Description:")
		if header < 0 {
			t.Fatalf("description header missing: %#v", lines)
		}
		if err := fx.details.SetOrigin(0, 3); err != nil {
			t.Fatal(err)
		}
		secondRow := visualRowOfBufferLine(fx.details, header+2) - 3
		descTarget, ok := resolveDetailsTarget(fx.details, loaded, 4, secondRow)
		if !ok {
			t.Fatal("resolve desc failed")
		}
		if err := openDetailsContextMenu(fx.g, 1, 1, descTarget); err != nil {
			t.Fatal(err)
		}
		selectMenuLabel(t, "Edit")
		if err := contextMenuExecute(fx.g, nil); err != nil {
			t.Fatal(err)
		}
		descView, err := fx.g.View("taskDialogDescription")
		if err != nil {
			t.Fatal(err)
		}
		if cx, cy := descView.Cursor(); cx != 4 || cy != 1 {
			t.Fatalf("description caret = %d,%d, want 4,1", cx, cy)
		}
		if got := descView.BufferLines(); len(got) < 2 || got[1] != "second line" {
			t.Fatalf("description dialog lines = %#v", got)
		}
	})
}

func TestDetailsContextMenuNonEditableAndStale(t *testing.T) {
	fx := setupDetailsFixture(t, 60, "first line\nsecond line")
	lines := fx.details.BufferLines()
	idTarget, ok := resolveDetailsTarget(fx.details, fx.beta, len("ID: ")+2, detailsLineIndex(lines, "ID: "))
	if !ok {
		t.Fatal("resolve ID failed")
	}
	if items := detailsContextMenuItems(idTarget); len(items) != 1 || items[0].Label != "Copy" {
		t.Fatalf("ID menu items = %+v, want only Copy", items)
	}
	if err := openDetailsContextMenu(fx.g, 1, 1, idTarget); err != nil {
		t.Fatal(err)
	}
	for _, item := range taskMenu.Items {
		if item.Label == "Edit" {
			t.Fatal("non-editable ID menu contains Edit")
		}
	}
	if err := executeDetailsContextMenuAction(fx.g, taskMenu, contextMenuItem{Label: "Edit", ActionID: "detail-edit"}); err != nil {
		t.Fatal(err)
	}
	if _, err := fx.g.View("taskDialogTitle"); err == nil {
		t.Fatal("direct detail-edit on ID opened task editor")
	}
	if err := closeContextMenu(fx.g); err != nil {
		t.Fatal(err)
	}

	// Stale target: remove captured task before Copy/Edit.
	titleTarget, _ := resolveDetailsTarget(fx.details, fx.beta, len("Title: ")+1, detailsLineIndex(lines, "Title: "))
	if err := openDetailsContextMenu(fx.g, 1, 1, titleTarget); err != nil {
		t.Fatal(err)
	}
	if _, err := db.TrashTask(fx.root, fx.betaID); err != nil {
		t.Fatal(err)
	}
	if err := loadTasks(); err != nil {
		t.Fatal(err)
	}
	selectedTask = indexOfTaskID(fx.alphaID)
	*fx.copyCount = 0
	selectMenuLabel(t, "Copy")
	if err := contextMenuExecute(fx.g, nil); err != nil {
		t.Fatal(err)
	}
	if *fx.copyCount != 0 {
		t.Fatalf("stale copy wrote clipboard %d times", *fx.copyCount)
	}
	if selectedTask != indexOfTaskID(fx.alphaID) {
		t.Fatalf("stale action changed selection to %d", selectedTask)
	}

	if err := openDetailsContextMenu(fx.g, 1, 1, titleTarget); err != nil {
		t.Fatal(err)
	}
	selectMenuLabel(t, "Edit")
	if err := contextMenuExecute(fx.g, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := fx.g.View("taskDialogTitle"); err == nil {
		t.Fatal("stale edit opened task editor")
	}
}

func TestDetailsRightClickSimulatorNoFollowAndMenuClamp(t *testing.T) {
	oldRoot, oldTasks, oldAll, oldCount := tigoRoot, tasks, allTasks, allTasksCount
	oldSelected, oldCfg := selectedTask, cfg
	oldSearch, oldMenu := searchQuery, taskMenu
	oldClipboard := clipboardWrite
	t.Cleanup(func() {
		tigoRoot, tasks, allTasks, allTasksCount = oldRoot, oldTasks, oldAll, oldCount
		selectedTask, cfg = oldSelected, oldCfg
		searchQuery, taskMenu = oldSearch, oldMenu
		clipboardWrite = oldClipboard
	})

	root := t.TempDir()
	tigoRoot = root
	cfg = config.DefaultConfig()
	cfg.UI.Mouse = true
	cfg.ShowClosed = true
	searchQuery = searchQueryType{}
	taskMenu = contextMenuState{}
	alphaID, err := db.CreateNewTask(root, "Alpha", 10, nil, "", "alpha")
	if err != nil {
		t.Fatal(err)
	}
	betaDesc := "see " + alphaID
	betaID, err := db.CreateNewTask(root, "Beta", 50, nil, "", betaDesc)
	if err != nil {
		t.Fatal(err)
	}
	if err := loadTasks(); err != nil {
		t.Fatal(err)
	}
	selectedTask = indexOfTaskID(betaID)

	var beforeCursor [2]int
	g, ts := newSimGui(t, func(g *gocui.Gui) error {
		for _, spec := range []struct {
			name           string
			x0, y0, x1, y1 int
		}{
			{"details", 0, 0, 50, 14},
			{"tasks", 52, 0, 79, 10},
			{"logs", 52, 11, 79, 18},
			{"statusBar", -1, 20, 79, 22},
		} {
			v, err := g.SetView(spec.name, spec.x0, spec.y0, spec.x1, spec.y1, 0)
			if err != nil && err != gocui.ErrUnknownView {
				return err
			}
			if spec.name == "details" {
				v.Wrap = true
			}
		}
		if _, err := g.SetCurrentView("details"); err != nil {
			return err
		}
		if err := updateViews(g); err != nil {
			return err
		}
		d, _ := g.View("details")
		beforeCursor[0], beforeCursor[1] = d.Cursor()
		return nil
	}, func(g *gocui.Gui) error {
		return initMouseBindings(g)
	})

	details, _ := g.View("details")
	lines := details.BufferLines()
	header := detailsLineIndex(lines, "Description:")
	if header < 0 {
		t.Fatalf("description header missing: %#v", lines)
	}
	// Right-click on the task ID link inside the description. Details has a
	// border at (0,0), so screen coordinates are cell+1 on both axes.
	cellX := len("see ") + 3
	cellY := header + 1
	ts.SendMouseSync(cellX+1, cellY+1, tcell.ButtonSecondary, tcell.ModNone)
	ts.SendMouseSync(cellX+1, cellY+1, tcell.ButtonNone, tcell.ModNone)

	if selectedTask != indexOfTaskID(betaID) {
		t.Fatalf("right-click link followed/navigated selection to %d", selectedTask)
	}
	if !taskMenu.Active || taskMenu.Kind != "details" || taskMenu.TaskID != betaID {
		t.Fatalf("details menu active=%v kind=%q task=%q", taskMenu.Active, taskMenu.Kind, taskMenu.TaskID)
	}
	if taskMenu.Target.Field != detailFieldDescription || taskMenu.Target.CaretLine != 0 || taskMenu.Target.CaretCol != cellX {
		t.Fatalf("details menu target = %+v, want Description caret 0,%d", taskMenu.Target, cellX)
	}
	if cx, cy := details.Cursor(); cx != beforeCursor[0] || cy != beforeCursor[1] {
		t.Fatalf("right-click mutated details cursor from %v to %d,%d", beforeCursor, cx, cy)
	}
	if _, err := g.View("help"); err == nil {
		t.Fatal("right-click opened unexpected view")
	}

	// Outside left click on tasks closes the menu without following.
	ts.SendMouseSync(56, 2, tcell.ButtonPrimary, tcell.ModNone)
	ts.SendMouseSync(56, 2, tcell.ButtonNone, tcell.ModNone)
	if taskMenu.Active {
		t.Fatal("outside click did not close details context menu")
	}
	if selectedTask != indexOfTaskID(betaID) {
		t.Fatalf("outside click retargeted selection to %d", selectedTask)
	}

	// Edge anchoring clamps inside the screen.
	target := detailsTarget{TaskID: betaID, Field: detailFieldTitle, Value: "Beta", Editable: true}
	if err := openDetailsContextMenu(g, 79, 23, target); err != nil {
		t.Fatal(err)
	}
	maxX, maxY := g.Size()
	if taskMenu.ViewX < 0 || taskMenu.ViewY < 0 || taskMenu.ViewX1 > maxX-1 || taskMenu.ViewY1 > maxY-1 {
		t.Fatalf("details menu extents = (%d,%d)-(%d,%d), want inside %dx%d screen",
			taskMenu.ViewX, taskMenu.ViewY, taskMenu.ViewX1, taskMenu.ViewY1, maxX, maxY)
	}
	if taskMenu.ViewX1-taskMenu.ViewX < 4 || taskMenu.ViewY1-taskMenu.ViewY < 3 {
		t.Fatalf("details menu too small: (%d,%d)-(%d,%d)", taskMenu.ViewX, taskMenu.ViewY, taskMenu.ViewX1, taskMenu.ViewY1)
	}
	if err := closeContextMenu(g); err != nil {
		t.Fatal(err)
	}
}
