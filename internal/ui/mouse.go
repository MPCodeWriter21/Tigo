package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/MPCodeWriter21/Tigo/internal/gocui"

	"github.com/MPCodeWriter21/Tigo/pkg/db"
	"github.com/MPCodeWriter21/Tigo/pkg/logs"
	"github.com/MPCodeWriter21/Tigo/pkg/task"
)

// actionChip is one clickable bracket in the footer action bar.
type actionChip struct {
	Key   string
	Label string
	Start int // inclusive rune column in the rendered bar
	End   int // inclusive rune column in the rendered bar
}

type actionBarItem struct {
	Key   string
	Label string
	Slug  string
}

var actionBarItems = []actionBarItem{
	{"n", "New", "create"},
	{"e", "Edit", "edit"},
	{"d", "Delete", "delete"},
	{"s", "Sort", "sort"},
	{"/", "Search", "search"},
	{"?", "Help", "help"},
}

// buildActionBarText renders the footer hints. When mouse support is enabled
// every action is a bracketed clickable chip; otherwise plain keyboard hints
// are shown and no hit zones are returned.
func buildActionBarText(mouse bool) (string, []actionChip) {
	var b strings.Builder
	var chips []actionChip
	for i, item := range actionBarItems {
		if i > 0 {
			b.WriteString(" ")
		}
		if mouse {
			start := displayWidth(b.String())
			b.WriteString(fmt.Sprintf("[%s %s]", item.Key, item.Label))
			end := displayWidth(b.String()) - 1
			chips = append(chips, actionChip{Key: item.Key, Label: item.Label, Start: start, End: end})
		} else {
			b.WriteString(fmt.Sprintf("%s:%s", item.Key, item.Label))
		}
	}
	return b.String(), chips
}

// hitActionChip returns the chip covering col, if any.
func hitActionChip(chips []actionChip, col int) (actionChip, bool) {
	for _, chip := range chips {
		if col >= chip.Start && col <= chip.End {
			return chip, true
		}
	}
	return actionChip{}, false
}

// actionChipsForStatus maps action-bar chips rendered inside the final status
// line to visible status-bar display columns. It accounts for prefix text,
// ANSI styling, and clipping at the status bar width.
func actionChipsForStatus(statusLine, actionText string, chips []actionChip, width int) []actionChip {
	if len(chips) == 0 {
		return nil
	}
	plain := stripANSI(statusLine)
	offset := 0
	if actionText != "" {
		if idx := strings.Index(plain, actionText); idx >= 0 {
			offset = displayWidth(plain[:idx])
		}
	}
	out := make([]actionChip, 0, len(chips))
	for _, chip := range chips {
		chip.Start += offset
		chip.End += offset
		if width > 0 {
			if chip.Start >= width {
				continue
			}
			if chip.End >= width {
				chip.End = width - 1
			}
		}
		if chip.Start <= chip.End {
			out = append(out, chip)
		}
	}
	return out
}

func actionBarOriginView(g *gocui.Gui) *gocui.View {
	if g == nil {
		return nil
	}
	if cur := g.CurrentView(); cur != nil && cur.Name() != "statusBar" && cur.Name() != "contextMenu" && cur.Name() != "autoComplete" {
		return cur
	}
	for _, name := range []string{"tasks", "details", "logs"} {
		if v, err := g.View(name); err == nil {
			return v
		}
	}
	return nil
}

var activeActionChips []actionChip

func runActionBarAction(g *gocui.Gui, v *gocui.View, action string) error {
	switch action {
	case "create":
		return promptCreateTask(g, v)
	case "edit":
		return promptEditTask(g, v)
	case "delete":
		return promptDeleteTask(g, v)
	case "sort":
		return promptSort(g, v)
	case "search":
		return promptSearch(g, v)
	case "help":
		return promptHelpKeybindings(g, v)
	default:
		return nil
	}
}

// contextMenuItem is one entry in the right-click context menu.
type contextMenuItem struct {
	Label    string
	ActionID string
	Action   func(*gocui.Gui, *gocui.View) error
	Disabled bool
	Danger   bool
}

// hasTrash reports whether at least one recoverable deletion exists.
func hasTrash() bool {
	if tigoRoot == "" {
		return false
	}
	entry, err := db.LatestTrash(tigoRoot)
	return err == nil && entry != nil
}

// taskContextMenuItems builds the task context menu. Actions use explicit
// IDs so execution can resolve the captured target by ID rather than relying
// on ambient selection or the menu view.
func taskContextMenuItems() []contextMenuItem {
	return []contextMenuItem{
		{Label: "Open", ActionID: "task-open"},
		{Label: "Edit", ActionID: "task-edit"},
		{Label: "Toggle Status", ActionID: "task-toggle"},
		{Label: "Copy", ActionID: "task-copy"},
		{Label: "Undo Delete", ActionID: "undo", Disabled: !hasTrash()},
		{Label: "Delete", ActionID: "task-delete", Danger: true},
	}
}

type contextMenuState struct {
	Active           bool
	Kind             string
	Title            string
	OriginView       string
	AnchorX, AnchorY int
	Items            []contextMenuItem
	Selected         int
	TaskID           string
	Target           detailsTarget
	ViewX, ViewY     int
	ViewX1, ViewY1   int
}

var taskMenu contextMenuState

const doubleClickWindow = 400 * time.Millisecond

var (
	lastTaskClickAt    time.Time
	lastTaskClickRow   int
	lastBranchClickAt  time.Time
	lastBranchClickRow int
)

// layoutContextMenu places a popup at its anchor and clamps it inside the
// screen edges. width and height are the requested view extents.
func layoutContextMenu(anchorX, anchorY, width, height, maxX, maxY int) (x0, y0, x1, y1 int) {
	if width < 4 {
		width = 4
	}
	if height < 3 {
		height = 3
	}
	if maxX < 5 {
		maxX = 5
	}
	if maxY < 4 {
		maxY = 4
	}
	x0 = anchorX
	y0 = anchorY
	if x0+width > maxX-1 {
		x0 = maxX - 1 - width
	}
	if y0+height > maxY-1 {
		y0 = maxY - 1 - height
	}
	if x0 < 0 {
		x0 = 0
	}
	if y0 < 0 {
		y0 = 0
	}
	x1 = x0 + width
	y1 = y0 + height
	if x1 > maxX-1 {
		x1 = maxX - 1
	}
	if y1 > maxY-1 {
		y1 = maxY - 1
	}
	return x0, y0, x1, y1
}

// isDoubleClick reports whether now is within window of a previous click on
// the same row.
func isDoubleClick(now, last time.Time, row, lastRow int, window time.Duration) bool {
	if last.IsZero() || row != lastRow {
		return false
	}
	d := now.Sub(last)
	return d >= 0 && d <= window
}

func contextMenuWidth(items []contextMenuItem) int {
	maxLabel := 0
	for _, item := range items {
		maxLabel = max(maxLabel, len([]rune(item.Label)))
	}
	return maxLabel + 6
}

func openTaskContextMenu(g *gocui.Gui, x, y int) error {
	if !cfg.UI.Mouse || len(tasks) == 0 || selectedTask < 0 || selectedTask >= len(tasks) {
		return nil
	}
	items := taskContextMenuItems()
	selected := 0
	for selected < len(items) && items[selected].Disabled {
		selected++
	}
	if selected >= len(items) {
		selected = 0
	}
	taskMenu = contextMenuState{
		Active:     true,
		Kind:       "task",
		Title:      "Task",
		OriginView: "tasks",
		AnchorX:    x,
		AnchorY:    y,
		Items:      items,
		Selected:   selected,
		TaskID:     tasks[selectedTask].ID,
	}
	return renderContextMenu(g)
}

// refreshContextMenuItems lets other features replace disabled entries (such
// as Undo Delete) while the menu is being built.
func renderContextMenu(g *gocui.Gui) error {
	if !taskMenu.Active {
		return nil
	}
	maxX, maxY := g.Size()
	width := contextMenuWidth(taskMenu.Items)
	height := len(taskMenu.Items) + 1
	x0, y0, x1, y1 := layoutContextMenu(taskMenu.AnchorX, taskMenu.AnchorY, width, height, maxX, maxY)
	taskMenu.ViewX, taskMenu.ViewY, taskMenu.ViewX1, taskMenu.ViewY1 = x0, y0, x1, y1

	v, err := g.SetView("contextMenu", x0, y0, x1, y1, 0)
	applyPaletteToView(v)
	if err != nil && err != gocui.ErrUnknownView {
		return err
	}
	title := taskMenu.Title
	if title == "" {
		title = "Task"
	}
	v.Title = title
	v.Wrap = false
	v.Highlight = false
	v.Clear()
	for i, item := range taskMenu.Items {
		prefix := "  "
		if i == taskMenu.Selected {
			prefix = "> "
		}
		var line string
		if i == taskMenu.Selected {
			line = activeTheme.Selected.Render(prefix + item.Label)
		} else {
			style := activeTheme.Body
			if item.Disabled {
				style = activeTheme.Muted
			} else if item.Danger {
				style = activeTheme.Error
			}
			line = activeTheme.Body.Render(prefix) + style.Render(item.Label)
		}
		writelnThemed(v, line)
	}
	g.SetViewOnTop("contextMenu")
	if _, err := g.SetCurrentView("contextMenu"); err != nil {
		return err
	}
	return nil
}

func closeContextMenu(g *gocui.Gui) error {
	if !taskMenu.Active {
		return nil
	}
	taskMenu.Active = false
	taskMenu.Items = nil
	if err := g.DeleteView("contextMenu"); err != nil && err != gocui.ErrUnknownView {
		return err
	}
	if g.CurrentView() != nil && g.CurrentView().Name() == "contextMenu" {
		origin := "tasks"
		if taskMenu.OriginView != "" {
			if _, err := g.View(taskMenu.OriginView); err == nil {
				origin = taskMenu.OriginView
			}
		}
		if _, err := g.SetCurrentView(origin); err != nil {
			return err
		}
	}
	return updateViews(g)
}

func moveContextMenuSelection(delta int) {
	n := len(taskMenu.Items)
	if n == 0 {
		return
	}
	idx := taskMenu.Selected
	for range n {
		idx = (idx + delta + n) % n
		if !taskMenu.Items[idx].Disabled {
			taskMenu.Selected = idx
			return
		}
	}
}

func contextMenuMove(g *gocui.Gui, delta int) error {
	if !taskMenu.Active {
		return nil
	}
	moveContextMenuSelection(delta)
	return renderContextMenu(g)
}

func contextMenuDown(g *gocui.Gui, _ *gocui.View) error { return contextMenuMove(g, 1) }
func contextMenuUp(g *gocui.Gui, _ *gocui.View) error   { return contextMenuMove(g, -1) }

func findTaskIndexByID(id string) int {
	for i, t := range tasks {
		if t.ID == id {
			return i
		}
	}
	return -1
}

func copyTaskTarget(g *gocui.Gui, t *task.Task) error {
	if t == nil {
		return nil
	}
	line := strings.TrimSpace(fmt.Sprintf("[%s] %s", t.Status, t.Title))
	if line == "" {
		return nil
	}
	_ = clipboardWrite(line)
	logs.Append(logs.LevelInfo, "Copied line to clipboard: %q", line)
	return nil
}

func executeContextMenuAction(g *gocui.Gui, state contextMenuState, item contextMenuItem) error {
	if item.Disabled {
		return nil
	}
	if item.ActionID == "detail-copy" || item.ActionID == "detail-edit" {
		return executeDetailsContextMenuAction(g, state, item)
	}
	if item.ActionID == "undo" {
		tasksView, err := g.View("tasks")
		if err != nil {
			return err
		}
		if item.Action != nil {
			return item.Action(g, tasksView)
		}
		return undoDelete(g, tasksView)
	}
	index := findTaskIndexByID(state.TaskID)
	if index < 0 {
		// Target disappeared or was filtered away; close safely without
		// acting on whatever task happens to be selected now.
		return nil
	}
	setSelectedTask(index)
	if err := updateViews(g); err != nil {
		return err
	}
	tasksView, err := g.View("tasks")
	if err != nil {
		return err
	}
	switch item.ActionID {
	case "task-open":
		return showDetails(g, tasksView)
	case "task-edit":
		return promptEditTask(g, tasksView)
	case "task-toggle":
		if err := toggleTaskStatus(g, tasksView); err != nil {
			return err
		}
		return reloadTasks(g, tasksView)
	case "task-copy":
		return copyTaskTarget(g, tasks[index])
	case "task-delete":
		return promptDeleteTask(g, tasksView)
	default:
		if item.Action != nil {
			return item.Action(g, tasksView)
		}
	}
	return nil
}

func contextMenuExecute(g *gocui.Gui, v *gocui.View) error {
	if !mouseEnabled() || !taskMenu.Active || taskMenu.Selected < 0 || taskMenu.Selected >= len(taskMenu.Items) {
		return nil
	}
	item := taskMenu.Items[taskMenu.Selected]
	if item.Disabled || (item.ActionID == "" && item.Action == nil) {
		return nil
	}
	state := taskMenu
	if err := closeContextMenu(g); err != nil {
		return err
	}
	return executeContextMenuAction(g, state, item)
}

func contextMenuMouseLeft(g *gocui.Gui, v *gocui.View) error {
	if !mouseEnabled() || !taskMenu.Active || v == nil {
		return nil
	}
	_, cy := v.Cursor()
	_, oy := v.Origin()
	row := cy + oy
	if row < 0 || row >= len(taskMenu.Items) {
		return nil
	}
	if taskMenu.Items[row].Disabled {
		return nil
	}
	taskMenu.Selected = row
	return contextMenuExecute(g, v)
}

// contextMenuMouseMotion updates the highlighted menu row as the pointer moves
// over it. It never selects disabled items and never executes an action.
func contextMenuMouseMotion(g *gocui.Gui, v *gocui.View) error {
	if !mouseEnabled() || !taskMenu.Active || v == nil {
		return nil
	}
	_, cellY, ok := mouseViewCell(g, v)
	if !ok {
		return nil
	}
	_, oy := v.Origin()
	row := cellY + oy
	if row < 0 || row >= len(taskMenu.Items) || taskMenu.Items[row].Disabled {
		return nil
	}
	if taskMenu.Selected == row {
		return nil
	}
	taskMenu.Selected = row
	return renderContextMenu(g)
}

// --- Mouse handlers -------------------------------------------------------

func mouseTasksLeft(g *gocui.Gui, v *gocui.View) error {
	if !mouseEnabled() || v == nil {
		return nil
	}
	if taskMenu.Active {
		return closeContextMenu(g)
	}
	_, cellY := clickCell(g, v)
	_, oy := v.Origin()
	row := oy + cellY
	if _, err := g.SetCurrentView("tasks"); err != nil {
		return err
	}
	if row < 0 || row >= len(tasks) {
		lastTaskClickAt = time.Time{}
		return updateViews(g)
	}

	now := time.Now()
	double := isDoubleClick(now, lastTaskClickAt, row, lastTaskClickRow, doubleClickWindow)
	lastTaskClickAt = now
	lastTaskClickRow = row
	setSelectedTask(row)
	if double {
		lastTaskClickAt = time.Time{}
		if err := updateViews(g); err != nil {
			return err
		}
		return promptEditTask(g, v)
	}
	return updateViews(g)
}

func mouseDetailsLeft(g *gocui.Gui, v *gocui.View) error {
	if !cfg.UI.Mouse {
		return nil
	}
	if taskMenu.Active {
		return closeContextMenu(g)
	}
	if _, err := g.SetCurrentView("details"); err != nil {
		return err
	}
	if err := updateViews(g); err != nil {
		return err
	}
	if currentDetail.type_ != normalDetail {
		return followDetail(g, v)
	}
	return nil
}

func mouseLogsLeft(g *gocui.Gui, _ *gocui.View) error {
	if !cfg.UI.Mouse {
		return nil
	}
	if taskMenu.Active {
		return closeContextMenu(g)
	}
	_, err := g.SetCurrentView("logs")
	return err
}

func mouseStatusBarLeft(g *gocui.Gui, v *gocui.View) error {
	if !mouseEnabled() || v == nil {
		return nil
	}
	if taskMenu.Active {
		return closeContextMenu(g)
	}
	cellX, _ := clickCell(g, v)
	chip, ok := hitActionChip(activeActionChips, cellX)
	if !ok {
		return nil
	}
	origin := actionBarOriginView(g)
	if origin == nil {
		origin = v
	}
	for _, item := range actionBarItems {
		if item.Key == chip.Key {
			return runActionBarAction(g, origin, item.Slug)
		}
	}
	return nil
}

func mouseSortLeft(g *gocui.Gui, v *gocui.View) error {
	if !cfg.UI.Mouse {
		return nil
	}
	if taskMenu.Active {
		return closeContextMenu(g)
	}
	_, cy := v.Cursor()
	if cy < 0 || cy > 3 {
		return nil
	}
	return submitSort(g, v)
}

func deleteDialogMouseLeft(g *gocui.Gui, v *gocui.View) error {
	if !mouseEnabled() {
		return nil
	}
	line, err := v.Line(0)
	if err != nil {
		return nil
	}
	confirm, cancel, hasConfirm, hasCancel := deleteDialogButtons(line)
	cx, cy := clickCell(g, v)
	ox, oy := v.Origin()
	if cy+oy != 0 {
		return nil
	}
	col := cx + ox
	if hasConfirm && confirm.contains(col) {
		return submitDeleteTask(g, v)
	}
	if hasCancel && cancel.contains(col) {
		return deleteViewDefault(g, v)
	}
	return nil
}

// mouseEditableLeft focuses an editable view and places its caret at the
// clicked text position, translating wrapped visual cells to logical offsets.
func mouseEditableLeft(g *gocui.Gui, v *gocui.View) error {
	if !mouseEnabled() || v == nil {
		return nil
	}
	if taskMenu.Active {
		return closeContextMenu(g)
	}
	cellX, cellY := clickCell(g, v)
	pos := mapViewCellToBuffer(v, cellX, cellY)
	if _, err := g.SetCurrentView(v.Name()); err != nil {
		return err
	}
	g.Cursor = true
	if err := v.SetCursor(pos.col, pos.line); err != nil {
		return err
	}
	return nil
}

func mouseCommitFilesLeft(g *gocui.Gui, v *gocui.View) error {
	if !mouseEnabled() || v == nil {
		return nil
	}
	_, cellY := clickCell(g, v)
	_, oy := v.Origin()
	row := cellY + oy
	if row < 0 || row >= len(commitFiles) {
		return nil
	}
	if _, err := g.SetCurrentView("commitFiles"); err != nil {
		return err
	}
	g.Cursor = false
	if err := v.SetCursor(0, cellY); err != nil {
		return err
	}
	return toggleCommitFile(g, v)
}

func syncBranchesView(v *gocui.View, row int) {
	_, oldOY := v.Origin()
	h := 1
	if _, sizeY := v.Size(); sizeY > 0 {
		h = sizeY
	}
	oy := oldOY
	if row < oy {
		oy = row
	}
	if row-oy >= h {
		oy = row - h + 1
	}
	maxOY := max(0, len(branches)-h)
	if oy > maxOY {
		oy = maxOY
	}
	if oy < 0 {
		oy = 0
	}
	renderBranches(v)
	_ = v.SetOrigin(0, oy)
	_ = v.SetCursor(0, row-oy)
}

func mouseBranchesLeft(g *gocui.Gui, v *gocui.View) error {
	if !mouseEnabled() || v == nil {
		return nil
	}
	_, cellY := clickCell(g, v)
	_, oy := v.Origin()
	row := cellY + oy
	if row < 0 || row >= len(branches) {
		return nil
	}
	if _, err := g.SetCurrentView("branches"); err != nil {
		return err
	}
	g.Cursor = false
	now := time.Now()
	double := isDoubleClick(now, lastBranchClickAt, row, lastBranchClickRow, doubleClickWindow)
	lastBranchClickAt = now
	lastBranchClickRow = row
	selectedBranch = row
	syncBranchesView(v, row)
	if double {
		lastBranchClickAt = time.Time{}
		return submitSwitchBranch(g, v)
	}
	return nil
}

func mouseAutoCompleteLeft(g *gocui.Gui, v *gocui.View) error {
	if !mouseEnabled() || v == nil || !ac.active || ac.g == nil {
		return nil
	}
	_, cellY := clickCell(g, v)
	_, oy := v.Origin()
	row := cellY + oy
	if row < 0 || row >= len(ac.items) {
		return nil
	}
	parent, err := ac.g.View(ac.viewName)
	if err != nil || parent == nil {
		acHide()
		return nil
	}
	ac.selected = row
	acAccept(parent)
	return nil
}

func mouseAutoCompleteMotion(g *gocui.Gui, v *gocui.View) error {
	if !mouseEnabled() || v == nil || !ac.active {
		return nil
	}
	_, cellY, ok := mouseViewCell(g, v)
	if !ok {
		return nil
	}
	_, oy := v.Origin()
	row := cellY + oy
	if row < 0 || row >= len(ac.items) || ac.selected == row {
		return nil
	}
	ac.selected = row
	acShow()
	return nil
}

func mouseGlobalLeft(g *gocui.Gui, v *gocui.View) error {
	if !cfg.UI.Mouse {
		return nil
	}
	if taskMenu.Active && (v == nil || v.Name() != "contextMenu") {
		return closeContextMenu(g)
	}
	return nil
}

func mouseGlobalRight(g *gocui.Gui, v *gocui.View) error {
	if !cfg.UI.Mouse || v == nil {
		return nil
	}
	if v.Name() == "contextMenu" {
		return nil
	}
	cellX, cellY := clickCell(g, v)
	if v.Name() == "details" {
		target, ok := resolveDetailsTargetAtPointerAt(g, v, cellX, cellY)
		if taskMenu.Active {
			if err := closeContextMenu(g); err != nil {
				return err
			}
		}
		if !ok {
			return nil
		}
		mx, my := g.MousePosition()
		return openDetailsContextMenu(g, mx, my, target)
	}
	if v.Name() != "tasks" {
		if taskMenu.Active {
			return closeContextMenu(g)
		}
		return nil
	}
	// Capture the clicked row before closing any open menu: closeContextMenu
	// refreshes tasks and resets its cursor to the old selection.
	_, oy := v.Origin()
	row := oy + cellY
	if taskMenu.Active {
		if err := closeContextMenu(g); err != nil {
			return err
		}
	}
	if row < 0 || row >= len(tasks) {
		return nil
	}
	if _, err := g.SetCurrentView("tasks"); err != nil {
		return err
	}
	setSelectedTask(row)
	if err := updateViews(g); err != nil {
		return err
	}
	mx, my := g.MousePosition()
	return openTaskContextMenu(g, mx, my)
}

func scrollViewByOrigin(v *gocui.View, delta int) error {
	_, h := v.Size()
	maxOY := max(0, v.LinesHeight()-h)
	ox, oy := v.Origin()
	oy = clampInt(oy+delta, 0, maxOY)
	return v.SetOrigin(ox, oy)
}

func wheelBranches(v *gocui.View, delta int) error {
	if len(branches) == 0 {
		return nil
	}
	target := clampInt(selectedBranch+delta, 0, len(branches)-1)
	if target == selectedBranch {
		return nil
	}
	selectedBranch = target
	syncBranchesView(v, target)
	return nil
}

func scrollCommitFiles(v *gocui.View, delta int) error {
	lines := len(commitFiles)
	if lines == 0 {
		return nil
	}
	_, cy := v.Cursor()
	_, oy := v.Origin()
	index := oy + cy
	target := clampInt(index+delta, 0, lines-1)
	if target == index {
		return nil
	}
	_, h := v.Size()
	if h < 1 {
		h = 1
	}
	if target < oy {
		oy = target
	}
	if target >= oy+h {
		oy = target - h + 1
	}
	oy = clampInt(oy, 0, max(0, lines-h))
	if err := v.SetOrigin(0, oy); err != nil {
		return err
	}
	return v.SetCursor(0, target-oy)
}

func isWheelKey(key gocui.Key) bool {
	switch key {
	case gocui.MouseWheelUp, gocui.MouseWheelDown, gocui.MouseWheelLeft, gocui.MouseWheelRight:
		return true
	}
	return false
}

func handleMouseWheel(g *gocui.Gui, v *gocui.View, delta int) error {
	if !mouseEnabled() || v == nil {
		return nil
	}
	name := v.Name()
	if taskMenu.Active {
		if name != "contextMenu" {
			return nil
		}
		return contextMenuMove(g, delta)
	}
	if ac.active {
		if name != "autoComplete" {
			return nil
		}
		if delta < 0 {
			acPrev()
		} else {
			acNext()
		}
		return nil
	}
	if helpPopupActive(g) {
		if !isHelpViewName(name) {
			return nil
		}
		return helpWheel(g, delta)
	}
	if cur := g.CurrentView(); cur != nil && cur.Name() == "help" && name != "help" {
		return nil
	}
	if modal, ok := activeModal(g); ok {
		if !modal.allowed[name] && name != "autoComplete" && name != "contextMenu" && !isHelpViewName(name) {
			return nil
		}
	}
	switch name {
	case "tasks":
		if delta < 0 {
			return tasksUp(g, v)
		}
		return tasksDown(g, v)
	case "details", "logs", "help":
		var err error
		if delta < 0 {
			err = cursorUp(g, v)
		} else {
			err = cursorDown(g, v)
		}
		if err != nil {
			return err
		}
		return updateViews(g)
	case "contextMenu":
		return contextMenuMove(g, delta)
	case "settings":
		if !settingsState.Active || settingsState.InputMode != "" {
			return nil
		}
		if delta < 0 {
			return settingsMove(g, -1)
		}
		return settingsMove(g, 1)
	case "settingsTheme":
		return settingsThemeMove(g, delta)
	case "branches":
		return wheelBranches(v, delta)
	case "commitFiles":
		return scrollCommitFiles(v, delta)
	case "taskDialogDescription", "commitBody":
		v.MoveCursor(0, delta)
		return nil
	case "autoComplete":
		if ac.active {
			if delta < 0 {
				acPrev()
			} else {
				acNext()
			}
		}
		return nil
	case "messageBox":
		return scrollViewByOrigin(v, delta)
	}
	return nil
}

func mouseWheelUp(g *gocui.Gui, v *gocui.View) error {
	return handleMouseWheel(g, v, -1)
}

func mouseWheelDown(g *gocui.Gui, v *gocui.View) error {
	return handleMouseWheel(g, v, 1)
}

// mouseEnabled reports whether mouse interaction is enabled by config.
func mouseEnabled() bool {
	return cfg != nil && cfg.UI.Mouse
}

// modalGroup describes the topmost blocking dialog and the views that belong
// to it. Mouse events outside allowed views are consumed by the event filter.
type modalGroup struct {
	name    string
	allowed map[string]bool
}

func viewExists(g *gocui.Gui, name string) bool {
	_, err := g.View(name)
	return err == nil
}

func allowSet(names ...string) map[string]bool {
	out := make(map[string]bool, len(names))
	for _, name := range names {
		out[name] = true
	}
	return out
}

// activeModal returns the topmost blocking dialog. Nested message boxes win
// over the dialog that opened them.
func activeModal(g *gocui.Gui) (modalGroup, bool) {
	cur := g.CurrentView()
	if cur == nil {
		return modalGroup{}, false
	}
	switch cur.Name() {
	case "messageBox":
		return modalGroup{name: "messageBox", allowed: allowSet("messageBox")}, true
	case "deleteDialog":
		return modalGroup{name: "deleteDialog", allowed: allowSet("deleteDialog")}, true
	case "settingsTheme":
		return modalGroup{name: "settingsTheme", allowed: allowSet("settingsTheme")}, true
	case "settingsInput":
		return modalGroup{name: "settingsInput", allowed: allowSet("settingsInput")}, true
	case "settings":
		return modalGroup{name: "settings", allowed: allowSet("settings")}, true
	case "taskDialogTitle", "taskDialogDescription", "taskDialogPriority", "taskDialogDueDate", "taskDialogTags":
		return modalGroup{name: "taskDialog", allowed: allowSet(
			"taskDialogTitle", "taskDialogDescription", "taskDialogPriority", "taskDialogDueDate", "taskDialogTags")}, true
	case "commitFiles", "commitSubject", "commitBody":
		return modalGroup{name: "commit", allowed: allowSet("commitFiles", "commitSubject", "commitBody")}, true
	case "branches":
		return modalGroup{name: "branches", allowed: allowSet("branches")}, true
	case "sort":
		return modalGroup{name: "sort", allowed: allowSet("sort")}, true
	}
	return modalGroup{}, false
}

// mouseEventFilter runs before gocui's cursor placement and keybinding
// dispatch. It keeps mouse support fully inert when disabled and provides a
// single place for modal/popup routing.
func mouseEventFilter(g *gocui.Gui, ev *gocui.MouseEvent) {
	if !mouseEnabled() {
		ev.Handled = true
		return
	}
	if ev.Key == gocui.MouseRight {
		ev.SkipCursor = true
	}
	if ac.active && (ev.Key == gocui.MouseLeft || ev.Key == gocui.MouseRight || ev.Key == gocui.MouseMiddle) {
		if ev.View == nil || ev.View.Name() != "autoComplete" {
			acHide()
			ev.Handled = true
			return
		}
	}
	if helpPopupActive(g) && (ev.Key == gocui.MouseLeft || ev.Key == gocui.MouseRight || ev.Key == gocui.MouseMiddle) {
		if ev.View == nil || !isHelpViewName(ev.View.Name()) {
			_ = closeHelpPopup(g)
			ev.Handled = true
			return
		}
	}
	if isWheelKey(ev.Key) {
		top := ""
		if ev.View != nil {
			top = ev.View.Name()
		}
		if taskMenu.Active && top != "contextMenu" {
			ev.Handled = true
			return
		}
		if ac.active && top != "autoComplete" {
			ev.Handled = true
			return
		}
		if helpPopupActive(g) {
			if top == "" || !isHelpViewName(top) {
				ev.Handled = true
				return
			}
		} else if cur := g.CurrentView(); cur != nil && cur.Name() == "help" && top != "help" {
			ev.Handled = true
			return
		}
	}
	if modal, ok := activeModal(g); ok {
		if ev.View == nil {
			ev.Handled = true
			return
		}
		name := ev.View.Name()
		// Popup views layered over a modal are allowed to keep their own
		// handlers working.
		if modal.allowed[name] || name == "autoComplete" || name == "contextMenu" || isHelpViewName(name) {
			return
		}
		ev.Handled = true
		return
	}
	if taskMenu.Active && (ev.View == nil || ev.View.Name() != "contextMenu") {
		switch ev.Key {
		case gocui.MouseWheelUp, gocui.MouseWheelDown, gocui.MouseWheelLeft, gocui.MouseWheelRight:
			ev.Handled = true
		}
	}
}

// initMouseBindings registers mouse handlers. The handlers are no-ops when
// cfg.UI.Mouse is false, which keeps mouse support fully opt-out.
func initMouseBindings(g *gocui.Gui) error {
	g.SetMouseFilter(mouseEventFilter)
	bind := func(view string, key any, handler func(*gocui.Gui, *gocui.View) error) error {
		if err := g.SetKeybinding(view, key, gocui.ModNone, handler); err != nil {
			return fmt.Errorf("bind mouse %v to view %q: %w", key, view, err)
		}
		return nil
	}
	if err := bind("tasks", gocui.MouseLeft, mouseTasksLeft); err != nil {
		return err
	}
	if err := bind("details", gocui.MouseLeft, mouseDetailsLeft); err != nil {
		return err
	}
	if err := bind("commitFiles", gocui.MouseLeft, mouseCommitFilesLeft); err != nil {
		return err
	}
	if err := bind("branches", gocui.MouseLeft, mouseBranchesLeft); err != nil {
		return err
	}
	if err := bind("logs", gocui.MouseLeft, mouseLogsLeft); err != nil {
		return err
	}
	if err := bind("statusBar", gocui.MouseLeft, mouseStatusBarLeft); err != nil {
		return err
	}
	if err := bind("sort", gocui.MouseLeft, mouseSortLeft); err != nil {
		return err
	}
	if err := bind("deleteDialog", gocui.MouseLeft, deleteDialogMouseLeft); err != nil {
		return err
	}
	if err := bind("settings", gocui.MouseLeft, mouseSettingsLeft); err != nil {
		return err
	}
	if err := bind("settingsTheme", gocui.MouseLeft, mouseSettingsThemeLeft); err != nil {
		return err
	}
	if err := bind("settingsTheme", gocui.MouseMotion, mouseSettingsThemeMotion); err != nil {
		return err
	}
	for _, name := range []string{
		"taskDialogTitle", "taskDialogDescription", "taskDialogPriority", "taskDialogDueDate", "taskDialogTags",
		"search", "settingsInput", "commitSubject", "commitBody",
	} {
		if err := bind(name, gocui.MouseLeft, mouseEditableLeft); err != nil {
			return err
		}
	}
	if err := bind("autoComplete", gocui.MouseLeft, mouseAutoCompleteLeft); err != nil {
		return err
	}
	if err := bind("autoComplete", gocui.MouseMotion, mouseAutoCompleteMotion); err != nil {
		return err
	}
	if err := bind("contextMenu", gocui.MouseLeft, contextMenuMouseLeft); err != nil {
		return err
	}
	if err := bind("contextMenu", gocui.MouseMotion, contextMenuMouseMotion); err != nil {
		return err
	}
	if err := bind("contextMenu", gocui.KeyArrowDown, contextMenuDown); err != nil {
		return err
	}
	if err := bind("contextMenu", 'j', contextMenuDown); err != nil {
		return err
	}
	if err := bind("contextMenu", gocui.KeyArrowUp, contextMenuUp); err != nil {
		return err
	}
	if err := bind("contextMenu", 'k', contextMenuUp); err != nil {
		return err
	}
	if err := bind("contextMenu", gocui.KeyEnter, contextMenuExecute); err != nil {
		return err
	}
	if err := bind("contextMenu", gocui.KeyEsc, func(g *gocui.Gui, _ *gocui.View) error {
		return closeContextMenu(g)
	}); err != nil {
		return err
	}
	if err := bind("", gocui.MouseLeft, mouseGlobalLeft); err != nil {
		return err
	}
	if err := bind("", gocui.MouseRight, mouseGlobalRight); err != nil {
		return err
	}
	if err := bind("", gocui.MouseWheelUp, mouseWheelUp); err != nil {
		return err
	}
	if err := bind("", gocui.MouseWheelDown, mouseWheelDown); err != nil {
		return err
	}
	return nil
}
