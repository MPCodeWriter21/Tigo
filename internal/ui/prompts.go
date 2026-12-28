package ui

import (
	"errors"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/MPCodeWriter21/Tigo/internal/gocui"

	"github.com/MPCodeWriter21/Tigo/pkg/db"
	"github.com/MPCodeWriter21/Tigo/pkg/logs"
	"github.com/MPCodeWriter21/Tigo/pkg/task"
	"github.com/MPCodeWriter21/Tigo/pkg/utils"
)

var (
	ErrPreventDialogClose = errors.New("prevent dialog from closing")
)

func promptCreateTask(g *gocui.Gui, v *gocui.View) error {
	return _promptTask(g,
		func(title string, priority int, tags []string, dueDate string, description string) error {
			if title == "" {
				err := promptMessageBox(g, "Empty Title", activeTheme.Error.Render("A task's title cannot be empty string!"), "taskDialogTitle", true)
				if err != nil {
					return err
				}
				return ErrPreventDialogClose
			}

			newTaskID, err := db.CreateNewTask(tigoRoot, title, priority, tags, dueDate, description)
			if err != nil {
				return err
			}

			trackChange("Create", newTaskID, title, "")

			loadTasks()
			// Select the newly created task
			for i, t := range tasks {
				if t.ID == newTaskID {
					setSelectedTask(i)
					break
				}
			}

			return nil
		},
		"", cfg.DefaultPriority, []string{}, "", "", nil)
}

func promptEditTask(g *gocui.Gui, v *gocui.View) error {
	if len(tasks) == 0 || selectedTask >= len(tasks) || selectedTask < 0 {
		return nil
	}
	return promptEditTaskRecord(g, tasks[selectedTask], nil)
}

type taskEditorFocus struct {
	view string
	line int
	col  int
}

func promptEditTaskRecord(g *gocui.Gui, t *task.Task, focus *taskEditorFocus) error {
	if t == nil {
		return nil
	}
	return _promptTask(g,
		func(title string, priority int, tags []string, dueDate string, description string) error {
			if title == "" {
				err := promptMessageBox(g, "Empty Title", activeTheme.Error.Render("A task's title cannot be empty string!"), "taskDialogTitle", true)
				if err != nil {
					return err
				}
				return ErrPreventDialogClose
			}

			t.Title = title
			t.Priority = priority
			t.Tags = tags
			t.DueDate = dueDate
			t.Description = description

			task.Serialize(t, filepath.Join(tigoRoot, t.ID, "TASK.md"))

			trackChange("Edit", t.ID, title, "")

			return nil
		},
		t.Title, t.Priority, t.Tags, t.DueDate, t.Description, focus)
}

// An extension of simpleEditor with auto-completion support for the description view in the task dialog
func _taskDescriptionEditor(v *gocui.View, key gocui.Key, ch rune, mod gocui.Modifier) {
	if ac.active && ac.viewName == v.Name() {
		switch key {
		case gocui.KeyArrowUp, gocui.KeyCtrlP:
			acPrev()
			return
		case gocui.KeyArrowDown, gocui.KeyCtrlN:
			acNext()
			return
		case gocui.KeyEnter, gocui.KeyTab:
			acAccept(v)
			return
		case gocui.KeyEsc:
			acHide()
			return
		}
	}

	if ch != 0 && mod == 0 {
		v.EditWrite(ch)
		checkTrigger(v)
		return
	}
	if mod == gocui.ModAlt {
		switch ch {
		case 'f':
			cursorRightWord(v)
			checkTrigger(v)
			return
		case 'b':
			cursorLeftWord(v)
			checkTrigger(v)
			return
		}
	}
	_, cy := v.Cursor()

	switch key {
	case gocui.KeySpace:
		v.EditWrite(' ')
	case gocui.KeyBackspace, gocui.KeyBackspace2:
		v.EditDelete(true)
	case gocui.KeyDelete:
		v.EditDelete(false)
	case gocui.KeyInsert:
		v.Overwrite = !v.Overwrite
	case gocui.KeyEnter:
		if ac.active {
			acAccept(v)
			return
		}
		v.EditNewLine()
		v.MoveCursor(0, 0)
		resizeTaskDialog(ac.g)
		return
	case gocui.KeyArrowDown:
		v.MoveCursor(0, 1)
	case gocui.KeyArrowUp:
		v.MoveCursor(0, -1)
	case gocui.KeyArrowLeft:
		v.MoveCursor(-1, 0)
	case gocui.KeyArrowRight:
		v.MoveCursor(1, 0)
	case gocui.KeyCtrlA:
		v.SetCursor(0, cy)
	case gocui.KeyCtrlE:
		line, _ := v.Line(cy)
		v.SetCursor(len([]rune(line)), cy)
	case gocui.KeyCtrlU:
		cx, _ := v.Cursor()
		if cx > 0 {
			line, _ := v.Line(cy)
			runes := []rune(line)
			killedText = string(runes[:cx])
			for range cx {
				v.EditDelete(true)
			}
		}
	case gocui.KeyCtrlK:
		cx, _ := v.Cursor()
		line, _ := v.Line(cy)
		runes := []rune(line)
		if cx < len(runes) {
			killedText = string(runes[cx:])
			for i := cx; i < len(runes); i++ {
				v.EditDelete(false)
			}
		}
	case gocui.KeyCtrlW:
		cx, _ := v.Cursor()
		if cx > 0 {
			line, _ := v.Line(cy)
			runes := []rune(line)
			pos := cx - 1
			for pos >= 0 && (runes[pos] == ' ' || runes[pos] == '\t') {
				pos--
			}
			for pos >= 0 && isWordRune(runes[pos]) {
				pos--
			}
			start := pos + 1
			killedText = string(runes[start:cx])
			for i := start; i < cx; i++ {
				v.EditDelete(true)
			}
		}
	case gocui.KeyCtrlY:
		for _, r := range killedText {
			v.EditWrite(r)
		}
	case gocui.KeyHome:
		v.SetCursor(0, cy)
	case gocui.KeyEnd:
		line, _ := v.Line(cy)
		v.SetCursor(len([]rune(line)), cy)
	case gocui.KeyTab:
		setCurrentViewCallback("taskDialogPriority")(ac.g, v)
		return
	case gocui.KeyEsc:
		closePromptTaskDialog(ac.g, v)
		return
	default:
		v.EditWrite(ch)
	}
	checkTrigger(v)
}

func _taskPriorityEditor(v *gocui.View, key gocui.Key, ch rune, mod gocui.Modifier) {
	if ch >= '0' && ch <= '9' && mod == 0 {
		v.EditWrite(ch)
		return
	}
	if mod == gocui.ModAlt {
		switch ch {
		case 'f':
			cursorRightWord(v)
			return
		case 'b':
			cursorLeftWord(v)
			return
		}
	}
	_, cy := v.Cursor()

	switch key {
	case gocui.KeyBackspace, gocui.KeyBackspace2:
		v.EditDelete(true)
	case gocui.KeyDelete:
		v.EditDelete(false)
	case gocui.KeyInsert:
		v.Overwrite = !v.Overwrite
	case gocui.KeyArrowDown:
		v.MoveCursor(0, 1)
	case gocui.KeyArrowUp:
		v.MoveCursor(0, -1)
	case gocui.KeyArrowLeft:
		v.MoveCursor(-1, 0)
	case gocui.KeyArrowRight:
		v.MoveCursor(1, 0)
	case gocui.KeyCtrlA:
		v.SetCursor(0, cy)
	case gocui.KeyCtrlE:
		line, _ := v.Line(cy)
		v.SetCursor(len([]rune(line)), cy)
	case gocui.KeyHome:
		// Go to the first non-space character in the line
		line, _ := v.Line(cy)
		firstNonSpaceIndex := max(strings.IndexFunc(line, func(r rune) bool {
			return r != ' '
		}), 0)
		v.SetCursor(firstNonSpaceIndex, cy)
	case gocui.KeyEnd:
		// Go to the last non-space character in the line
		line, _ := v.Line(cy)
		lastNonSpaceIndex := strings.LastIndexFunc(line, func(r rune) bool {
			return r != ' '
		})
		if lastNonSpaceIndex == -1 {
			lastNonSpaceIndex = len([]rune(line)) - 1
		}
		v.SetCursor(lastNonSpaceIndex+1, cy)
	case gocui.KeyTab:
		setCurrentViewCallback("taskDialogDueDate")(ac.g, v)
		return
	case gocui.KeyEsc:
		closePromptTaskDialog(ac.g, v)
		return
	}
}

func _promptTask(
	g *gocui.Gui,
	successCallback func(title string, priority int, tags []string, dueDate string, description string) error,
	title string, priority int, tags []string, dueDate string, description string, focus *taskEditorFocus) error {

	maxX, maxY := g.Size()
	widthTitle := maxX / 2
	widthPriority := maxX / 6
	heightTitle := 3
	heightPriority := 3
	heightDueDate := 3
	heightTags := 3
	heightDesc := heightPriority + heightDueDate + heightTags - heightTitle // 9 - 3 = 6
	x0 := maxX/2 - widthTitle/2 - widthPriority/2
	y0 := maxY/2 - heightTitle/2 - heightDesc/2
	g.Cursor = true

	if v, err := g.SetView("taskDialogTitle", x0, y0, x0+widthTitle-1, y0+heightTitle-1, 0); err != nil {
		if err != gocui.ErrUnknownView {
			return err
		}
		v.Title = "Title"
		v.Editable = true
		v.Editor = gocui.EditorFunc(oneLineEditor)
		v.Wrap = false
		applyPaletteToView(v)
		writeThemed(v, title)
		v.SetCursor(len(title), 0)

		if _, err := g.SetCurrentView("taskDialogTitle"); err != nil {
			return err
		}

		g.SetKeybinding("taskDialogTitle", gocui.KeyEnter, gocui.ModNone, _submitPromptTaskCallback(successCallback))
		g.SetKeybinding("taskDialogTitle", gocui.KeyEsc, gocui.ModNone, closePromptTaskDialog)
		g.SetKeybinding("taskDialogTitle", gocui.KeyTab, gocui.ModNone, setCurrentViewCallback("taskDialogDescription"))
		g.SetKeybinding("taskDialogTitle", gocui.KeyCtrlJ, gocui.ModNone, setCurrentViewCallback("taskDialogDescription"))
		g.SetKeybinding("taskDialogTitle", gocui.KeyCtrlL, gocui.ModNone, setCurrentViewCallback("taskDialogPriority"))
	}
	if v, err := g.SetView("taskDialogDescription", x0, y0+heightTitle, x0+widthTitle-1, y0+heightTitle+heightDesc-1, 0); err != nil {
		if err != gocui.ErrUnknownView {
			return err
		}
		v.Title = "Description"
		v.Editable = true
		v.Editor = gocui.EditorFunc(_taskDescriptionEditor)
		v.Wrap = true
		applyPaletteToView(v)
		writeThemed(v, description)
		v.SetCursor(len(description), strings.Count(description, "\n"))

		g.SetKeybinding("taskDialogDescription", gocui.KeyCtrlK, gocui.ModNone, setCurrentViewCallback("taskDialogTitle"))
		g.SetKeybinding("taskDialogDescription", gocui.KeyCtrlL, gocui.ModNone, setCurrentViewCallback("taskDialogDueDate"))
		g.SetKeybinding("taskDialogDescription", gocui.KeyEnter, gocui.ModShift, _submitPromptTaskCallback(successCallback))
	}
	if v, err := g.SetView("taskDialogPriority", x0+widthTitle, y0, x0+widthTitle+widthPriority-1, y0+heightPriority-1, 0); err != nil {
		if err != gocui.ErrUnknownView {
			return err
		}
		v.Title = "Priority"
		v.Editable = true
		v.Editor = gocui.EditorFunc(_taskPriorityEditor)
		v.Wrap = false
		applyPaletteToView(v)

		priority := strconv.Itoa(priority)
		v.Clear()
		padding, err := centeredFprintf(v, "%s", priority)
		if err != nil {
			return err
		}
		err = v.SetCursor(padding+len(priority), 0)
		if err != nil {
			return err
		}

		g.SetKeybinding("taskDialogPriority", gocui.KeyEnter, gocui.ModNone, _submitPromptTaskCallback(successCallback))
		g.SetKeybinding("taskDialogPriority", gocui.KeyCtrlJ, gocui.ModNone, setCurrentViewCallback("taskDialogDueDate"))
		// TODO: Add support for Ctrl+H (Stupidly enough, it overlaps with backspace and I couldn't find a way to distinguish between them)

		// Make sure global keybindings don't interfere when priority view is focused
		g.SetKeybinding("taskDialogPriority", '/', gocui.ModNone, doNothing)
		g.SetKeybinding("taskDialogPriority", 'o', gocui.ModNone, doNothing)
		g.SetKeybinding("taskDialogPriority", '`', gocui.ModNone, doNothing)
	}
	if v, err := g.SetView("taskDialogDueDate", x0+widthTitle, y0+heightPriority, x0+widthTitle+widthPriority-1, y0+heightPriority+heightDueDate-1, 0); err != nil {
		if err != gocui.ErrUnknownView {
			return err
		}
		v.Title = "Due Date"
		v.Editable = true
		v.Wrap = false
		v.Editor = gocui.EditorFunc(oneLineEditor)
		applyPaletteToView(v)
		writeThemed(v, dueDate)
		v.SetCursor(len(dueDate), 0)

		g.SetKeybinding("taskDialogDueDate", gocui.KeyEsc, gocui.ModNone, closePromptTaskDialog)
		g.SetKeybinding("taskDialogDueDate", gocui.KeyTab, gocui.ModNone, setCurrentViewCallback("taskDialogTags"))
		g.SetKeybinding("taskDialogDueDate", gocui.KeyCtrlK, gocui.ModNone, setCurrentViewCallback("taskDialogPriority"))
		g.SetKeybinding("taskDialogDueDate", gocui.KeyCtrlJ, gocui.ModNone, setCurrentViewCallback("taskDialogTags"))
		g.SetKeybinding("taskDialogDueDate", gocui.KeyEnter, gocui.ModNone, _submitPromptTaskCallback(successCallback))
	}
	if v, err := g.SetView("taskDialogTags", x0+widthTitle, y0+heightPriority+heightDueDate, x0+widthTitle+widthPriority-1, y0+heightPriority+heightDueDate+heightTags-1, 0); err != nil {
		if err != gocui.ErrUnknownView {
			return err
		}
		v.Title = "Tags (comma-separated)"
		v.Editable = true
		v.Wrap = false
		v.Editor = gocui.EditorFunc(oneLineEditor)
		applyPaletteToView(v)
		writeThemed(v, strings.Join(tags, ", "))
		v.SetCursor(len(v.Buffer()), 0)

		g.SetKeybinding("taskDialogTags", gocui.KeyEsc, gocui.ModNone, closePromptTaskDialog)
		g.SetKeybinding("taskDialogTags", gocui.KeyTab, gocui.ModNone, setCurrentViewCallback("taskDialogTitle"))
		g.SetKeybinding("taskDialogTags", gocui.KeyCtrlK, gocui.ModNone, setCurrentViewCallback("taskDialogDueDate"))
		// TODO: Add support for Ctrl+H (Stupidly enough, it overlaps with backspace and I couldn't find a way to distinguish between them)
		g.SetKeybinding("taskDialogTags", gocui.KeyEnter, gocui.ModNone, _submitPromptTaskCallback(successCallback))
	}

	if _, err := g.View("taskDialogDescription"); err == nil {
		if err := resizeTaskDialog(g); err != nil {
			return err
		}
	}
	if focus != nil && focus.view != "" {
		if fv, err := g.View(focus.view); err == nil {
			col := focus.col
			line := focus.line
			if focus.view == "taskDialogPriority" {
				buf := []rune(fv.Buffer())
				start := 0
				for start < len(buf) && buf[start] == ' ' {
					start++
				}
				col = start + focus.col
			}
			if line < 0 {
				line = 0
			}
			if col < 0 {
				col = 0
			}
			g.Cursor = true
			if err := fv.SetCursor(col, line); err != nil {
				return err
			}
			if _, err := g.SetCurrentView(focus.view); err != nil {
				return err
			}
		}
	}

	return nil
}

func _submitPromptTaskCallback(successCallback func(title string, priority int, tags []string, dueDate string, description string) error) func(*gocui.Gui, *gocui.View) error {
	return func(g *gocui.Gui, v *gocui.View) error {
		titleView, err := g.View("taskDialogTitle")
		if err != nil {
			return err
		}
		priorityView, err := g.View("taskDialogPriority")
		if err != nil {
			return err
		}
		dueDateView, err := g.View("taskDialogDueDate")
		if err != nil {
			return err
		}
		tagsView, err := g.View("taskDialogTags")
		if err != nil {
			return err
		}
		descriptionView, err := g.View("taskDialogDescription")
		if err != nil {
			return err
		}

		title := strings.TrimSpace(titleView.Buffer())
		priorityStr := strings.TrimSpace(priorityView.Buffer())
		dueDate := strings.TrimSpace(dueDateView.Buffer())

		// Validate due date before proceeding
		if dueDate != "" {
			parsedRelativeDate, _, errRelative := utils.ParseRelativeDateTime(dueDate)
			if errRelative == nil {
				dueDate = parsedRelativeDate
			} else {
				parsedDateTime := utils.ParseDueDateTime(dueDate)

				if parsedDateTime == nil {
					err := promptMessageBox(
						g, "Invalid Due Date",
						activeTheme.Error.Render("Unsupported date format!")+" Valid examples:\n"+
							"\t- "+activeTheme.Accent.Render("Absolute")+": 2024-12-31, 2024-12-31 23:59, 2024-12-31 23:59:59\n"+
							"\t- "+activeTheme.Accent.Render("Relative")+": today, tonight, tomorrow, next week, 1 month, 3 days, 2 weeks, etc.\n"+
							"\t- "+activeTheme.Accent.Render("Empty")+" due means no due date",
						"taskDialogDueDate", true)
					if err != nil {
						return err
					}
					// Return nil to abort the submission and prevent the dialog from closing
					return nil
				}
			}
		}

		var priority int
		if priority, err = strconv.Atoi(priorityStr); err != nil {
			priority = cfg.DefaultPriority
		}
		tags := []string{}
		for tag := range strings.SplitSeq(tagsView.Buffer(), ",") {
			tag = strings.TrimSpace(tag)
			if tag != "" {
				tags = append(tags, tag)
			}
		}
		tags = utils.SortTags(tags, cfg.TagSortOrder)
		description := strings.TrimSpace(descriptionView.Buffer())

		if err := successCallback(title, priority, tags, dueDate, description); err != nil {
			// the callback can return an special error that prevents the dialog from
			// closing, allowing us to show an error message without losing the user's input
			if err == ErrPreventDialogClose {
				return nil
			}
			return err
		}

		if err := closePromptTaskDialog(g, v); err != nil {
			return err
		}

		return reloadTasks(g, v)
	}
}

func closePromptTaskDialog(g *gocui.Gui, _ *gocui.View) error {
	g.Cursor = false
	views := []string{"taskDialogTitle", "taskDialogDescription", "taskDialogPriority", "taskDialogDueDate", "taskDialogTags"}

	for _, v := range views {
		if err := g.DeleteView(v); err != nil {
			return err
		}
		// The keybindings need to be cleared each time to make sure each Task Dialog has the correct success callback
		g.DeleteKeybindings(v)
	}

	if _, err := g.SetCurrentView("tasks"); err != nil {
		return err
	}
	return updateViews(g)
}

func promptDeleteTask(g *gocui.Gui, v *gocui.View) error {
	if len(tasks) == 0 || selectedTask >= len(tasks) || selectedTask < 0 {
		return nil
	}

	maxX, maxY := g.Size()
	width := maxX / 2
	height := 2
	x0 := maxX/2 - width/2
	y0 := maxY/2 - height/2

	if v, err := g.SetView("deleteDialog", x0, y0, x0+width, y0+height, 0); err != nil {
		if err != gocui.ErrUnknownView {
			return err
		}
		v.Title = " Delete Task? "
		applyPaletteToView(v)
		writelnThemed(v, activeTheme.Error.Render("Move this task to trash? [Enter] Delete  [Esc] Cancel"))

		if _, err := g.SetCurrentView("deleteDialog"); err != nil {
			return err
		}
	}

	return nil
}

func submitDeleteTask(g *gocui.Gui, v *gocui.View) error {
	if len(tasks) > 0 && selectedTask < len(tasks) {
		t := tasks[selectedTask]
		taskID := t.ID
		taskTitle := t.Title

		entry, err := db.TrashTask(tigoRoot, taskID)
		if err != nil {
			if delErr := deleteViewDefault(g, v); delErr != nil {
				return delErr
			}
			return promptMessageBox(g, "Delete Failed", activeTheme.Error.Render("Failed to move task to trash:")+fmt.Sprintf("\n%v", err), "", false)
		}
		lastDeletedID = entry.ID
		lastDeletedEntry = entry.Entry
		trackChange("Delete", taskID, taskTitle, "")

		if selectedTask > 0 {
			selectedTask--
		}
	}

	if err := deleteViewDefault(g, v); err != nil {
		return err
	}

	if err := loadTasks(); err != nil {
		return err
	}
	return updateViews(g)
}

// undoDelete restores the most recently deleted task from the trash.
func undoDelete(g *gocui.Gui, v *gocui.View) error {
	target := lastDeletedEntry
	entry, err := db.RestoreTask(tigoRoot, target)
	if err != nil && target != "" {
		entry, err = db.RestoreTask(tigoRoot, "")
	}
	if err != nil {
		return promptMessageBox(g, "Undo Failed", activeTheme.Error.Render("No deleted task to restore:")+fmt.Sprintf("\n%v", err), "", false)
	}
	lastDeletedID = ""
	lastDeletedEntry = ""
	trackChange("Undo Delete", entry.ID, entry.Title, "")
	if err := loadTasks(); err != nil {
		return err
	}
	for i, t := range tasks {
		if t.ID == entry.ID {
			setSelectedTask(i)
			break
		}
	}
	return updateViews(g)
}

// searchEditor extends oneLineEditor with live filtering: every edit updates
// the visible task list without waiting for Enter.
func searchEditor(v *gocui.View, key gocui.Key, ch rune, mod gocui.Modifier) {
	oneLineEditor(v, key, ch, mod)
	applyLiveSearch(v)
}

// applyLiveSearch updates the query from the search view buffer and refilters
// the cached tasks. It is safe to call for every keystroke.
func applyLiveSearch(v *gocui.View) {
	query := strings.TrimSpace(v.Buffer())
	searchQuery = searchQueryType{
		type_: normalQuery,
		value: query,
	}
	if err := applyTaskFilters(); err != nil {
		logs.Append(logs.LevelError, "Search failed: %v", err)
		return
	}
	updateViews(ac.g)
}

func promptSearch(g *gocui.Gui, _ *gocui.View) error {
	maxX, maxY := g.Size()
	v, err := g.SetView("search", 0, maxY-4, maxX/3-1, maxY-2, 0)
	if err != nil {
		if err != gocui.ErrUnknownView {
			return err
		}
	}
	applyPaletteToView(v)
	g.Cursor = true
	v.Title = "/"
	v.Wrap = true
	v.Editable = true
	v.Editor = gocui.EditorFunc(searchEditor)

	_, err = g.SetCurrentView("search")
	return err
}

// rememberSearchQuery stores the last non-empty query so Up can recall it
// after Esc clears the search.
func rememberSearchQuery() {
	if searchQuery.value != "" {
		lastSearchQuery = searchQuery.value
	}
}

// clearSearch restores the full task list and removes the search view.
func clearSearch(g *gocui.Gui) error {
	rememberSearchQuery()
	searchQuery = searchQueryType{}
	if err := applyTaskFilters(); err != nil {
		return err
	}
	g.Cursor = false
	if err := g.DeleteView("search"); err != nil && err != gocui.ErrUnknownView {
		return err
	}
	if _, err := g.SetCurrentView("tasks"); err != nil {
		return err
	}
	return updateViews(g)
}

func searchClose(g *gocui.Gui, _ *gocui.View) error {
	return clearSearch(g)
}

func submitSearch(g *gocui.Gui, v *gocui.View) error {
	query := strings.TrimSpace(v.Buffer())
	searchQuery = searchQueryType{
		type_: normalQuery,
		value: query,
	}
	rememberSearchQuery()
	if err := applyTaskFilters(); err != nil {
		return err
	}
	g.Cursor = false

	if _, err := g.SetCurrentView("tasks"); err != nil {
		return err
	}
	return updateViews(g)
}

func searchCursorUp(g *gocui.Gui, v *gocui.View) error {
	query := lastSearchQuery
	if query == "" {
		query = searchQuery.value
	}
	v.Clear()
	writeThemed(v, query)
	v.SetCursor(len(query), 0)
	applyLiveSearch(v)
	return nil
}

func promptSort(g *gocui.Gui, v *gocui.View) error {
	maxX, maxY := g.Size()
	width := maxX / 2
	height := 5
	x0 := maxX/2 - width/2
	y0 := maxY/2 - height/2
	if v, err := g.SetView("sort", x0, y0, x0+width, y0+height, 0); err != nil {
		if err != gocui.ErrUnknownView {
			return err
		}
		v.Title = "Sort By"
		v.Highlight = true
		applyPaletteToView(v)
		v.SetCursor(0, 0)
		centeredFprintf(v, "1. Task ID \n")
		centeredFprintf(v, "2. Priority\n")
		centeredFprintf(v, "3. Due Date\n")
		centeredFprintf(v, "4. Title   \n")
	}
	_, err := g.SetCurrentView("sort")
	return err
}

func submitSort(g *gocui.Gui, v *gocui.View) error {
	_, cy := v.Cursor()
	switch cy {
	case 0:
		cfg.SortBy = "id"
	case 1:
		cfg.SortBy = "priority"
	case 2:
		cfg.SortBy = "due-date"
	case 3:
		cfg.SortBy = "title"
	default:
		return fmt.Errorf("selection out of range: %d", cy)
	}
	if err := deleteViewDefault(g, v); err != nil {
		return err
	}
	return reloadTasks(g, v)
}

type messageBoxOrigin struct {
	view   string
	cx, cy int
	ox, oy int
	valid  bool
	cursor bool
}

var messageBoxOrigins []messageBoxOrigin

func promptMessageBox(g *gocui.Gui, title, message, focusView string, focusCursor bool) error {
	if focusView == "" {
		if cur := g.CurrentView(); cur != nil && cur.Name() != "messageBox" {
			focusView = cur.Name()
		}
	}
	if focusView == "" || focusView == "messageBox" {
		if len(messageBoxOrigins) > 0 {
			focusView = messageBoxOrigins[len(messageBoxOrigins)-1].view
		} else {
			focusView = "tasks"
		}
	}
	origin := messageBoxOrigin{view: focusView, cursor: focusCursor}
	if originView, err := g.View(focusView); err == nil {
		origin.cx, origin.cy = originView.Cursor()
		origin.ox, origin.oy = originView.Origin()
		origin.valid = true
	}
	maxX, maxY := g.Size()
	width := 0
	height := 1
	for line := range strings.SplitSeq(message, "\n") {
		width = max(width, utils.TextLen(line)+4)
		height++
	}
	x0 := maxX/2 - width/2
	y0 := maxY/2 - height/2
	if v, err := g.SetView("messageBox", x0, y0, x0+width, y0+height, 0); err != nil {
		g.Cursor = false
		if err != gocui.ErrUnknownView {
			return err
		}
		applyPaletteToView(v)
		v.Title = title
		v.Editable = false
		writeThemed(v, message)
		messageBoxOrigins = append(messageBoxOrigins, origin)
		closeBox := func(g *gocui.Gui, v *gocui.View) error {
			if len(messageBoxOrigins) > 0 {
				origin = messageBoxOrigins[len(messageBoxOrigins)-1]
				messageBoxOrigins = messageBoxOrigins[:len(messageBoxOrigins)-1]
			}
			g.Cursor = origin.cursor
			g.DeleteKeybindings("messageBox")
			if err := g.DeleteView("messageBox"); err != nil {
				return err
			}
			if _, err := g.SetCurrentView(origin.view); err != nil {
				if _, fallbackErr := g.SetCurrentView("tasks"); fallbackErr != nil {
					return fallbackErr
				}
			}
			if err := updateViews(g); err != nil {
				return err
			}
			if origin.valid {
				if ov, err := g.View(origin.view); err == nil {
					_ = ov.SetOrigin(origin.ox, origin.oy)
					_ = ov.SetCursor(origin.cx, origin.cy)
				}
			}
			return nil
		}
		g.SetKeybinding("messageBox", gocui.KeyEnter, gocui.ModNone, closeBox)
		g.SetKeybinding("messageBox", gocui.KeyEsc, gocui.ModNone, closeBox)
		g.SetKeybinding("messageBox", gocui.MouseLeft, gocui.ModNone, closeBox)
	}
	_, err := g.SetCurrentView("messageBox")
	return err
}
