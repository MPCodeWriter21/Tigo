package ui

import (
	"fmt"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/atotto/clipboard"
	"github.com/awesome-gocui/gocui"

	"github.com/MPCodeWriter21/Tigo/internal/config"
	"github.com/MPCodeWriter21/Tigo/internal/keymap"
	"github.com/MPCodeWriter21/Tigo/pkg/db"
	"github.com/MPCodeWriter21/Tigo/pkg/logs"
	"github.com/MPCodeWriter21/Tigo/pkg/task"
	"github.com/MPCodeWriter21/Tigo/pkg/utils"
)

var killedText string

func doNothing(g *gocui.Gui, v *gocui.View) error { return nil }

func quit(g *gocui.Gui, v *gocui.View) error {
	return gocui.ErrQuit
}

func deleteViewAndSetCurrent(viewName string, cursor bool, deleteKeybindings bool) func(*gocui.Gui, *gocui.View) error {
	return func(g *gocui.Gui, v *gocui.View) error {
		if deleteKeybindings {
			g.DeleteKeybindings(v.Name())
		}
		g.Cursor = cursor

		if err := g.DeleteView(v.Name()); err != nil {
			return err
		}
		if _, err := g.SetCurrentView(viewName); err != nil {
			return err
		}
		return updateViews(g)
	}
}

var deleteViewDefault = deleteViewAndSetCurrent("tasks", false, false)

func toggleTaskStatus(g *gocui.Gui, v *gocui.View) error {
	if len(tasks) == 0 || selectedTask >= len(tasks) || selectedTask < 0 {
		return nil
	}
	t := tasks[selectedTask]
	oldStatus := t.Status
	_, err := db.ToggleStatus(tigoRoot, t)
	if err != nil {
		return promptMessageBox(g, "Toggle Failed", fmt.Sprintf("\x1b[31mFailed to change task status:\x1b[39m\n%v", err), "", false)
	}
	if oldStatus != t.Status {
		switch t.Status {
		case "OPEN":
			trackChange("Open", t.ID, t.Title, "")
		case "CLOSED":
			trackChange("Close", t.ID, t.Title, "")
		default:
			trackChange("Update", t.ID, t.Title, fmt.Sprintf("Status: %s -> %s", oldStatus, t.Status))
		}
	}
	return nil
}

func cursorDown(g *gocui.Gui, v *gocui.View) error {
	cx, cy := v.Cursor()
	y := v.LinesHeight()
	if cy < y-2 {
		return v.SetCursor(cx, cy+1)
	}
	return nil
}

func cursorUp(g *gocui.Gui, v *gocui.View) error {
	cx, cy := v.Cursor()
	if cy > 0 {
		return v.SetCursor(cx, cy-1)
	}
	return nil
}

func copyLine(g *gocui.Gui, v *gocui.View) error {
	_, cy := v.Cursor()
	line, err := v.Line(cy)
	if err != nil {
		return err
	}
	line = strings.TrimSpace(line)
	if line == "" {
		return nil
	}
	clipboard.WriteAll(line)
	logs.Append(logs.LevelInfo, "Copied line to clipboard: \x1b[32m%q\x1b[39m", line)
	return nil
}

func setCurrentViewCallback(name string) func(*gocui.Gui, *gocui.View) error {
	return func(g *gocui.Gui, v *gocui.View) error {
		_, err := g.SetCurrentView(name)
		return err
	}
}

func setCurrentViewCallbackCursor(name string, cursor bool) func(*gocui.Gui, *gocui.View) error {
	return func(g *gocui.Gui, v *gocui.View) error {
		g.Cursor = cursor
		_, err := g.SetCurrentView(name)
		return err
	}
}

// Works the same as fmt.Fprintf, except if searchQuery is set, it highlights the matching text in the view.
func searchedFprintf(v *gocui.View, format string, a ...any) {
	// Some queries match the already existing ANSI escape codes, which USED TO CAUSE
	// the highlighting to break. For example, searching for "43m" WOULD match the yellow
	// background code and break the highlighting.
	// I AM SO F***KING PROUD OF MYSELF FOR SOLVING THIS!
	line := fmt.Sprintf(format, a...)
	// If the search query is not empty, highlight the searched query
	if searchQuery.value != "" {
		re := utils.SearchQueryRegEx(searchQuery.value)
		// Get all the positions where line matches the given search query, and insert the highlight color before the match and the reset color after the match
		matches := re.FindAllStringIndex(line, -1)
		// Find all the places ANSI escape codes are
		// We use these positions to invalidate the search query matches that are inside ANSI escape codes
		allANSIRegexPlus := regexp.MustCompile(`(?:\x1b\[[0-9;]*m)+`)
		allAnsiMatches := allANSIRegexPlus.FindAllStringIndex(line, -1)
		validMatches := make([][]int, 0, len(matches))
		for _, match := range matches {
			invalid := false
			for _, ansiMatch := range allAnsiMatches {
				// A N S I
				//  match
				if match[0] >= ansiMatch[0] && match[1] <= ansiMatch[1] {
					invalid = true
					break
				}
				//     A N S I
				//  match
				if match[0] <= ansiMatch[0] && match[1] > ansiMatch[0] {
					invalid = true
					break
				}
				// A N S I
				//      match
				if match[0] < ansiMatch[1] && match[1] > ansiMatch[1] {
					invalid = true
					break
				}
			}
			if !invalid {
				validMatches = append(validMatches, match)
			}
		}
		offset := 0
		for _, match := range validMatches {
			start := match[0] + offset
			end := match[1] + offset

			resetColor := "\x1b[49m"
			// Try to find the last ANSI escape code before the match and use its background color as the reset color,
			// so that only the searched query is highlighted with the highlight color, and the rest of the line remains the same.
			ansiMatches := utils.AllANSIRegex.FindAllStringIndex(line[:start], -1)
			if len(ansiMatches) > 0 {
				// Loop through results from the last to the first
				for i := len(ansiMatches) - 1; i >= 0; i-- {
					lastAnsi := line[ansiMatches[i][0]:ansiMatches[i][1]]
					bgRegex := regexp.MustCompile(`(4[0-9])(m|;)`)
					bgMatch := bgRegex.FindStringSubmatch(lastAnsi)
					if bgMatch != nil {
						// Join all the colors from i to the end, and use it as the reset color
						resetColor = ""
						for j := i; j < len(ansiMatches); j++ {
							resetColor += line[ansiMatches[j][0]:ansiMatches[j][1]]
						}
						break
					}
				}
			}

			line = line[:start] + "\x1b[43m" + line[start:end] + resetColor + line[end:]
			offset += len("\x1b[43m") + len(resetColor)
		}
	}
	fmt.Fprint(v, line)
}

// Prints the formatted string centered in the view. Returns the number of padding spaces added on each side.
func centeredFprintf(v *gocui.View, format string, a ...any) (int, error) {
	line := fmt.Sprintf(format, a...)
	trimmedLine := strings.TrimRight(line, "\n")
	trailingNewLines := line[len(trimmedLine):]
	width, _ := v.Size()
	paddingLength := (width - utils.TextLen(trimmedLine)) / 2
	padding := strings.Repeat(" ", paddingLength)
	_, err := fmt.Fprintf(v, "%s%s%s%s", padding, trimmedLine, padding, trailingNewLines)
	return paddingLength, err
}

func cursorLeftWord(v *gocui.View) error {
	cx, cy := v.Cursor()
	line, err := v.Line(cy)
	if err != nil {
		return err
	}
	runes := []rune(line)

	if cx <= 0 {
		if cy > 0 {
			prevLine, err := v.Line(cy - 1)
			if err != nil {
				return err
			}
			v.SetCursor(len([]rune(prevLine)), cy-1)
		}
		return nil
	}

	pos := cx - 1
	// Skip whitespace
	for pos >= 0 && (runes[pos] == ' ' || runes[pos] == '\t') {
		pos--
	}
	// Skip non-whitespace, non-word chars (punctuation)
	for pos >= 0 && runes[pos] != ' ' && runes[pos] != '\t' && !isWordRune(runes[pos]) {
		pos--
	}
	// Skip word chars
	for pos >= 0 && isWordRune(runes[pos]) {
		pos--
	}
	v.SetCursor(pos+1, cy)
	return nil
}

func cursorRightWord(v *gocui.View) error {
	cx, cy := v.Cursor()
	line, err := v.Line(cy)
	if err != nil {
		return err
	}
	runes := []rune(line)

	if cx >= len(runes) {
		if cy < v.LinesHeight()-1 {
			v.SetCursor(0, cy+1)
		}
		return nil
	}

	pos := cx
	// If at a non-word, non-space char, skip past them
	if pos < len(runes) && runes[pos] != ' ' && runes[pos] != '\t' && !isWordRune(runes[pos]) {
		for pos < len(runes) && runes[pos] != ' ' && runes[pos] != '\t' && !isWordRune(runes[pos]) {
			pos++
		}
		return v.SetCursor(pos, cy)
	}
	// Skip word chars
	for pos < len(runes) && isWordRune(runes[pos]) {
		pos++
	}
	// Skip spaces to find next word
	for pos < len(runes) && (runes[pos] == ' ' || runes[pos] == '\t') {
		pos++
	}
	v.SetCursor(pos, cy)
	return nil
}

func isWordRune(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_'
}

// An extension of gocui's default editor that supports
// + Home and End keys
func simpleEditor(v *gocui.View, key gocui.Key, ch rune, mod gocui.Modifier) {
	if ch != 0 && mod == 0 {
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
	case gocui.KeySpace:
		v.EditWrite(' ')
	case gocui.KeyBackspace, gocui.KeyBackspace2:
		v.EditDelete(true)
	case gocui.KeyDelete:
		v.EditDelete(false)
	case gocui.KeyInsert:
		v.Overwrite = !v.Overwrite
	case gocui.KeyEnter:
		v.EditNewLine()
		v.MoveCursor(0, 0)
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
			for i := 0; i < cx; i++ {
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
		v.EditWrite('\t')
	case gocui.KeyEsc:
		// If not here the esc key will act like the KeySpace
	default:
		v.EditWrite(ch)
	}
}

// A simple editor that does not allow more than one line of text, and supports
// Home and End keys
func oneLineEditor(v *gocui.View, key gocui.Key, ch rune, mod gocui.Modifier) {
	if ch != 0 && mod == 0 {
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
	case gocui.KeySpace:
		v.EditWrite(' ')
	case gocui.KeyBackspace, gocui.KeyBackspace2:
		v.EditDelete(true)
	case gocui.KeyDelete:
		v.EditDelete(false)
	case gocui.KeyInsert:
		v.Overwrite = !v.Overwrite
	case gocui.KeyEnter:
		// Ignore enter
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
		v.EditWrite('\t')
	case gocui.KeyEsc:
		// If not here the esc key will act like the KeySpace
	default:
		v.EditWrite(ch)
	}
}

func showCurrentTigoDirectory(g *gocui.Gui, v *gocui.View) error {
	return promptMessageBox(g, "Current Tigo Directory", tigoRoot, "", false)
}

// StartupConfigError sets the startup error to be displayed when the UI starts.
func StartupConfigError(err error) {
	startupErr = err
}

// prepareConfigReload loads and validates the configuration, including the
// keymap, before the running UI swaps any state.
func prepareConfigReload(root string) (*config.TigoConfig, error) {
	newCfg, err := config.LoadConfig(root)
	if err != nil {
		return nil, err
	}
	if _, err := keymap.Build(newCfg.Keys); err != nil {
		return nil, err
	}
	return newCfg, nil
}

// reloadConfig reloads the configuration from disk and updates the views. It keeps the same task selected if it still exists after reloading.
func reloadConfig(g *gocui.Gui, _ *gocui.View) error {
	newCfg, err := prepareConfigReload(tigoRoot)
	if err != nil {
		return promptMessageBox(g, "Invalid Config",
			fmt.Sprintf("\x1b[31mFailed to reload config:\x1b[39m\n%s\nCurrent config is unchanged.", err.Error()),
			"tasks", false)
	}
	if err := applyKeymap(g, newCfg); err != nil {
		return promptMessageBox(g, "Invalid Keymap",
			fmt.Sprintf("\x1b[31mFailed to reload keybindings:\x1b[39m\n%s\nCurrent keymap is unchanged.", err.Error()),
			"tasks", false)
	}
	cfg = newCfg
	g.Mouse = cfg.UI.Mouse
	logs.Append(logs.LevelInfo, "Config reloaded.")
	return reloadTasks(g, nil)
}

// openConfigFile opens the local config file in the user's default text editor.
func openConfigFile(g *gocui.Gui, _ *gocui.View) error {
	gocui.Suspend()
	defer gocui.Resume()

	configFilePath := filepath.Join(tigoRoot, "config.yaml")
	err := utils.OpenInEditor(configFilePath, tigoRoot)
	if err != nil {
		return err
	}
	return reloadConfig(g, nil)
}

// loadTasks loads every task from disk into the cache and then applies the
// current search and config filters. Call applyTaskFilters for live updates
// that only change the visible subset.
func loadTasks() error {
	taskIDs, err := db.DiscoverTasks(tigoRoot)
	if err != nil {
		return err
	}

	allTasks = make([]*task.Task, 0, len(taskIDs))
	for _, id := range taskIDs {
		t, err := task.Parse(id, filepath.Join(tigoRoot, id, "TASK.md"))
		if err == nil {
			allTasks = append(allTasks, t)
		}
	}
	allTasksCount = len(allTasks)
	return applyTaskFilters()
}

// applyTaskFilters rebuilds the visible task list from the cached tasks.
// It never touches the disk, so it is cheap enough to call on each keystroke.
func applyTaskFilters() error {
	if allTasks == nil {
		return loadTasks()
	}
	tasks = make([]*task.Task, 0, len(allTasks))
	for _, t := range allTasks {
		if taskMatchesFilters(t, searchQuery, cfg.ShowClosed) {
			tasks = append(tasks, t)
		}
	}
	if err := sortTaskList(tasks, cfg.SortBy); err != nil {
		return err
	}
	// Ensure selectedTask is within bounds after filtering.
	selectedTask = max(min(selectedTask, len(tasks)-1), 0)
	return nil
}

// taskMatchesFilters reports whether a task should be visible for the given
// search query and closed-task setting.
func taskMatchesFilters(t *task.Task, query searchQueryType, showClosed bool) bool {
	// A query that looks like a task ID always shows that task, even when
	// closed tasks are hidden.
	if utils.IDRegEx.MatchString(query.value) &&
		utils.SearchQueryRegEx(query.value).MatchString(t.ID) {
		return true
	}
	if !showClosed && t.Status == "CLOSED" {
		return false
	}
	if query.value == "" {
		return true
	}

	re := utils.SearchQueryRegEx(query.value)
	switch query.type_ {
	case tagQuery:
		for _, tag := range t.Tags {
			if re.MatchString(tag) {
				return true
			}
		}
		return false
	case normalQuery:
		return re.MatchString(t.Title + t.Description + strings.Join(t.Tags, " "))
	default:
		// Unknown query types fall back to normal matching instead of
		// panicking while the user is typing.
		return re.MatchString(t.Title + t.Description + strings.Join(t.Tags, " "))
	}
}

// sortTaskList sorts tasks using the configured sort option.
func sortTaskList(list []*task.Task, sortBy string) error {
	// Ranks tasks by due date, using parsed time when available.
	// Falls back to ID comparison when both tasks lack a due date.
	dueDateSorter := func(i, j int) bool {
		a, b := list[i], list[j]
		if a.DueDateTime == nil && b.DueDateTime == nil {
			if a.DueDate == "" || b.DueDate == "" {
				return a.ID < b.ID
			}
			return a.DueDate < b.DueDate
		}
		if a.DueDateTime == nil {
			return false
		}
		if b.DueDateTime == nil {
			return true
		}
		if !a.DueDateTime.Equal(*b.DueDateTime) {
			return a.DueDateTime.Before(*b.DueDateTime)
		}
		return a.DueDate < b.DueDate
	}

	switch sortBy {
	case "id":
		sort.Slice(list, func(i, j int) bool {
			return list[i].ID < list[j].ID
		})
	case "priority":
		sort.Slice(list, func(i, j int) bool {
			if list[i].Priority != list[j].Priority {
				return list[i].Priority > list[j].Priority
			}
			// Fall back to due date sorting if priorities are equal
			return dueDateSorter(i, j)
		})
	case "due-date":
		sort.Slice(list, dueDateSorter)
	case "title":
		sort.Slice(list, func(i, j int) bool {
			return list[i].Title < list[j].Title
		})
	default:
		return fmt.Errorf("invalid sort option: %s", sortBy)
	}
	return nil
}

// reloadTasks reloads the tasks from disk and updates the views. It keeps the same task selected if it still exists after reloading.
func reloadTasks(g *gocui.Gui, _ *gocui.View) error {
	var selectedID string
	if len(tasks) > 0 && selectedTask < len(tasks) && selectedTask >= 0 {
		selectedID = tasks[selectedTask].ID
	}
	if err := loadTasks(); err != nil {
		return err
	}
	for i, t := range tasks {
		if t.ID == selectedID {
			selectedTask = i
			break
		}
	}
	return updateViews(g)
}

func recordHistory(id string) {
	if taskHistory.pos < len(taskHistory.entries)-1 {
		taskHistory.entries = taskHistory.entries[:taskHistory.pos+1]
	}
	if len(taskHistory.entries) > 0 && taskHistory.entries[taskHistory.pos] == id {
		return
	}
	taskHistory.entries = append(taskHistory.entries, id)
	if len(taskHistory.entries) > taskHistoryMax {
		taskHistory.entries = taskHistory.entries[1:]
	}
	taskHistory.pos = len(taskHistory.entries) - 1
}

func setSelectedTask(index int) {
	if index < 0 || index >= len(tasks) || index == selectedTask {
		return
	}
	recordHistory(tasks[selectedTask].ID)
	selectedTask = index
	recordHistory(tasks[selectedTask].ID)
}

// navigateToHistory navigates to a task ID from history and updates selectedTask.
func navigateToHistory(g *gocui.Gui, id string) error {
	for i, t := range tasks {
		if t.ID == id {
			selectedTask = i
			return updateViews(g)
		}
	}
	// Task not in current list, try loading from disk
	t, err := task.Parse(id, filepath.Join(tigoRoot, id, "TASK.md"))
	if err != nil {
		return nil
	}
	tasks = append(tasks, t)
	selectedTask = len(tasks) - 1
	return updateViews(g)
}

// goBackInHistory navigates backward in the task jump history.
func goBackInHistory(g *gocui.Gui, _ *gocui.View) error {
	if taskHistory.pos <= 0 {
		return nil
	}
	taskHistory.pos--
	return navigateToHistory(g, taskHistory.entries[taskHistory.pos])
}

// goForwardInHistory navigates forward in the task jump history.
func goForwardInHistory(g *gocui.Gui, _ *gocui.View) error {
	if taskHistory.pos >= len(taskHistory.entries)-1 {
		return nil
	}
	taskHistory.pos++
	return navigateToHistory(g, taskHistory.entries[taskHistory.pos])
}
