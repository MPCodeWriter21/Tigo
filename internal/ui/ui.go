/* Package ui contains TUI Code for Tigo */
package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/MPCodeWriter21/Tigo/internal/gocui"

	"github.com/MPCodeWriter21/Tigo/internal/config"
	"github.com/MPCodeWriter21/Tigo/internal/ui/theme"
	"github.com/MPCodeWriter21/Tigo/pkg/logs"
	"github.com/MPCodeWriter21/Tigo/pkg/task"
	"github.com/MPCodeWriter21/Tigo/pkg/utils"
)

const taskHistoryMax = 256

var (
	tigoRoot         string
	tasks            []*task.Task
	allTasks         []*task.Task     // Cached tasks loaded from disk, before filtering
	allTasksCount    int          = 0 // Total number of tasks, including the hidden ones
	selectedTask     int          = 0 // Index of the currently selected task in the tasks slice
	cfg              *config.TigoConfig
	searchQuery      searchQueryType
	lastSearchQuery  string // Last non-empty query, recalled with Up in the search prompt
	lastDeletedID    string // Task ID moved to trash in this session
	lastDeletedEntry string // Trash entry name for the last deleted task
	currentDetail    detail
	startupErr       error // Non-nil if config loading failed on launch

	taskHistory struct {
		entries []string // stack of task IDs visited
		pos     int      // current position in history
	}
)

type detailType int

const (
	normalDetail detailType = iota
	taskIDDetail
	tagDetail
	filePathDetail
	urlDetail
)

type detail struct {
	type_      detailType // The type of the detail
	value      string     // The value of the detail, without ANSI escape codes and trimmed of whitespace
	detailLine string     // The whole line of the detail, with ANSI escape codes, used for determining the position of the detail in the details view
}

type queryType int

const (
	normalQuery = iota
	tagQuery
)

type searchQueryType struct {
	type_ queryType // The type of the search query, normal search query or tag search query
	value string    // The value of the search query
}

// Run initializes and runs the GUI.
func Run(root string, conf *config.TigoConfig) error {
	// Enter Alternate Screen Buffer (hide main terminal content)
	fmt.Print(altScreenEnter)

	tigoRoot = root
	cfg = conf
	applyThemeConfig(cfg, true)

	g, err := gocui.NewGui(gocui.OutputTrue, true)
	if err != nil {
		return err
	}
	g.Mouse = cfg.UI.Mouse
	ac.g = g

	defer func() { g.Cursor = true }()
	defer g.Close()
	defer fmt.Print(showCursor)     // Make cursor visible
	defer fmt.Print(altScreenLeave) // Disable alternate screen

	logs.RegisterCallback("updateViews", func() {
		g.Update(updateViews)
	})

	gocui.DefaultEditor = gocui.EditorFunc(simpleEditor)
	g.SetManagerFunc(layout)

	if err := initKeybindings(g); err != nil {
		return err
	}
	if err := initMouseBindings(g); err != nil {
		return err
	}
	if err := initSettingsBindings(g); err != nil {
		return err
	}

	if err := loadTasks(); err != nil {
		return err
	}
	startActiveTaskWatcher(g, tigoRoot)
	defer stopActiveTaskWatcher()
	if len(taskHistory.entries) == 0 && len(tasks) > 0 {
		recordHistory(tasks[selectedTask].ID)
	}

	updateGitState()
	if gitRepo {
		gitFetch(g, nil)
	}

	// Show config error as a message box on startup
	if startupErr != nil {
		err := startupErr
		startupErr = nil
		g.Update(func(g *gocui.Gui) error {
			return promptMessageBox(g, "Invalid Config",
				activeTheme.Error.Render("Config file has errors:")+
					fmt.Sprintf("\n%s\n\nPress Enter to continue.", err.Error()),
				"tasks", false)
		})
	}

	if err := g.MainLoop(); err != nil && err != gocui.ErrQuit {
		return err
	}

	return nil
}

func layout(g *gocui.Gui) error {
	maxX, maxY := g.Size()

	var frameRunes []rune
	switch cfg.FrameStyle {
	case "single":
		frameRunes = []rune{'─', '│', '┌', '┐', '└', '┘', '├', '┤', '┬', '┴', '┼'}
	case "double":
		frameRunes = []rune{'═', '║', '╔', '╗', '╚', '╝', '╠', '╣', '╦', '╩', '╬'}
	case "round":
		frameRunes = []rune{'─', '│', '╭', '╮', '╰', '╯'}
	default:
		return fmt.Errorf("invalid frame style: %s", cfg.FrameStyle)
	}
	applyPaletteToGui(g)
	for _, view := range g.Views() {
		view.FrameRunes = frameRunes
		applyPaletteToView(view)
	}
	if currentView := g.CurrentView(); currentView != nil {
		if currentFrame, ok := activeTheme.Palette.ClassicCurrentFrameColor(); ok {
			currentView.FrameColor = currentFrame
		} else {
			currentView.FrameColor = paletteColor(activeTheme.Palette.Accent)
		}
	}

	if v, err := g.SetView("tasks", 0, 0, maxX/3-1, maxY-2, 0); err != nil {
		if err != gocui.ErrUnknownView {
			return err
		}
		v.Title = "Tasks"
		applyPaletteToView(v)
		if _, err := g.SetCurrentView("tasks"); err != nil {
			return err
		}
	}

	detailHeight := (maxY - 2) * 2 / 3
	if detailHeight < 5 {
		detailHeight = maxY - 2
	}
	logHeight := (maxY - 2) - detailHeight
	hasLogs := logHeight >= 3

	if v, err := g.SetView("details", maxX/3, 0, maxX-1, detailHeight-1, 0); err != nil {
		if err != gocui.ErrUnknownView {
			return err
		}
		v.Title = "Details"
		v.Wrap = true
		applyPaletteToView(v)
	}

	if hasLogs {
		if v, err := g.SetView("logs", maxX/3, detailHeight, maxX-1, maxY-2, 0); err != nil {
			g.SetViewOnBottom("logs")
			if err != gocui.ErrUnknownView {
				return err
			}
			v.Title = "Logs"
			v.Wrap = false
			applyPaletteToView(v)
		}
	} else {
		g.DeleteView("logs")
	}

	if v, err := g.SetView("statusBar", -1, maxY-2, maxX, maxY, 0); err != nil {
		if err != gocui.ErrUnknownView {
			return err
		}
		v.Frame = false
		applyPaletteToView(v)
	}

	if searchQuery.value != "" {
		if v, err := g.SetView("search", 0, maxY-4, maxX/3-1, maxY-2, 0); err != nil {
			if err != gocui.ErrUnknownView {
				return err
			}
			v.Title = "/"
			v.Wrap = true
			v.Editable = true
			applyPaletteToView(v)
		}
	}

	if err := resizeDialogs(g, maxX, maxY); err != nil {
		return err
	}

	return updateViews(g)
}

func resizeTaskDialog(g *gocui.Gui) error {
	maxX, maxY := g.Size()
	widthTitle := maxX / 2
	widthPriority := maxX / 6
	heightTitle := 3
	heightPriority := 3
	heightDueDate := 3
	heightTags := 3
	minDesc := heightPriority + heightDueDate + heightTags - heightTitle
	maxDesc := min(maxY/2, 24)

	descV, err := g.View("taskDialogDescription")
	if err != nil {
		return err
	}
	contentWidth := widthTitle - 2
	needed := utils.CalcVisualLines(descV.Buffer(), contentWidth) + 2
	heightDesc := max(minDesc, min(needed, maxDesc))

	x0 := maxX/2 - widthTitle/2 - widthPriority/2
	y0 := maxY/2 - heightTitle/2 - heightDesc/2
	g.SetView("taskDialogTitle", x0, y0, x0+widthTitle-1, y0+heightTitle-1, 0)
	g.SetView("taskDialogDescription", x0, y0+heightTitle, x0+widthTitle-1, y0+heightTitle+heightDesc-1, 0)
	g.SetView("taskDialogPriority", x0+widthTitle, y0, x0+widthTitle+widthPriority-1, y0+heightPriority-1, 0)
	g.SetView("taskDialogDueDate", x0+widthTitle, y0+heightPriority, x0+widthTitle+widthPriority-1, y0+heightPriority+heightDueDate-1, 0)
	g.SetView("taskDialogTags", x0+widthTitle, y0+heightPriority+heightDueDate, x0+widthTitle+widthPriority-1, y0+heightPriority+heightDueDate+heightTags-1, 0)
	return nil
}

func resizeDialogs(g *gocui.Gui, maxX, maxY int) error {
	if taskMenu.Active {
		width := contextMenuWidth(taskMenu.Items)
		height := len(taskMenu.Items) + 1
		x0, y0, x1, y1 := layoutContextMenu(taskMenu.AnchorX, taskMenu.AnchorY, width, height, maxX, maxY)
		taskMenu.ViewX, taskMenu.ViewY, taskMenu.ViewX1, taskMenu.ViewY1 = x0, y0, x1, y1
		if _, err := g.SetView("contextMenu", x0, y0, x1, y1, 0); err != nil && err != gocui.ErrUnknownView {
			return err
		}
	}

	if _, err := g.View("taskDialogTitle"); err == nil {
		resizeTaskDialog(g)
	}

	if _, err := g.View("commitFiles"); err == nil {
		width := max(maxX*2/3, 50)
		x0 := maxX/2 - width/2
		titleHeight := 3
		bodyHeight := 6
		totalHeight := titleHeight + bodyHeight
		y0 := maxY/2 - totalHeight/2
		fileListWidth := width * 3 / 10
		msgX0 := x0 + fileListWidth + 1
		msgWidth := width - fileListWidth - 1
		g.SetView("commitFiles", x0, y0, x0+fileListWidth, y0+totalHeight, 0)
		g.SetView("commitSubject", msgX0, y0, msgX0+msgWidth, y0+titleHeight-1, 0)
		g.SetView("commitBody", msgX0, y0+titleHeight, msgX0+msgWidth, y0+totalHeight, 0)
	}

	if v, err := g.View("deleteDialog"); err == nil {
		line, _ := v.Line(0)
		width := max(maxX/2, utils.TextLen(line)+2)
		height := 2
		x0 := maxX/2 - width/2
		y0 := maxY/2 - height/2
		g.SetView("deleteDialog", x0, y0, x0+width, y0+height, 0)
	}

	if _, err := g.View("sort"); err == nil {
		width := maxX / 2
		height := 5
		x0 := maxX/2 - width/2
		y0 := maxY/2 - height/2
		g.SetView("sort", x0, y0, x0+width, y0+height, 0)
	}

	if v, err := g.View("messageBox"); err == nil {
		buf := v.Buffer()
		width := 0
		height := 1
		for line := range strings.SplitSeq(buf, "\n") {
			width = max(width, utils.TextLen(line)+4)
			height++
		}
		x0 := maxX/2 - width/2
		y0 := maxY/2 - height/2
		g.SetView("messageBox", x0, y0, x0+width, y0+height, 0)
	}

	if _, err := g.View("branches"); err == nil {
		width := max(maxX/2, 30)
		height := min(len(branches)+2, maxY/2)
		x0 := maxX/2 - width/2
		y0 := maxY/2 - height/2
		g.SetView("branches", x0, y0, x0+width, y0+height, 0)
	}

	if _, err := g.View("autoComplete"); err == nil {
		acShow()
	}

	if helpPopupState.Active {
		if err := layoutHelpPopup(g); err != nil {
			return err
		}
	} else if v, err := g.View("help"); err == nil {
		buf := v.Buffer()
		width := 0
		height := 1
		for line := range strings.SplitSeq(buf, "\n") {
			width = max(width, utils.TextLen(line)+4)
			height++
		}
		if width > maxX {
			width = maxX - 1
		}
		if height > maxY {
			height = maxY - 1
		}
		x0 := maxX/2 - width/2
		y0 := maxY/2 - height/2
		g.SetView("help", x0, y0, x0+width, y0+height, 0)
	}

	return nil
}

func updateViews(g *gocui.Gui) error {
	tasksView, err := g.View("tasks")
	if err != nil {
		return err
	}
	detailsView, err := g.View("details")
	if err != nil {
		return err
	}
	statusBarView, err := g.View("statusBar")
	if err != nil {
		return err
	}

	// tasks view
	ox, oy := tasksView.Origin()
	tasksWidth, tasksHeight := tasksView.Size()
	tasksView.Clear()
	if len(tasks) > 0 {
		tasksView.Highlight = true
		for _, t := range tasks {
			statusStyle := activeTheme.StatusCustom
			switch t.Status {
			case "OPEN":
				statusStyle = activeTheme.StatusOpen
				if cfg.DueColorEnabled && t.DueDateTime != nil {
					statusStyle = dueDateStyle(t.DueDateTime)
				}
			case "CLOSED":
				statusStyle = activeTheme.StatusClosed
			}
			text := " " + activeTheme.Accent.Render("[") + statusStyle.Render(t.Status) +
				activeTheme.Accent.Render("]") + " " + t.Title
			pad := strings.Repeat(" ", max(0, tasksWidth-utils.TextLen(text)))
			searchedFprintf(tasksView, "%s%s\n", text, pad)
		}
		if selectedTask < oy+2 {
			oy = selectedTask - 2
		}
		if selectedTask > oy+tasksHeight-3 {
			oy = selectedTask - tasksHeight + 3
		}
		if oy < 0 {
			oy = 0
		}
		tasksView.SetOrigin(ox, oy)
		tasksView.SetCursor(0, selectedTask-oy)
	} else {
		tasksView.Highlight = false
		writelnThemed(tasksView, activeTheme.Error.Render(fmt.Sprintf("No tasks found. [%d deselected]", allTasksCount)))
		if searchQuery.value != "" {
			writelnThemed(tasksView, "Search query: "+activeTheme.Success.Render(fmt.Sprintf("%q", searchQuery.value)))
		}
		writelnThemed(tasksView, "Directory: "+activeTheme.Success.Render(fmt.Sprintf("%q", tigoRoot)))
		writelnThemed(tasksView, "")
		writelnThemed(tasksView, activeTheme.Accent.Render("Press 'n' to create a new task."))
	}

	// details view
	var (
		cx = new(int)
		cy = new(int)
	)
	*cx, *cy = detailsView.Cursor()
	_, oy = detailsView.Origin()
	detailsView.Clear()
	if len(tasks) > 0 && selectedTask >= 0 && selectedTask < len(tasks) {
		t := tasks[selectedTask]
		showSelection := g.CurrentView() == detailsView

		detailsFprintf(detailsView, cx, cy, showSelection, "ID: %s", activeTheme.AccentBold.Render(t.ID))
		detailsFprintf(detailsView, cx, cy, showSelection, "Title: %s", activeTheme.SuccessBold.Render(t.Title))
		switch t.Status {
		case "OPEN":
			detailsFprintf(detailsView, cx, cy, showSelection, "Status: %s", activeTheme.StatusOpenBold.Render("OPEN"))
		case "CLOSED":
			detailsFprintf(detailsView, cx, cy, showSelection, "Status: %s", activeTheme.StatusClosedBold.Render("CLOSED"))
		default:
			detailsFprintf(detailsView, cx, cy, showSelection, "Status: %s", activeTheme.StatusCustomBold.Render(t.Status))
		}
		detailsFprintf(detailsView, cx, cy, showSelection, "Priority: %s", activeTheme.Priority.Render(fmt.Sprint(t.Priority)))
		if t.DueDate != "" {
			dueStyle := activeTheme.WarningBold
			if cfg.DueColorEnabled {
				dueStyle = dueDateStyle(t.DueDateTime)
			}
			detailsFprintf(detailsView, cx, cy, showSelection, "Due Date: %s", dueStyle.Render(t.DueDate))
		}
		tagsStr := ""
		for _, tag := range t.Tags {
			tagsStr = fmt.Sprintf("%s%s ", tagsStr, activeTheme.TagLink.Render(tag))
		}
		detailsFprintf(detailsView, cx, cy, showSelection, "Tags: %s", strings.TrimSpace(tagsStr))
		detailsFprintf(detailsView, cx, cy, showSelection, "\nDescription:\n%s", t.Description)
	} else {
		writelnThemed(detailsView, activeTheme.Error.Render("No task selected."))
	}
	detailsWidth, detailsHeight := detailsView.Size()

	*cy = max(min(*cy, detailsView.LinesHeight()-2), 0)
	contentLines := detailsView.BufferLines()[0 : *cy+1]
	content := strings.Join(contentLines, "\n")
	linesCount := len(contentLines)
	visualLinesCount := utils.CalcVisualLines(content, detailsWidth-2)
	visualLineDifference := visualLinesCount - linesCount

	if *cy+visualLineDifference < oy+2 {
		oy = *cy + visualLineDifference - 2
	}
	if *cy+visualLineDifference > oy+detailsHeight-3 {
		oy = *cy + visualLineDifference - detailsHeight + 3
	}
	oy = max(oy, 0)

	detailsView.SetOrigin(0, oy)
	detailsView.SetCursor(*cx, *cy)

	// logs view
	logsView, err := g.View("logs")
	if err == nil {
		cx, cy := logsView.Cursor()
		if g.CurrentView() != logsView {
			cy = logsView.LinesHeight() - 2
		}
		oy = 0
		logsView.Clear()
		entries := logs.Entries()
		for _, e := range entries {
			timeStr := e.Time.Format("15:04:05")
			levelStyle := activeTheme.Muted
			switch e.Level {
			case logs.LevelInfo:
				levelStyle = activeTheme.Success
			case logs.LevelWarn:
				levelStyle = activeTheme.Warning
			case logs.LevelError:
				levelStyle = activeTheme.Error
			case logs.LevelGit:
				levelStyle = activeTheme.Accent
			}
			message := utils.AllANSIRegex.ReplaceAllString(e.Message, "")
			line := activeTheme.Accent.Render("["+timeStr+"]") + " " +
				levelStyle.Render("["+e.Level.String()+"]") + " " +
				activeTheme.Strong.Render(message)
			writelnThemed(logsView, line)
		}
		_, logsHeight := logsView.Size()
		cy = max(cy, logsHeight-3)
		if cy < oy+3 {
			oy = cy - 3
		}
		if cy > oy+logsHeight-3 {
			oy = cy - logsHeight + 3
		}
		if oy < 0 {
			oy = 0
		}
		logsView.SetOrigin(0, oy)
		logsView.SetCursor(cx, min(cy, logsView.LinesHeight()-2))
	}

	// status-bar view
	var (
		spaceKeyText string
		hKeyText     string
	)
	if g.CurrentView() == tasksView {
		if len(tasks) > 0 && selectedTask >= 0 && selectedTask < len(tasks) {
			switch tasks[selectedTask].Status {
			case "CLOSED":
				spaceKeyText = "| <space>: Open "
			case "OPEN":
				spaceKeyText = "| <space>: Close "
			}
		}
	} else if g.CurrentView() == detailsView {
		spaceKeyText = "| <space>: Follow Link "
	}
	if cfg.ShowClosed {
		hKeyText = "Hide"
	} else {
		hKeyText = "Show"
	}
	searchCount := fmt.Sprintf("Showing %d of %d", len(tasks), allTasksCount)
	if searchView, err := g.View("search"); err == nil {
		searchView.Title = fmt.Sprintf("/ %s", searchCount)
	}
	actionText, chips := buildActionBarText(cfg.UI.Mouse)
	statusText := fmt.Sprintf("%s | %s", searchCount, actionText)
	if spaceKeyText != "" {
		statusText += " | " + strings.TrimSuffix(strings.TrimPrefix(spaceKeyText, "| "), " ")
	}
	statusText += fmt.Sprintf(" | H: %s CLOSED", hKeyText)
	if lastDeletedID != "" {
		statusText += fmt.Sprintf(" | u: Undo delete %s", lastDeletedID)
	}
	styledStatus := statusBarStyled(statusText, gitStatusString(g))
	statusWidth, _ := statusBarView.Size()
	activeActionChips = actionChipsForStatus(styledStatus, actionText, chips, statusWidth)
	statusBarView.Clear()
	fmt.Fprint(statusBarView, styledStatus)

	// help view
	if !helpPopupState.Active {
		if helpView, err := g.View("help"); err == nil {
			if g.CurrentView() != helpView {
				g.DeleteView("help")
			}
			_, cy := helpView.Cursor()
			oy = 0
			_, helpHeight := helpView.Size()
			cy = max(cy, helpHeight-3)
			if cy < oy+3 {
				oy = cy - 3
			}
			if cy > oy+helpHeight-3 {
				oy = cy - helpHeight + 3
			}
			if oy < 0 {
				oy = 0
			}
			helpView.SetOrigin(0, oy)
			helpView.SetCursor(0, min(cy, helpView.LinesHeight()-2))
		}
	}

	// commitFiles view
	commitFilesView, err := g.View("commitFiles")
	if err == nil {
		commitFilesView.Highlight = g.CurrentView() == commitFilesView
		_, commitFilesHeight := commitFilesView.Size()

		_, cy := commitFilesView.Cursor()
		_, oy := commitFilesView.Origin()
		cy = max(min(cy, commitFilesView.LinesHeight()-2), 0)

		if cy < 2 && oy > 0 {
			oy--
			cy++
		}
		if cy > commitFilesHeight-3 {
			cy--
			oy++
		}
		if cy+oy > commitFilesView.LinesHeight()-2 {
			oy--
		}
		oy = max(oy, 0)

		commitFilesView.SetOrigin(0, oy)
		commitFilesView.SetCursor(0, cy)
	}

	return nil
}

func tasksDown(g *gocui.Gui, v *gocui.View) error {
	if selectedTask < len(tasks)-1 {
		setSelectedTask(selectedTask + 1)
	}
	return updateViews(g)
}

func tasksUp(g *gocui.Gui, v *gocui.View) error {
	if selectedTask > 0 {
		setSelectedTask(selectedTask - 1)
	}
	return updateViews(g)
}

func toggleShowClosed(g *gocui.Gui, v *gocui.View) error {
	cfg.ShowClosed = !cfg.ShowClosed
	return reloadTasks(g, v)
}

func clearSearchQuery(g *gocui.Gui, v *gocui.View) error {
	return clearSearch(g)
}

func showDetails(g *gocui.Gui, v *gocui.View) error {
	detailsView, err := g.SetCurrentView("details")
	if err != nil {
		return err
	}
	return detailsView.SetCursor(0, 0)
}

// Find the details that should be highlighted for copying to clipboard and hyperlinks.
// The details are the text that comes after the special ANSI escape codes in the line, or the whole line if there are no special ANSI escape codes.
//
//	Normal details are the text that comes after the bold ANSI escape code in the line
//	They are highlighted with a cyan background and black foreground.
//
//	The hyperlinks are the text that comes after the underlined ANSI escape code in the line.
//	The color of the hyperlinks determines what the hyperlink is.
//	  Blue hyperlinks are TASK(ID)s, yellow hyperlinks are tags.
//	  They are highlighted with a blue background.
func highlight(cx *int, line string) string {
	locs := activeTheme.Markers(line)
	for i, loc := range locs {
		if loc.Start >= *cx || i == len(locs)-1 {
			linePrefix := line[:loc.Start]
			linePrefixClean := utils.AllANSIRegex.ReplaceAllString(linePrefix, "")
			if len(linePrefixClean) < *cx && i != len(locs)-1 {
				continue
			}
			*cx = len(linePrefixClean)

			// From loc.End to the first reset after loc.End or the end of the line.
			detailEnd := strings.Index(line[loc.End:], theme.Reset())
			if detailEnd == -1 {
				detailEnd = len(line)
			} else {
				detailEnd += loc.End
			}

			var (
				highlightColor     string
				currentDetailType  detailType
				currentDetailValue = utils.AllANSIRegex.ReplaceAllString(line[loc.End:detailEnd], "")
			)
			switch loc.Kind {
			case theme.MarkerLink: // TASK(ID) or URL
				highlightColor = activeTheme.LinkHighlight.Prefix()
				if utils.TaskRegEx.MatchString(currentDetailValue) {
					currentDetailType = taskIDDetail
				} else if utils.URLRegEx.MatchString(currentDetailValue) {
					currentDetailType = urlDetail
				} else {
					panic(fmt.Sprintf("invalid hyperlink format: %s", currentDetailValue))
				}
			case theme.MarkerTag: // tag
				highlightColor = activeTheme.TagHighlight.Prefix()
				currentDetailType = tagDetail
			case theme.MarkerFile: // file path
				highlightColor = activeTheme.FileHighlight.Prefix()
				currentDetailType = filePathDetail
			default: // normal detail
				highlightColor = activeTheme.DetailHighlight.Prefix()
				currentDetailType = normalDetail
			}

			currentDetail = detail{
				type_:      currentDetailType,
				value:      currentDetailValue,
				detailLine: line,
			}

			line = linePrefix + highlightColor + line[loc.End:]
			break
		}
	}
	return line
}

// detailsFprintfLine is a helper function that prints a line to the details view, while
// also handling search query highlighting and selection highlighting.
func detailsFprintfLine(v *gocui.View, cx, cy *int, showSelection bool, format string, a ...any) {
	line := fmt.Sprintf(format, a...)
	y := v.LinesHeight() // Line numbers start at 1
	if y == 0 {
		y = 1
	}
	y -= 1 // Convert to 0-based index

	// Highlight TASK(ID) pattern and URLs with the palette's link style.
	line = utils.TaskRegEx.ReplaceAllStringFunc(line, func(match string) string {
		return activeTheme.Link.Render(match)
	})
	line = utils.URLRegEx.ReplaceAllStringFunc(line, func(match string) string {
		return activeTheme.Link.Render(match)
	})

	// Highlight relative file path patterns with the palette's file style.
	// These paths are relative to the current task's directory.
	line = utils.FilePathRegEx.ReplaceAllStringFunc(line, func(match string) string {
		return activeTheme.FileLink.Render(match)
	})

	if y == *cy && showSelection {
		originalLine := line
		line = highlight(cx, line)

		if line == originalLine {
			currentDetail = detail{
				type_:      normalDetail,
				value:      line,
				detailLine: line,
			}
			line += activeTheme.DetailHighlight.Render(" ")
		}
		currentDetail.value = strings.TrimSpace(utils.AllANSIRegex.ReplaceAllString(currentDetail.value, ""))
	}

	searchedFprintf(v, "%s\n", line)
}

func detailsFprintf(v *gocui.View, cx, cy *int, showSelection bool, format string, a ...any) {
	text := fmt.Sprintf(format, a...)
	lines := strings.SplitSeq(text, "\n")
	for line := range lines {
		detailsFprintfLine(v, cx, cy, showSelection, "%s", line)
	}
}

// Yank the currently selected detail to the clipboard
func copyDetail(g *gocui.Gui, v *gocui.View) error {
	if currentDetail.value != "" {
		clipboardWrite(currentDetail.value)
		logs.Append(logs.LevelInfo, "Copied to clipboard: %q", currentDetail.value)
	}
	return nil
}

// Move the cursor in the details view to the left, jumping over ANSI escape codes
// If the cursor is at the beginning of the line, move it to the tasks view
func detailsLeft(g *gocui.Gui, v *gocui.View) error {
	cx, cy := v.Cursor()
	// Find the first Bold ANSI escape code before cx and move the cursor to it
	locs := activeTheme.Markers(currentDetail.detailLine)
	for i := len(locs) - 1; i >= 0; i-- {
		cleanPrefix := utils.AllANSIRegex.ReplaceAllString(currentDetail.detailLine[:locs[i].Start], "")
		if len(cleanPrefix) < cx {
			return v.SetCursor(len(cleanPrefix)-1, cy)
		}
	}
	_, err := g.SetCurrentView("tasks")
	return err
}

// Move the cursor in the details view to the right, jumping over ANSI escape codes
func detailsRight(g *gocui.Gui, v *gocui.View) error {
	cx, cy := v.Cursor()
	// Find the first Bold ANSI escape code after cx and move the cursor to it
	locs := activeTheme.Markers(currentDetail.detailLine)
	for _, loc := range locs {
		cleanPrefix := utils.AllANSIRegex.ReplaceAllString(currentDetail.detailLine[:loc.Start], "")
		if loc.Start > cx {
			if len(cleanPrefix) <= cx {
				continue
			}
			return v.SetCursor(len(cleanPrefix)-1, cy)
		}
	}
	return nil
}

// Follow the hyperlink if the cursor is on a hyperlink, otherwise do nothing.
func followDetail(g *gocui.Gui, v *gocui.View) error {
	switch currentDetail.type_ {
	case normalDetail:
		return nil
	case taskIDDetail:
		taskID := utils.IDRegEx.FindString(currentDetail.value)
		for i, t := range tasks {
			if t.ID == taskID {
				setSelectedTask(i)
				return updateViews(g)
			}
		}
		t, err := task.Parse(taskID, filepath.Join(tigoRoot, taskID, "TASK.md"))
		if err != nil {
			return promptMessageBox(g, "Task Not Found", activeTheme.Error.Render("Task ")+activeTheme.Accent.Render(fmt.Sprintf("`%s`", taskID))+activeTheme.Error.Render(" was not found!"), "details", false)
		}
		tasks = append(tasks, t)
		setSelectedTask(len(tasks) - 1)
		return nil
	case tagDetail:
		tag := currentDetail.value
		searchQuery = searchQueryType{
			type_: tagQuery,
			value: tag,
		}
		lastSearchQuery = tag
		maxX, maxY := g.Size()
		searchView, err := g.SetView("search", 0, maxY-4, maxX/3-1, maxY-2, 0)
		if err != nil && err != gocui.ErrUnknownView {
			return err
		}
		applyPaletteToView(searchView)
		searchView.Title = "/"
		searchView.Wrap = true
		searchView.Clear()
		writeThemed(searchView, tag)
		searchView.SetCursor(len(tag), 0)
		g.SetCurrentView("tasks")
		if err := applyTaskFilters(); err != nil {
			return err
		}
		return updateViews(g)
	case filePathDetail:
		// The file path is relative to the current task's directory, so we need to get the current task's directory and join it with the file path.
		currentTask := tasks[selectedTask]
		taskDir := filepath.Join(tigoRoot, currentTask.ID)
		filePath := filepath.Join(taskDir, currentDetail.value)
		err := utils.OpenFile(filePath)
		if err == os.ErrNotExist {
			return promptMessageBox(g, "File Not Found", activeTheme.Error.Render("File ")+activeTheme.Accent.Render(fmt.Sprintf("`%s`", filePath))+activeTheme.Error.Render(" was not found!"), "details", false)
		}
		return err
	case urlDetail:
		return utils.OpenFile(currentDetail.value)
	}
	return fmt.Errorf("invalid detail type: %v", currentDetail.type_)
}

func openSelectedTaskDirectory(g *gocui.Gui, v *gocui.View) error {
	if len(tasks) == 0 {
		return nil
	}
	currentTask := tasks[selectedTask]
	taskDir := filepath.Join(tigoRoot, currentTask.ID)
	return utils.OpenFile(taskDir)
}

func openSelectedTaskFile(g *gocui.Gui, v *gocui.View) error {
	if len(tasks) == 0 {
		return nil
	}
	gocui.Suspend()
	defer gocui.Resume()

	currentTask := tasks[selectedTask]
	taskFile := filepath.Join(tigoRoot, currentTask.ID, "TASK.md")
	err := utils.OpenInEditor(taskFile, tigoRoot)
	if err != nil {
		return err
	}
	return reloadTasks(g, v)
}
