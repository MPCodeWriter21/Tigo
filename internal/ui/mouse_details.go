package ui

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/MPCodeWriter21/Tigo/internal/gocui"

	"github.com/MPCodeWriter21/Tigo/pkg/logs"
	"github.com/MPCodeWriter21/Tigo/pkg/task"
	"github.com/MPCodeWriter21/Tigo/pkg/utils"
)

type detailField int

const (
	detailFieldDescription detailField = iota
	detailFieldID
	detailFieldTitle
	detailFieldStatus
	detailFieldPriority
	detailFieldDueDate
	detailFieldTags
)

func (f detailField) label() string {
	switch f {
	case detailFieldID:
		return "ID"
	case detailFieldTitle:
		return "Title"
	case detailFieldStatus:
		return "Status"
	case detailFieldPriority:
		return "Priority"
	case detailFieldDueDate:
		return "Due Date"
	case detailFieldTags:
		return "Tags"
	default:
		return "Description"
	}
}

func (f detailField) editable() bool {
	return f == detailFieldDescription || f == detailFieldTitle ||
		f == detailFieldPriority || f == detailFieldDueDate || f == detailFieldTags
}

func (f detailField) dialogView() string {
	switch f {
	case detailFieldTitle:
		return "taskDialogTitle"
	case detailFieldPriority:
		return "taskDialogPriority"
	case detailFieldDueDate:
		return "taskDialogDueDate"
	case detailFieldTags:
		return "taskDialogTags"
	default:
		return "taskDialogDescription"
	}
}

// detailsTarget is the explicit task, field, clicked value, and caret captured
// when a details-view context menu opens.
type detailsTarget struct {
	TaskID    string
	Field     detailField
	Value     string
	Editable  bool
	CaretLine int
	CaretCol  int
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func detailsDescriptionLines(t *task.Task) []string {
	if t == nil {
		return []string{""}
	}
	lines := strings.Split(t.Description, "\n")
	if len(lines) == 0 {
		return []string{""}
	}
	return lines
}

// descriptionCopyValue copies the link/file-path under the clicked column when
// there is one, otherwise the clicked description line.
func descriptionCopyValue(line string, col int) string {
	for _, re := range []interface {
		FindAllStringIndex(string, int) [][]int
	}{utils.TaskRegEx, utils.URLRegEx, utils.FilePathRegEx} {
		for _, match := range re.FindAllStringIndex(line, -1) {
			start := utf8.RuneCountInString(line[:match[0]])
			end := utf8.RuneCountInString(line[:match[1]])
			if col >= start && col < end {
				return line[match[0]:match[1]]
			}
		}
	}
	return line
}

// tagsTokenAt returns the clicked tag when col is inside a rendered tag, and
// the rendered tag field otherwise.
func tagsCopyValue(tags []string, col int) string {
	rendered := strings.Join(tags, " ")
	pos := 0
	for _, tag := range tags {
		n := len([]rune(tag))
		if col >= pos && col < pos+n {
			return tag
		}
		pos += n + 1
	}
	return rendered
}

// tagsEditorCol maps a rune offset in the space-separated rendered tags value
// to the matching caret offset in the comma-separated dialog editor value.
func tagsEditorCol(tags []string, col int) int {
	if col <= 0 {
		return 0
	}
	rPos, ePos := 0, 0
	for i, tag := range tags {
		n := len([]rune(tag))
		if col <= rPos+n {
			return ePos + (col - rPos)
		}
		if i+1 < len(tags) {
			if col <= rPos+n+1 {
				return ePos + n + 2
			}
			rPos += n + 1
			ePos += n + 2
			continue
		}
		return ePos + n
	}
	return ePos
}

// resolveDetailsTarget maps a viewport cell in the details view to the task,
// field, clicked value, and logical editor position. It accounts for wrap and
// vertical scroll origin.
func resolveDetailsTarget(v *gocui.View, t *task.Task, cellX, cellY int) (detailsTarget, bool) {
	if v == nil || t == nil {
		return detailsTarget{}, false
	}
	lines := v.BufferLines()
	if len(lines) == 0 {
		return detailsTarget{}, false
	}
	pos := mapViewCellToBuffer(v, cellX, cellY)
	lineIdx := clampInt(pos.line, 0, len(lines)-1)

	descHeader := -1
	for i, line := range lines {
		if strings.TrimSpace(stripANSI(line)) == "Description:" {
			descHeader = i
			break
		}
	}

	if descHeader >= 0 && lineIdx >= descHeader {
		if lineIdx == descHeader {
			return detailsTarget{
				TaskID:    t.ID,
				Field:     detailFieldDescription,
				Value:     t.Description,
				Editable:  true,
				CaretLine: 0,
				CaretCol:  0,
			}, true
		}
		descIdx := lineIdx - descHeader - 1
		descLines := detailsDescriptionLines(t)
		if descIdx >= len(descLines) {
			descIdx = len(descLines) - 1
		}
		if descIdx < 0 {
			descIdx = 0
		}
		descLine := descLines[descIdx]
		lineRunes := []rune(descLine)
		col := clampInt(pos.col, 0, len(lineRunes))
		return detailsTarget{
			TaskID:    t.ID,
			Field:     detailFieldDescription,
			Value:     descriptionCopyValue(descLine, col),
			Editable:  true,
			CaretLine: descIdx,
			CaretCol:  col,
		}, true
	}

	line := stripANSI(lines[lineIdx])
	field := detailFieldDescription
	prefix := ""
	value := ""
	editable := false
	switch {
	case strings.HasPrefix(line, "ID: "):
		field, prefix, value = detailFieldID, "ID: ", t.ID
	case strings.HasPrefix(line, "Title: "):
		field, prefix, value, editable = detailFieldTitle, "Title: ", t.Title, true
	case strings.HasPrefix(line, "Status: "):
		field, prefix, value = detailFieldStatus, "Status: ", t.Status
	case strings.HasPrefix(line, "Priority: "):
		field, prefix, value, editable = detailFieldPriority, "Priority: ", fmt.Sprint(t.Priority), true
	case strings.HasPrefix(line, "Due Date: "):
		field, prefix, value, editable = detailFieldDueDate, "Due Date: ", t.DueDate, true
	case strings.HasPrefix(line, "Tags: "):
		rendered := strings.Join(t.Tags, " ")
		col := clampInt(pos.col-len([]rune("Tags: ")), 0, len([]rune(rendered)))
		return detailsTarget{
			TaskID:    t.ID,
			Field:     detailFieldTags,
			Value:     tagsCopyValue(t.Tags, col),
			Editable:  true,
			CaretLine: 0,
			CaretCol:  tagsEditorCol(t.Tags, col),
		}, true
	default:
		return detailsTarget{
			TaskID:    t.ID,
			Field:     detailFieldDescription,
			Value:     t.Description,
			Editable:  true,
			CaretLine: 0,
			CaretCol:  0,
		}, true
	}

	valueRunes := []rune(value)
	col := clampInt(pos.col-len([]rune(prefix)), 0, len(valueRunes))
	return detailsTarget{
		TaskID:    t.ID,
		Field:     field,
		Value:     value,
		Editable:  editable,
		CaretLine: 0,
		CaretCol:  col,
	}, true
}

func resolveDetailsTargetAtPointerAt(g *gocui.Gui, v *gocui.View, cellX, cellY int) (detailsTarget, bool) {
	if len(tasks) == 0 || selectedTask < 0 || selectedTask >= len(tasks) {
		return detailsTarget{}, false
	}
	return resolveDetailsTarget(v, tasks[selectedTask], cellX, cellY)
}

func resolveDetailsTargetAtPointer(g *gocui.Gui, v *gocui.View) (detailsTarget, bool) {
	cellX, cellY := clickCell(g, v)
	return resolveDetailsTargetAtPointerAt(g, v, cellX, cellY)
}

func detailsContextMenuItems(target detailsTarget) []contextMenuItem {
	items := []contextMenuItem{
		{Label: "Copy", ActionID: "detail-copy", Disabled: target.Value == ""},
	}
	if target.Editable {
		items = append(items, contextMenuItem{Label: "Edit", ActionID: "detail-edit"})
	}
	return items
}

func openDetailsContextMenu(g *gocui.Gui, x, y int, target detailsTarget) error {
	if !mouseEnabled() {
		return nil
	}
	items := detailsContextMenuItems(target)
	if len(items) == 0 {
		return nil
	}
	selected := 0
	for selected < len(items) && items[selected].Disabled {
		selected++
	}
	if selected >= len(items) {
		selected = 0
	}
	taskMenu = contextMenuState{
		Active:     true,
		Kind:       "details",
		Title:      "Detail",
		OriginView: "details",
		AnchorX:    x,
		AnchorY:    y,
		Items:      items,
		Selected:   selected,
		TaskID:     target.TaskID,
		Target:     target,
	}
	return renderContextMenu(g)
}

func executeDetailsContextMenuAction(g *gocui.Gui, state contextMenuState, item contextMenuItem) error {
	if item.Disabled {
		return nil
	}
	index := findTaskIndexByID(state.TaskID)
	if index < 0 {
		// Captured task disappeared: close safely without acting on a
		// different selected task.
		return nil
	}
	switch item.ActionID {
	case "detail-copy":
		value := state.Target.Value
		if value == "" {
			return nil
		}
		_ = clipboardWrite(value)
		logs.Append(logs.LevelInfo, "Copied %s to clipboard: %q", state.Target.Field.label(), value)
		return nil
	case "detail-edit":
		if !state.Target.Editable {
			return nil
		}
		setSelectedTask(index)
		if err := updateViews(g); err != nil {
			return err
		}
		focus := &taskEditorFocus{
			view: state.Target.Field.dialogView(),
			line: state.Target.CaretLine,
			col:  state.Target.CaretCol,
		}
		return promptEditTaskRecord(g, tasks[index], focus)
	}
	return nil
}
