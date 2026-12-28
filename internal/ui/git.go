package ui

import (
	"fmt"
	"sort"
	"strings"
	"sync/atomic"
	"time"

	"github.com/MPCodeWriter21/Tigo/internal/gocui"

	"github.com/MPCodeWriter21/Tigo/pkg/git"
	"github.com/MPCodeWriter21/Tigo/pkg/logs"
	"github.com/MPCodeWriter21/Tigo/pkg/task"
	"github.com/MPCodeWriter21/Tigo/pkg/utils"
)

const (
	gitOpNone = iota
	gitOpPull
	gitOpPush
)

type commitFileItem struct {
	path     string
	status   string
	selected bool
}

var (
	gitRepo         = false
	gitDirty        = false
	gitAhead        = 0
	gitBehind       = 0
	gitOpInProgress atomic.Int64
	commitFiles     []commitFileItem
	gitSwitchBranch = git.SwitchBranch
	gitCommitAll    = git.CommitAll
	gitCommitFiles  = git.CommitFiles
)

type sessionChange struct {
	Action  string
	TaskID  string
	Title   string
	Details string
}

var sessionChanges []sessionChange

func trackChange(action, taskID, title, details string) {
	updateGitState()
	if action == "Open" {
		for i, c := range sessionChanges {
			if c.TaskID == taskID && c.Action == "Close" {
				// If the task was closed and is now reopened, remove the close action from sessionChanges
				sessionChanges = append(sessionChanges[:i], sessionChanges[i+1:]...)
				return
			}
		}
	}
	if action == "Close" {
		for i, c := range sessionChanges {
			if c.TaskID == taskID && c.Action == "Open" {
				// If the task was opened and is now closed, remove the open action from sessionChanges
				sessionChanges = append(sessionChanges[:i], sessionChanges[i+1:]...)
				return
			}
		}
	}
	if action == "Edit" {
		for i, c := range sessionChanges {
			if c.TaskID == taskID {
				if c.Action == "Create" {
					// If the task was created and is now edited in this session, update the title and details in sessionChanges
					sessionChanges[i].Title = title
					sessionChanges[i].Details = details
					return
				}
				if c.Action == "Edit" {
					// If the task was already edited in this session, update the title and details in sessionChanges
					sessionChanges[i].Title = title
					sessionChanges[i].Details = details
					return
				}
			}
		}
	}
	if action == "Undo Delete" {
		for i, c := range sessionChanges {
			if c.TaskID == taskID && c.Action == "Delete" {
				// Deleting then undoing is a net no-op for this session.
				sessionChanges = append(sessionChanges[:i], sessionChanges[i+1:]...)
				return
			}
		}
		// The task was deleted in an earlier session; record the restore.
		sessionChanges = append(sessionChanges, sessionChange{
			Action: "Restore", TaskID: taskID, Title: title, Details: details,
		})
		return
	}
	if action == "Delete" {
		foundCreate := false
		offset := 0
		for i, c := range sessionChanges {
			if c.TaskID == taskID {
				// If the task was already changed in this session, remove it from sessionChanges since it's now deleted
				sessionChanges = append(sessionChanges[:i-offset], sessionChanges[i+1-offset:]...)
				if c.Action == "Create" {
					foundCreate = true
				}
				offset++
			}
		}
		if foundCreate {
			// If the task was created and is now deleted, we can skip adding a delete action since the net effect is that the task was never created
			return
		}
	}
	sessionChanges = append(sessionChanges, sessionChange{
		Action:  action,
		TaskID:  taskID,
		Title:   title,
		Details: details,
	})
}

func clearSessionChanges() {
	sessionChanges = nil
}

func generateCommitMessage() (subject, body string) {
	n := len(sessionChanges)
	if n == 0 {
		return "tigo: ", ""
	}
	if n == 1 {
		c := sessionChanges[0]
		subject = fmt.Sprintf("tigo: %s task %s: %s", c.Action, c.TaskID, c.Title)
		body = ""
	} else {
		var (
			actionsCounter = make(map[string]int)
			bodyBuilder    strings.Builder
		)
		for _, c := range sessionChanges {
			actionsCounter[c.Action]++
			line := fmt.Sprintf("- %s task %s: %s", c.Action, c.TaskID, c.Title)
			if c.Details != "" {
				line += fmt.Sprintf(" (%s)", c.Details)
			}
			bodyBuilder.WriteString(line)
			bodyBuilder.WriteString("\n")
		}
		subject = "tigo: "
		for action, count := range actionsCounter {
			subject += fmt.Sprintf("%d %s, ", count, action)
		}
		subject = strings.TrimSuffix(subject, ", ")
		body = strings.TrimRight(bodyBuilder.String(), "\n")
	}
	return subject, body
}

func updateGitState() {
	gitRepo = git.IsGitRepo(tigoRoot)
	if gitRepo {
		dirty, err := git.IsDirty(tigoRoot)
		gitDirty = err == nil && dirty
		gitAhead, gitBehind = git.AheadBehind(tigoRoot)
	} else {
		gitDirty = false
		gitAhead = 0
		gitBehind = 0
	}
}

func gitStatusString(g *gocui.Gui) string {
	if !gitRepo {
		return ""
	}
	var sb strings.Builder

	switch op := gitOpInProgress.Load(); op {
	case gitOpPull, gitOpPush:
		action := "pull"
		if op == gitOpPush {
			action = "push"
		}
		spinner := []string{"|", "/", "-", "\\"}
		spinIndex := int(time.Now().UnixNano()/1e8) % len(spinner)
		sb.WriteString(activeTheme.Accent.Render(action + " " + spinner[spinIndex]))
		// Schedule a view update to refresh the spinner after a short delay
		go func() {
			time.Sleep(100 * time.Millisecond)
			g.Update(updateViews)
		}()
	default:
		if gitBehind > 0 || gitAhead > 0 {
			var parts strings.Builder
			if gitBehind > 0 {
				fmt.Fprintf(&parts, "\u2193%d", gitBehind)
			}
			if gitAhead > 0 {
				fmt.Fprintf(&parts, "\u2191%d", gitAhead)
			}
			sb.WriteString(activeTheme.Warning.Render(parts.String()))
		}
	}
	sb.WriteString(" ")

	if gitDirty {
		sb.WriteString(activeTheme.Warning.Render("\u25cf "))
	} else {
		sb.WriteString(activeTheme.Success.Render("\u25cf "))
	}
	_, branchName, err := git.ListLocalBranches(tigoRoot)
	if err == nil {
		sb.WriteString(activeTheme.Accent.Render(branchName))
	} else {
		sb.WriteString(activeTheme.Error.Render("<unknown>"))
	}
	return sb.String()
}

func promptCommit(g *gocui.Gui, v *gocui.View) error {
	if !gitRepo {
		return promptMessageBox(g, "Not a Git Repo", activeTheme.Error.Render("The current tigo directory is not in a git repository."), "", false)
	}
	updateGitState()
	if !gitDirty {
		return promptMessageBox(g, "Nothing to Commit", activeTheme.Warning.Render("No uncommitted changes and no session changes to commit."), "", false)
	}

	statusOut, _ := git.RunGitCommandQuiet(tigoRoot, "status", "--porcelain", ".")

	maxX, maxY := g.Size()
	width := max(maxX*2/3, 50)
	x0 := maxX/2 - width/2
	titleHeight := 3
	bodyHeight := 6
	totalHeight := titleHeight + bodyHeight
	y0 := maxY/2 - totalHeight/2

	fileListWidth := width * 3 / 10
	msgX0 := x0 + fileListWidth + 1
	msgWidth := width - fileListWidth - 1

	g.Cursor = true

	// Parse file list and initialize selection
	commitFiles = nil
	if statusOut != "" {
		for line := range strings.SplitSeq(statusOut, "\n") {
			filePath := strings.TrimPrefix(strings.TrimSpace(line[2:]), tigoRoot)
			statusChars := line[:2]
			commitFiles = append(commitFiles, commitFileItem{
				path:     filePath,
				status:   statusChars,
				selected: true,
			})
		}
	}

	// File list view
	if v, err := g.SetView("commitFiles", x0, y0, x0+fileListWidth, y0+totalHeight, 0); err != nil {
		if err != gocui.ErrUnknownView {
			return err
		}
		v.Title = "Files to Commit"
		v.Wrap = false
		applyPaletteToView(v)
		if len(commitFiles) > 0 {
			for _, item := range commitFiles {
				renderCommitFileLine(v, item)
			}
		} else {
			writelnThemed(v, activeTheme.Warning.Render("(empty)"))
		}
	}

	subject, body := generateCommitMessage()

	if v, err := g.SetView("commitSubject", msgX0, y0, msgX0+msgWidth, y0+titleHeight-1, 0); err != nil {
		if err != gocui.ErrUnknownView {
			return err
		}
		v.Title = "Commit Subject"
		v.Editable = true
		v.Editor = gocui.EditorFunc(oneLineEditor)
		v.Wrap = false
		applyPaletteToView(v)
		writeThemed(v, subject)
		v.SetCursor(len(subject), 0)

		if _, err := g.SetCurrentView("commitSubject"); err != nil {
			return err
		}
	}
	if v, err := g.SetView("commitBody", msgX0, y0+titleHeight, msgX0+msgWidth, y0+totalHeight, 0); err != nil {
		if err != gocui.ErrUnknownView {
			return err
		}
		v.Title = "Description (Press <tab> to focus)"
		v.Editable = true
		v.Wrap = true
		applyPaletteToView(v)
		writeThemed(v, body)
	}

	return nil
}

func renderCommitFileLine(v *gocui.View, item commitFileItem) {
	mark := " "
	if item.selected {
		mark = "x"
	}
	statusStyle := activeTheme.Body
	switch {
	case strings.HasPrefix(item.status, "?"):
		statusStyle = activeTheme.Accent
	case strings.HasPrefix(item.status, "M") || strings.HasSuffix(item.status, "M"):
		statusStyle = activeTheme.Warning
	case strings.HasPrefix(item.status, "A"):
		statusStyle = activeTheme.Success
	case strings.HasPrefix(item.status, "D") || strings.HasSuffix(item.status, "D"):
		statusStyle = activeTheme.Error
	case strings.HasPrefix(item.status, "R"):
		statusStyle = activeTheme.AccentBold
	default:
		statusStyle = activeTheme.Strong
	}
	line := activeTheme.Body.Render("[") + activeTheme.Strong.Render(mark) + activeTheme.Body.Render("] ") +
		statusStyle.Render(item.status) + activeTheme.Body.Render(" "+item.path)
	writelnThemed(v, line)
}

func toggleCommitFile(g *gocui.Gui, v *gocui.View) error {
	_, cy := v.Cursor()
	_, oy := v.Origin()
	index := cy + oy
	if index >= len(commitFiles) {
		return nil
	}
	commitFiles[index].selected = !commitFiles[index].selected
	v.Clear()
	for _, item := range commitFiles {
		renderCommitFileLine(v, item)
	}
	v.SetOrigin(0, oy)
	v.SetCursor(0, cy)
	return nil
}

func submitCommit(g *gocui.Gui, v *gocui.View) error {
	titleView, err := g.View("commitSubject")
	if err != nil {
		return err
	}
	bodyView, err := g.View("commitBody")
	if err != nil {
		return err
	}

	subject := strings.TrimSpace(titleView.Buffer())
	if subject == "" {
		subject = "WIP"
	}
	description := strings.TrimSpace(bodyView.Buffer())

	fullMsg := subject
	if description != "" {
		fullMsg += "\n\n" + description
	}

	var selectedPaths []string
	allSelected := true
	for _, item := range commitFiles {
		if item.selected {
			selectedPaths = append(selectedPaths, item.path)
		} else {
			allSelected = false
		}
	}

	if allSelected {
		gitCommitAll(tigoRoot, fullMsg)
	} else {
		gitCommitFiles(tigoRoot, fullMsg, selectedPaths)
	}

	clearSessionChanges()
	updateGitState()

	closeCommitDialog(g, v)
	return updateViews(g)
}

var (
	branches       []string
	currentBranch  string
	selectedBranch int
)

func promptSwitchBranch(g *gocui.Gui, v *gocui.View) error {
	if !gitRepo {
		return promptMessageBox(g, "Not a Git Repo", activeTheme.Error.Render("The current tigo directory is not in a git repository."), "", false)
	}

	var err error
	branches, currentBranch, err = git.ListLocalBranches(tigoRoot)
	if err != nil {
		return promptMessageBox(g, "Git Error", activeTheme.Error.Render("Failed to list branches:")+fmt.Sprintf("\n%s", err), "", false)
	}

	selectedBranch = 0
	for i, b := range branches {
		if b == currentBranch {
			selectedBranch = i
			break
		}
	}

	maxX, maxY := g.Size()
	width := max(maxX/2, 30)
	height := min(len(branches)+2, maxY/2)
	x0 := maxX/2 - width/2
	y0 := maxY/2 - height/2

	if v, err := g.SetView("branches", x0, y0, x0+width, y0+height, 0); err != nil {
		if err != gocui.ErrUnknownView {
			return err
		}
		v.Title = "Switch Branch"
		v.Highlight = true
		applyPaletteToView(v)
		renderBranches(v)
		v.SetCursor(0, selectedBranch)
	}
	_, err = g.SetCurrentView("branches")
	return err
}

func renderBranches(v *gocui.View) {
	v.Clear()
	for _, b := range branches {
		if b == currentBranch {
			writelnThemed(v, activeTheme.Success.Render("* "+b))
		} else {
			writelnThemed(v, activeTheme.Body.Render("  "+b))
		}
	}
}

func branchesDown(g *gocui.Gui, v *gocui.View) error {
	if selectedBranch < len(branches)-1 {
		selectedBranch++
		renderBranches(v)
		_, h := v.Size()
		_, oy := v.Origin()
		if selectedBranch-oy >= h-1 {
			v.SetOrigin(0, oy+1)
		}
		v.SetCursor(0, selectedBranch-oy)
	}
	return nil
}

func branchesUp(g *gocui.Gui, v *gocui.View) error {
	if selectedBranch > 0 {
		selectedBranch--
		renderBranches(v)
		_, oy := v.Origin()
		if selectedBranch < oy {
			v.SetOrigin(0, oy-1)
		}
		v.SetCursor(0, selectedBranch-oy)
	}
	return nil
}

func submitSwitchBranch(g *gocui.Gui, v *gocui.View) error {
	if selectedBranch < 0 || selectedBranch >= len(branches) {
		return nil
	}
	target := branches[selectedBranch]
	if target == currentBranch {
		g.DeleteView("branches")
		g.SetCurrentView("tasks")
		return promptMessageBox(g, "Already on Branch", activeTheme.Warning.Render("Already on branch ")+activeTheme.Accent.Render(target)+activeTheme.Warning.Render("."), "", false)
	}

	out, err := gitSwitchBranch(tigoRoot, target)
	logs.Append(logs.LevelGit, "Switched to branch %s:\n%s", target, out)
	if err != nil {
		g.DeleteView("branches")
		g.SetCurrentView("tasks")
		return promptMessageBox(g, "Switch Failed", activeTheme.Error.Render(fmt.Sprintf("Failed to switch to %s:", target))+fmt.Sprintf("\n%s\n\n%s", out, err), "", false)
	}
	updateGitState()

	g.DeleteView("branches")
	g.SetCurrentView("tasks")
	return reloadTasks(g, v)
}

func closeCommitDialog(g *gocui.Gui, v *gocui.View) error {
	g.Cursor = false
	commitFiles = nil
	for _, name := range []string{"commitFiles", "commitSubject", "commitBody"} {
		g.DeleteView(name)
	}
	_, err := g.SetCurrentView("tasks")
	return err
}

func showTaskBlame(g *gocui.Gui, v *gocui.View) error {
	if len(tasks) == 0 || selectedTask >= len(tasks) || selectedTask < 0 {
		return nil
	}
	t := tasks[selectedTask]

	times, names, err := git.BlameTask(tigoRoot, t.ID)
	if err != nil {
		return promptMessageBox(g, "Blame Error", activeTheme.Error.Render(err.Error()), "", false)
	}
	if len(names) == 0 {
		return promptMessageBox(g, "Blame Summary", activeTheme.Warning.Render("No blame data available (file may not be committed yet)."), "", false)
	}

	type authorStat struct {
		count    int
		lastTime time.Time
	}
	authors := make(map[string]*authorStat)
	for i, name := range names {
		s, ok := authors[name]
		if !ok {
			s = &authorStat{}
			authors[name] = s
		}
		s.count++
		if times[i].After(s.lastTime) {
			s.lastTime = times[i]
		}
	}

	var sorted []struct {
		name string
		stat *authorStat
	}
	for name, stat := range authors {
		sorted = append(sorted, struct {
			name string
			stat *authorStat
		}{name, stat})
	}
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].stat.count > sorted[j].stat.count
	})

	var sb strings.Builder
	fmt.Fprintf(&sb, "%s: %s\n", activeTheme.AccentBold.Render("Task"), t.ID)
	fmt.Fprintf(&sb, "%s: %d\n\n", activeTheme.AccentBold.Render("Lines"), len(names))
	fmt.Fprintf(&sb, "%s:\n", activeTheme.AccentBold.Render("Contributors"))
	for _, s := range sorted {
		fmt.Fprintf(&sb, "  %s: %d lines (%s)\n", activeTheme.Warning.Render(s.name), s.stat.count, s.stat.lastTime.Format("2006-01-02"))
	}

	return promptMessageBox(g, "Blame Summary", sb.String(), "", false)
}

func showLineBlame(g *gocui.Gui, v *gocui.View) error {
	if len(tasks) == 0 || selectedTask >= len(tasks) || selectedTask < 0 {
		return nil
	}
	t := tasks[selectedTask]
	_, cy := v.Cursor()

	lineText, err := v.Line(cy)
	if err != nil {
		return nil
	}

	times, names, err := git.BlameTask(tigoRoot, t.ID)
	if err != nil {
		return promptMessageBox(g, "Blame Error", activeTheme.Error.Render(err.Error()), "", false)
	}
	if len(names) == 0 {
		return nil
	}

	// Locate each metadata field in RawLines by prefix
	var titleIdx, statusIdx, priorityIdx, tagsIdx, dueIdx = -1, -1, -1, -1, -1
	for i, raw := range t.RawLines {
		switch {
		case task.TitleRegex.MatchString(raw):
			titleIdx = i
		case task.StatusRegex.MatchString(raw):
			statusIdx = i
		case task.PriorityRegex.MatchString(raw):
			priorityIdx = i
		case task.TagsRegex.MatchString(raw):
			tagsIdx = i
		case task.DueDateRegex.MatchString(raw):
			dueIdx = i
		}
	}

	// Build detail view cy -> RawLines index for the metadata section
	// cy=0: ID -> not a TASK.md line (sentinel -1)
	detailToRaw := []int{-1}
	detailToRaw = append(detailToRaw, titleIdx)    // cy=1: Title
	detailToRaw = append(detailToRaw, statusIdx)   // cy=2: Status
	detailToRaw = append(detailToRaw, priorityIdx) // cy=3: Priority
	if t.DueDate != "" {
		detailToRaw = append(detailToRaw, dueIdx) // cy=4: Due Date
	}
	detailToRaw = append(detailToRaw, tagsIdx) // cy=4 or 5: Tags
	detailToRaw = append(detailToRaw, -1)      // blank line (visual only)
	detailToRaw = append(detailToRaw, -1)      // "Description:" header (visual only)

	var taskLine int

	if cy < len(detailToRaw) {
		taskLine = detailToRaw[cy]
		if taskLine < 0 {
			return showTaskBlame(g, v)
		}
	} else {
		// Find first description line in RawLines (first non-empty, non-metadata line)
		descStart := len(t.RawLines)
		for i, raw := range t.RawLines {
			if strings.HasPrefix(raw, "# ") {
				continue
			}
			if strings.HasPrefix(raw, "- STATUS:") || strings.HasPrefix(raw, "- PRIORITY:") ||
				strings.HasPrefix(raw, "- TAGS:") || strings.HasPrefix(raw, "- DUE:") {
				continue
			}
			if strings.TrimSpace(raw) == "" {
				continue
			}
			descStart = i
			break
		}

		descLineIndex := cy - len(detailToRaw)
		taskLine = descStart + descLineIndex
		if taskLine >= len(t.RawLines) {
			return nil
		}
	}

	if taskLine < 0 || taskLine >= len(names) {
		return nil
	}

	author := names[taskLine]
	lastMod := times[taskLine].Format("2006-01-02 15:04:05")
	cleanLine := strings.TrimSpace(utils.AllANSIRegex.ReplaceAllString(lineText, ""))

	msg := fmt.Sprintf(
		"%s (TASK.md:%d)\n\n"+
			"%s: %s\n"+
			"%s:   %s\n\n"+
			"%s",
		activeTheme.AccentBold.Render(fmt.Sprintf("Line %d", cy)), taskLine+1,
		activeTheme.Warning.Render("Author"), author,
		activeTheme.Warning.Render("Date"), lastMod,
		activeTheme.Strong.Render(cleanLine))

	return promptMessageBox(g, "Line Blame", msg, "", false)
}

func gitFetch(g *gocui.Gui, _ *gocui.View) error {
	if !gitRepo {
		return nil
	}

	go func() {
		out, err := git.RunGitCommand(tigoRoot, "fetch")
		updateGitState()
		text := "Fetch "
		var level logs.Level
		if err != nil {
			text += fmt.Sprintf("failed: %v", err)
			level = logs.LevelWarn
		} else {
			text += "completed"
			level = logs.LevelGit
		}
		if out != "" {
			logs.Append(level, text+"\n%s", out)
		} else {
			logs.Append(level, text)
		}
	}()
	return nil
}

func gitPull(g *gocui.Gui, _ *gocui.View) error {
	if !gitRepo {
		return nil
	}
	if !gitOpInProgress.CompareAndSwap(gitOpNone, gitOpPull) {
		return promptMessageBox(g, "Git Operation",
			activeTheme.Warning.Render("A push or pull is already in progress."), "", false)
	}
	go func() {
		defer gitOpInProgress.Store(gitOpNone)
		out, err := git.RunGitCommand(tigoRoot, "pull", "--no-edit")
		updateGitState()
		if err != nil {
			logs.Append(logs.LevelError, "Pull failed: %v\n%s", err, out)
		} else {
			logs.Append(logs.LevelGit, "Pull completed successfully:\n%s", out)
		}
		reloadTasks(g, nil)
	}()
	return nil
}

func gitPush(g *gocui.Gui, _ *gocui.View) error {
	if !gitRepo {
		return nil
	}
	if !gitOpInProgress.CompareAndSwap(gitOpNone, gitOpPush) {
		return promptMessageBox(g, "Git Operation",
			activeTheme.Warning.Render("A push or pull is already in progress."), "", false)
	}
	go func() {
		defer gitOpInProgress.Store(gitOpNone)
		out, err := git.RunGitCommand(tigoRoot, "push")
		updateGitState()
		if err != nil {
			logs.Append(logs.LevelError, "Push failed: %v\n%s", err, out)
		} else {
			logs.Append(logs.LevelGit, "Push completed successfully:\n%s", out)
		}
	}()
	return nil
}
