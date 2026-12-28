package ui

import (
	"fmt"
	"strings"

	"github.com/awesome-gocui/gocui"

	"github.com/MPCodeWriter21/Tigo/internal/config"
	"github.com/MPCodeWriter21/Tigo/internal/keymap"
	"github.com/MPCodeWriter21/Tigo/pkg/logs"
	"github.com/MPCodeWriter21/Tigo/pkg/utils"
)

type keyHandler func(*gocui.Gui, *gocui.View) error

// keyHandlers maps each configurable screen and action to its implementation.
// Descriptions and default keys live in internal/keymap. It is populated in
// init to avoid an initialization cycle through reloadConfig.
var keyHandlers map[string]map[string]keyHandler

func init() {
	keyHandlers = map[string]map[string]keyHandler{
		"global": {
			"help": promptHelpKeybindings,
			"quit": quit,
		},
		"tasks": {
			"toggle_status":      toggleTaskStatus,
			"move_down":          tasksDown,
			"move_up":            tasksUp,
			"new_task":           promptCreateTask,
			"delete_task":        promptDeleteTask,
			"undo_delete":        undoDelete,
			"edit_task":          promptEditTask,
			"show_blame":         showTaskBlame,
			"sort":               promptSort,
			"first_task":         func(g *gocui.Gui, v *gocui.View) error { setSelectedTask(0); return updateViews(g) },
			"last_task":          func(g *gocui.Gui, v *gocui.View) error { setSelectedTask(len(tasks) - 1); return updateViews(g) },
			"copy_task":          copyLine,
			"toggle_show_closed": toggleShowClosed,
			"reload_tasks": func(g *gocui.Gui, v *gocui.View) error {
				logs.Append(logs.LevelInfo, "Reloading tasks from disk...")
				return reloadTasks(g, v)
			},
			"clear_search":    clearSearchQuery,
			"commit":          promptCommit,
			"git_fetch":       gitFetch,
			"git_pull":        gitPull,
			"git_push":        gitPush,
			"history_back":    goBackInHistory,
			"history_forward": goForwardInHistory,
			"switch_branch":   promptSwitchBranch,
			"search":          promptSearch,
			"settings":        promptSettings,
			"open_task_dir":   openSelectedTaskDirectory,
			"open_task_file":  openSelectedTaskFile,
			"show_tigo_dir":   showCurrentTigoDirectory,
			"focus_logs":      func(g *gocui.Gui, v *gocui.View) error { _, err := g.SetCurrentView("logs"); return err },
			"open_config":     openConfigFile,
			"reload_config":   reloadConfig,
			"focus_details":   showDetails,
		},
		"details": {
			"follow_detail":   followDetail,
			"move_down":       cursorDown,
			"move_up":         cursorUp,
			"move_left":       detailsLeft,
			"move_right":      detailsRight,
			"undo_delete":     undoDelete,
			"edit_task":       promptEditTask,
			"show_line_blame": showLineBlame,
			"first_line":      func(g *gocui.Gui, v *gocui.View) error { return v.SetCursor(0, 0) },
			"last_line": func(g *gocui.Gui, v *gocui.View) error {
				h := v.LinesHeight()
				return v.SetCursor(1, h-2)
			},
			"copy_detail":     copyDetail,
			"copy_line":       copyLine,
			"commit":          promptCommit,
			"git_fetch":       gitFetch,
			"git_pull":        gitPull,
			"git_push":        gitPush,
			"history_back":    goBackInHistory,
			"history_forward": goForwardInHistory,
			"switch_branch":   promptSwitchBranch,
			"search":          promptSearch,
			"settings":        promptSettings,
			"open_task_dir":   openSelectedTaskDirectory,
			"open_task_file":  openSelectedTaskFile,
			"show_tigo_dir":   showCurrentTigoDirectory,
			"focus_logs":      func(g *gocui.Gui, v *gocui.View) error { _, err := g.SetCurrentView("logs"); return err },
			"open_config":     openConfigFile,
			"reload_config":   reloadConfig,
			"focus_tasks":     setCurrentViewCallback("tasks"),
		},
		"logs": {
			"focus_tasks":   setCurrentViewCallback("tasks"),
			"focus_details": setCurrentViewCallback("details"),
			"scroll_down":   cursorDown,
			"scroll_up":     cursorUp,
			"scroll_top":    func(g *gocui.Gui, v *gocui.View) error { return v.SetCursor(0, 0) },
			"scroll_bottom": func(g *gocui.Gui, v *gocui.View) error {
				h := v.LinesHeight()
				return v.SetCursor(1, h-2)
			},
			"clear_logs": func(g *gocui.Gui, v *gocui.View) error {
				logs.Clear()
				return nil
			},
			"commit":        promptCommit,
			"git_fetch":     gitFetch,
			"git_pull":      gitPull,
			"git_push":      gitPush,
			"switch_branch": promptSwitchBranch,
			"settings":      promptSettings,
			"open_config":   openConfigFile,
			"reload_config": reloadConfig,
		},
		"help": {
			"scroll_down": cursorDown,
			"scroll_up":   cursorUp,
		},
		"deleteDialog": {
			"confirm_delete": submitDeleteTask,
			"cancel_delete":  deleteViewDefault,
		},
		"sort": {
			"sort_by_id":       func(g *gocui.Gui, v *gocui.View) error { v.SetCursor(0, 0); return submitSort(g, v) },
			"sort_by_priority": func(g *gocui.Gui, v *gocui.View) error { v.SetCursor(0, 1); return submitSort(g, v) },
			"sort_by_due":      func(g *gocui.Gui, v *gocui.View) error { v.SetCursor(0, 2); return submitSort(g, v) },
			"sort_by_title":    func(g *gocui.Gui, v *gocui.View) error { v.SetCursor(0, 3); return submitSort(g, v) },
			"move_down":        cursorDown,
			"move_up":          cursorUp,
			"apply_sort":       submitSort,
			"close_sort":       deleteViewDefault,
		},
		"search": {
			"close_search":    searchClose,
			"submit_search":   submitSearch,
			"previous_search": searchCursorUp,
		},
		"commitSubject": {
			"submit_commit":     submitCommit,
			"focus_commit_body": setCurrentViewCallback("commitBody"),
			"close_commit":      closeCommitDialog,
		},
		"commitBody": {
			"submit_commit": submitCommit,
			"focus_files":   setCurrentViewCallbackCursor("commitFiles", false),
			"close_commit":  closeCommitDialog,
		},
		"commitFiles": {
			"submit_commit": submitCommit,
			"toggle_file":   toggleCommitFile,
			"focus_subject": setCurrentViewCallbackCursor("commitSubject", true),
			"scroll_down":   cursorDown,
			"scroll_up":     cursorUp,
			"scroll_top":    func(g *gocui.Gui, v *gocui.View) error { return v.SetCursor(0, 0) },
			"scroll_bottom": func(g *gocui.Gui, v *gocui.View) error { h := v.LinesHeight(); return v.SetCursor(1, h-2) },
			"close_commit":  closeCommitDialog,
		},
		"branches": {
			"switch_branch":  submitSwitchBranch,
			"close_branches": deleteViewDefault,
			"move_down":      branchesDown,
			"move_up":        branchesUp,
			"first_branch": func(g *gocui.Gui, v *gocui.View) error {
				selectedBranch = 0
				renderBranches(v)
				v.SetOrigin(0, 0)
				return v.SetCursor(0, 0)
			},
			"last_branch": func(g *gocui.Gui, v *gocui.View) error {
				selectedBranch = len(branches) - 1
				renderBranches(v)
				_, h := v.Size()
				v.SetOrigin(0, max(0, selectedBranch-h+1))
				return v.SetCursor(0, min(selectedBranch, h-1))
			},
		},
	}
}

type pendingKeyBinding struct {
	view    string
	key     any
	mod     gocui.Modifier
	handler keyHandler
}

var (
	activeKeymap          = keymap.Default()
	appliedKeymapBindings []pendingKeyBinding
	keymapSummaryText     = "Press ? to view effective shortcuts"
)

// applyKeymap validates and builds the effective keymap, then swaps the bound
// gocui keybindings. On any error the previous keymap stays active.
func applyKeymap(g *gocui.Gui, conf *config.TigoConfig) error {
	var overrides map[string]map[string][]string
	if conf != nil {
		overrides = conf.Keys
	}
	effective, err := keymap.Build(overrides)
	if err != nil {
		return err
	}
	pending, err := buildKeymapBindings(effective)
	if err != nil {
		return err
	}

	for _, binding := range appliedKeymapBindings {
		_ = g.DeleteKeybinding(binding.view, binding.key, binding.mod)
	}
	for i, binding := range pending {
		if err := g.SetKeybinding(binding.view, binding.key, binding.mod, binding.handler); err != nil {
			for j := 0; j < i; j++ {
				_ = g.DeleteKeybinding(pending[j].view, pending[j].key, pending[j].mod)
			}
			for _, old := range appliedKeymapBindings {
				_ = g.SetKeybinding(old.view, old.key, old.mod, old.handler)
			}
			return fmt.Errorf("bind %v to view %q: %w", binding.key, binding.view, err)
		}
	}
	appliedKeymapBindings = pending
	activeKeymap = effective
	keymapSummaryText = fmt.Sprintf("%d task shortcuts (press ? for full list)", len(effective.Bindings("tasks"))+len(effective.Bindings("global")))
	return nil
}

// initKeybindings sets up all effective keybindings from the loaded config.
func initKeybindings(g *gocui.Gui) error {
	return applyKeymap(g, cfg)
}

func buildKeymapBindings(effective keymap.Map) ([]pendingKeyBinding, error) {
	var result []pendingKeyBinding
	for _, screen := range keymap.Screens() {
		view := screen
		if screen == "global" {
			view = ""
		}
		handlers := keyHandlers[screen]
		if handlers == nil {
			return nil, fmt.Errorf("keys.%s: no handlers registered", screen)
		}
		for _, binding := range effective.Bindings(screen) {
			handler := handlers[binding.Action]
			if handler == nil {
				return nil, fmt.Errorf("keys.%s.%s: no handler registered", screen, binding.Action)
			}
			for _, keyName := range binding.Defaults {
				key, mod, err := keyToGocui(keyName)
				if err != nil {
					return nil, fmt.Errorf("keys.%s.%s: %w", screen, binding.Action, err)
				}
				result = append(result, pendingKeyBinding{view: view, key: key, mod: mod, handler: handler})
			}
		}
	}
	return result, nil
}

var namedGocuiKeys = map[string]gocui.Key{
	"enter":     gocui.KeyEnter,
	"esc":       gocui.KeyEsc,
	"tab":       gocui.KeyTab,
	"backspace": gocui.KeyBackspace,
	"delete":    gocui.KeyDelete,
	"insert":    gocui.KeyInsert,
	"home":      gocui.KeyHome,
	"end":       gocui.KeyEnd,
	"pgup":      gocui.KeyPgup,
	"pgdown":    gocui.KeyPgdn,
	"up":        gocui.KeyArrowUp,
	"down":      gocui.KeyArrowDown,
	"left":      gocui.KeyArrowLeft,
	"right":     gocui.KeyArrowRight,
	"f1":        gocui.KeyF1,
	"f2":        gocui.KeyF2,
	"f3":        gocui.KeyF3,
	"f4":        gocui.KeyF4,
	"f5":        gocui.KeyF5,
	"f6":        gocui.KeyF6,
	"f7":        gocui.KeyF7,
	"f8":        gocui.KeyF8,
	"f9":        gocui.KeyF9,
	"f10":       gocui.KeyF10,
	"f11":       gocui.KeyF11,
	"f12":       gocui.KeyF12,
}

// keyToGocui converts a normalized key name into a gocui key and modifier.
func keyToGocui(name string) (any, gocui.Modifier, error) {
	key := name
	mod := gocui.ModNone
	switch {
	case strings.HasPrefix(key, "alt+"):
		mod = gocui.ModAlt
		key = strings.TrimPrefix(key, "alt+")
	case strings.HasPrefix(key, "shift+"):
		mod = gocui.ModShift
		key = strings.TrimPrefix(key, "shift+")
	case strings.HasPrefix(key, "ctrl+"):
		rest := strings.TrimPrefix(key, "ctrl+")
		if len(rest) == 1 && rest[0] >= 'a' && rest[0] <= 'z' {
			return gocui.KeyCtrlA + gocui.Key(rest[0]-'a'), gocui.ModNone, nil
		}
		return nil, gocui.ModNone, fmt.Errorf("unsupported ctrl key %q", name)
	}
	if key == " " {
		return gocui.KeySpace, mod, nil
	}
	if named, ok := namedGocuiKeys[key]; ok {
		return named, mod, nil
	}
	runes := []rune(key)
	if len(runes) == 1 {
		return runes[0], mod, nil
	}
	return nil, gocui.ModNone, fmt.Errorf("unsupported key %q", name)
}

type helpEntry struct {
	keys        []string
	description string
}

// helpEntriesFor returns effective bindings for the active view plus the
// global bindings.
func helpEntriesFor(view string, effective keymap.Map) []helpEntry {
	var entries []helpEntry
	if view != "" && view != "global" {
		for _, binding := range effective.Bindings(view) {
			entries = append(entries, helpEntry{keys: binding.Defaults, description: binding.Description})
		}
	}
	for _, binding := range effective.Bindings("global") {
		entries = append(entries, helpEntry{keys: binding.Defaults, description: binding.Description})
	}
	return entries
}

func displayKeyName(normalized string) string {
	switch {
	case strings.HasPrefix(normalized, "ctrl+"):
		return "<" + normalized + ">"
	case strings.HasPrefix(normalized, "alt+"):
		return "Alt+" + displayBaseKey(strings.TrimPrefix(normalized, "alt+"))
	case strings.HasPrefix(normalized, "shift+"):
		return "Shift+" + displayBaseKey(strings.TrimPrefix(normalized, "shift+"))
	default:
		return displayBaseKey(normalized)
	}
}

func displayBaseKey(key string) string {
	switch key {
	case " ":
		return "<space>"
	case "up":
		return "↑"
	case "down":
		return "↓"
	case "left":
		return "←"
	case "right":
		return "→"
	case "tab":
		return "<tab>"
	case "esc":
		return "<esc>"
	case "enter":
		return "<enter>"
	case "backspace":
		return "<backspace>"
	case "delete":
		return "<delete>"
	case "insert":
		return "<insert>"
	case "home":
		return "<home>"
	case "end":
		return "<end>"
	case "pgup":
		return "<pgup>"
	case "pgdown":
		return "<pgdown>"
	default:
		if strings.HasPrefix(key, "f") && len(key) > 1 {
			return "<" + key + ">"
		}
		return key
	}
}

type helpColumn struct {
	textLen     int
	keysText    string
	description string
}

// buildHelpMessage renders the aligned help table for entries.
func buildHelpMessage(entries []helpEntry) (string, []helpColumn) {
	columns := make([]helpColumn, 0, len(entries))
	for _, entry := range entries {
		keyStrs := make([]string, 0, len(entry.keys))
		for _, key := range entry.keys {
			keyStrs = append(keyStrs, activeTheme.HelpKey.Render(displayKeyName(key)))
		}
		text := strings.Join(keyStrs, ", ")
		columns = append(columns, helpColumn{
			textLen:     utils.TextLen(text),
			keysText:    text,
			description: entry.description,
		})
	}

	maxKeysWidth := len("Keybindings") - 2
	for _, column := range columns {
		maxKeysWidth = max(column.textLen, maxKeysWidth)
	}

	var message strings.Builder
	header := fmt.Sprintf("%-*s    %s", maxKeysWidth, "Keybindings", "Description")
	fmt.Fprintf(&message, "%s\n\n", activeTheme.Title.Render(header))
	for _, column := range columns {
		spaces := strings.Repeat(" ", maxKeysWidth-column.textLen)
		fmt.Fprintf(&message, "  %s%s  %s\n", column.keysText, spaces, activeTheme.Body.Render(column.description))
	}
	return message.String(), columns
}

type helpPopupStateType struct {
	Active         bool
	OriginView     string
	OriginalCursor bool
	OriginValid    bool
	OriginCX       int
	OriginCY       int
	OriginOX       int
	OriginOY       int
}

var helpPopupState helpPopupStateType

func helpPopupActive(g *gocui.Gui) bool {
	if g == nil || !helpPopupState.Active {
		return false
	}
	_, err := g.View("help")
	return err == nil
}

func helpCloseLine() string {
	return activeTheme.HelpKey.Render("[Close]") + "  " + activeTheme.Body.Render("Close help (Esc/Enter)")
}

func closeHelpPopup(g *gocui.Gui) error {
	state := helpPopupState
	if !state.Active {
		return nil
	}
	helpPopupState = helpPopupStateType{}
	_ = g.DeleteKeybinding("help", gocui.KeyEnter, gocui.ModNone)
	_ = g.DeleteKeybinding("help", gocui.KeyEsc, gocui.ModNone)
	_ = g.DeleteKeybinding("help", gocui.MouseLeft, gocui.ModNone)
	if err := g.DeleteView("help"); err != nil && err != gocui.ErrUnknownView {
		return err
	}
	origin := state.OriginView
	if origin == "" {
		origin = "tasks"
	}
	if _, err := g.View(origin); err != nil {
		origin = "tasks"
		state.OriginValid = false
	}
	g.Cursor = state.OriginalCursor
	if _, err := g.SetCurrentView(origin); err != nil {
		if _, fallbackErr := g.SetCurrentView("tasks"); fallbackErr != nil {
			return fallbackErr
		}
		state.OriginValid = false
	}
	if err := updateViews(g); err != nil {
		return err
	}
	if state.OriginValid {
		if ov, err := g.View(origin); err == nil {
			_ = ov.SetOrigin(state.OriginOX, state.OriginOY)
			_ = ov.SetCursor(state.OriginCX, state.OriginCY)
		}
	}
	return nil
}

func mouseHelpLeft(g *gocui.Gui, v *gocui.View) error {
	if !mouseEnabled() || v == nil || !helpPopupActive(g) {
		return nil
	}
	cellX, cellY := clickCell(g, v)
	pos := mapViewCellToBuffer(v, cellX, cellY)
	lines := v.BufferLines()
	if pos.line < 0 || pos.line >= len(lines) {
		return nil
	}
	line := stripANSI(lines[pos.line])
	span, ok := spanAfterToken(line, "[Close]", "")
	if !ok {
		return nil
	}
	runes := []rune(line)
	col := clampInt(pos.col, 0, len(runes))
	displayCol := displayWidth(string(runes[:col]))
	if span.contains(displayCol) {
		return closeHelpPopup(g)
	}
	return nil
}

// promptHelpKeybindings shows a message box with the effective keybindings and
// their descriptions, filtered to the current view plus global shortcuts.
func promptHelpKeybindings(g *gocui.Gui, v *gocui.View) error {
	origin := v
	if origin == nil {
		origin = g.CurrentView()
	}
	originName := "tasks"
	if origin != nil && origin.Name() != "" {
		originName = origin.Name()
	}
	state := helpPopupStateType{
		Active:         true,
		OriginView:     originName,
		OriginalCursor: g.Cursor,
	}
	if ov, err := g.View(originName); err == nil {
		state.OriginCX, state.OriginCY = ov.Cursor()
		state.OriginOX, state.OriginOY = ov.Origin()
		state.OriginValid = true
	}
	helpPopupState = state

	entries := helpEntriesFor(originName, activeKeymap)
	rendered, keyDescriptions := buildHelpMessage(entries)
	closeLine := ""
	if mouseEnabled() {
		closeLine = helpCloseLine()
	}

	message := strings.Builder{}
	if closeLine != "" {
		message.WriteString(closeLine)
		message.WriteString("\n\n")
	}
	message.WriteString(rendered)

	maxX, maxY := g.Size()
	width := 0
	for line := range strings.SplitSeq(message.String(), "\n") {
		width = max(width, utils.TextLen(line)+4)
	}
	if width > maxX {
		width = maxX - 1
		message.Reset()
		if closeLine != "" {
			message.WriteString(closeLine)
			message.WriteString("\n\n")
		}
		for _, kd := range keyDescriptions {
			paddingLength := (width - kd.textLen - 2) / 2
			padding := strings.Repeat(" ", paddingLength)
			fmt.Fprintf(&message, "%s%s%s\n", padding, kd.keysText, padding)
			paddingLength = (width - utils.TextLen(kd.description) - 2) / 2
			padding = strings.Repeat(" ", paddingLength)
			desc := activeTheme.Body.Render(fmt.Sprintf("%s%s", padding, kd.description))
			fmt.Fprintf(&message, "%s%-*s\n", desc, width-utils.TextLen(desc)-1, " ")
		}
	}
	height := 1
	for range strings.SplitSeq(message.String(), "\n") {
		height++
	}
	if height > maxY {
		height = maxY - 1
	}
	if width < 4 {
		width = 4
	}
	if height < 3 {
		height = 3
	}

	x0 := maxX/2 - width/2
	y0 := maxY/2 - height/2
	hv, err := g.SetView("help", x0, y0, x0+width, y0+height, 0)
	if err != nil && err != gocui.ErrUnknownView {
		return err
	}
	if err == gocui.ErrUnknownView {
		applyPaletteToView(hv)
		hv.Title = "Help / Keybindings"
		hv.Editable = false
		writeThemed(hv, message.String())
	}
	g.Cursor = false
	_ = g.DeleteKeybinding("help", gocui.KeyEnter, gocui.ModNone)
	_ = g.DeleteKeybinding("help", gocui.KeyEsc, gocui.ModNone)
	_ = g.DeleteKeybinding("help", gocui.MouseLeft, gocui.ModNone)
	if err := g.SetKeybinding("help", gocui.KeyEnter, gocui.ModNone, func(g *gocui.Gui, _ *gocui.View) error {
		return closeHelpPopup(g)
	}); err != nil {
		return err
	}
	if err := g.SetKeybinding("help", gocui.KeyEsc, gocui.ModNone, func(g *gocui.Gui, _ *gocui.View) error {
		return closeHelpPopup(g)
	}); err != nil {
		return err
	}
	if err := g.SetKeybinding("help", gocui.MouseLeft, gocui.ModNone, mouseHelpLeft); err != nil {
		return err
	}
	_, err = g.SetCurrentView("help")
	return err
}
