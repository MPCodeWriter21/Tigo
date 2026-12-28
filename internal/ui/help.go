package ui

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/MPCodeWriter21/Tigo/internal/config"
	"github.com/MPCodeWriter21/Tigo/internal/gocui"
	"github.com/MPCodeWriter21/Tigo/internal/keymap"
	"github.com/MPCodeWriter21/Tigo/pkg/logs"
)

type helpPopupStateType struct {
	Active         bool
	Mode           string // "help" or "palette"
	G              *gocui.Gui
	OriginView     string
	OriginalCursor bool
	OriginValid    bool
	OriginCX       int
	OriginCY       int
	OriginOX       int
	OriginOY       int
	ActiveTab      string
	Query          string
	Selected       int
	HoverEntry     int
	ScrollTop      int
}

type helpTabDef struct {
	ID            string
	Label         string
	Screens       []string
	IncludeGlobal bool
}

var helpTabs = []helpTabDef{
	{ID: "global", Label: "Global", Screens: []string{"global"}},
	{ID: "tasks", Label: "Tasks", Screens: []string{"tasks"}, IncludeGlobal: true},
	{ID: "details", Label: "Details", Screens: []string{"details"}, IncludeGlobal: true},
	{ID: "logs", Label: "Logs", Screens: []string{"logs"}, IncludeGlobal: true},
	{ID: "help", Label: "Help", Screens: []string{"help"}, IncludeGlobal: true},
	{ID: "delete", Label: "Delete", Screens: []string{"deleteDialog"}, IncludeGlobal: true},
	{ID: "sort", Label: "Sort", Screens: []string{"sort"}, IncludeGlobal: true},
	{ID: "search", Label: "Search", Screens: []string{"search"}, IncludeGlobal: true},
	{ID: "commit", Label: "Commit", Screens: []string{"commitSubject", "commitBody", "commitFiles"}, IncludeGlobal: true},
	{ID: "branches", Label: "Branches", Screens: []string{"branches"}, IncludeGlobal: true},
}

type helpItem struct {
	Screen      string
	Section     string
	KeysPlain   string
	KeysStyled  string
	Description string
	Action      string
	Disabled    bool
}

type helpRowKind int

const (
	helpRowHeader helpRowKind = iota
	helpRowEntry
	helpRowContinuation
	helpRowMessage
)

type helpVisualRow struct {
	Kind  helpRowKind
	Entry int
	Text  string
	Plain string
}

type helpTabHit struct {
	Start int
	End   int
	ID    string
}

var (
	helpPopupState   helpPopupStateType
	helpFiltered     []helpItem
	helpVisualRows   []helpVisualRow
	helpEntryStarts  []int
	helpTabHits      []helpTabHit
	helpCloseHit     hitSpan
	helpHasCloseChip bool
	helpBodyRows     int
	helpInnerWidth   int
	helpLastClickAt  time.Time
	helpLastClickIdx int
)

func helpPopupActive(g *gocui.Gui) bool {
	if g == nil || !helpPopupState.Active || helpPopupState.G != g {
		return false
	}
	_, err := g.View("help")
	return err == nil
}

func isHelpViewName(name string) bool {
	switch name {
	case "help", "helpFrame", "helpHeader", "helpFooter":
		return true
	}
	return false
}

func helpScreenTitle(screen string) string {
	switch screen {
	case "tasks":
		return "Tasks"
	case "details":
		return "Details"
	case "logs":
		return "Logs"
	case "help":
		return "Help"
	case "deleteDialog":
		return "Delete Dialog"
	case "sort":
		return "Sort Menu"
	case "search":
		return "Search Prompt"
	case "commitSubject":
		return "Commit Subject"
	case "commitBody":
		return "Commit Body"
	case "commitFiles":
		return "Commit Files"
	case "branches":
		return "Branch Switcher"
	case "global":
		return "Global"
	default:
		return screen
	}
}

func helpTabByID(id string) helpTabDef {
	for _, tab := range helpTabs {
		if tab.ID == id {
			return tab
		}
	}
	return helpTabs[0]
}

func helpTabForOrigin(origin string) string {
	for _, tab := range helpTabs {
		for _, screen := range tab.Screens {
			if screen == origin {
				return tab.ID
			}
		}
	}
	return "global"
}

type helpScreenGroup struct {
	screen string
	title  string
}

func helpScreenTargetView(screen string) (view string, requiresOpen bool, ok bool) {
	switch screen {
	case "tasks":
		return "tasks", false, true
	case "details":
		return "details", false, true
	case "logs":
		return "logs", false, true
	case "global":
		return "", false, true
	case "help":
		return "", false, true
	case "deleteDialog":
		return "deleteDialog", true, true
	case "sort":
		return "sort", true, true
	case "search":
		return "search", true, true
	case "commitSubject", "commitBody", "commitFiles":
		return screen, true, true
	case "branches":
		return "branches", true, true
	}
	return "", false, false
}

func helpEntryUnavailable(g *gocui.Gui, screen string) bool {
	view, _, ok := helpScreenTargetView(screen)
	if !ok {
		return true
	}
	if screen == "global" || screen == "help" {
		return false
	}
	if g == nil || view == "" {
		return true
	}
	_, err := g.View(view)
	return err != nil
}

func helpGroupsForTab(tabID string) []helpScreenGroup {
	tab := helpTabByID(tabID)
	var groups []helpScreenGroup
	for _, screen := range tab.Screens {
		groups = append(groups, helpScreenGroup{screen: screen, title: helpScreenTitle(screen)})
	}
	if tab.IncludeGlobal && !strings.EqualFold(tab.ID, "global") {
		groups = append(groups, helpScreenGroup{screen: "global", title: "Global"})
	}
	return groups
}

type paletteCommandDef struct {
	Screen        string
	Action        string
	Label         string
	RequiresTask  bool
	RequiresGit   bool
	RequiresTrash bool
}

var paletteCommands = []paletteCommandDef{
	{Screen: "tasks", Action: "new_task", Label: "New task"},
	{Screen: "tasks", Action: "edit_task", Label: "Edit selected task", RequiresTask: true},
	{Screen: "tasks", Action: "toggle_status", Label: "Toggle task status", RequiresTask: true},
	{Screen: "tasks", Action: "delete_task", Label: "Delete selected task", RequiresTask: true},
	{Screen: "tasks", Action: "undo_delete", Label: "Undo delete", RequiresTrash: true},
	{Screen: "tasks", Action: "sort", Label: "Sort tasks"},
	{Screen: "tasks", Action: "search", Label: "Search tasks"},
	{Screen: "tasks", Action: "toggle_show_closed", Label: "Toggle closed tasks"},
	{Screen: "tasks", Action: "reload_tasks", Label: "Reload tasks"},
	{Screen: "tasks", Action: "settings", Label: "Open settings"},
	{Screen: "tasks", Action: "open_config", Label: "Open config file"},
	{Screen: "tasks", Action: "reload_config", Label: "Reload config"},
	{Screen: "tasks", Action: "commit", Label: "Commit changes", RequiresGit: true},
	{Screen: "tasks", Action: "switch_branch", Label: "Switch branch", RequiresGit: true},
	{Screen: "global", Action: "help", Label: "Show help"},
	{Screen: "global", Action: "quit", Label: "Quit Tigo"},
}

func paletteCommandAvailable(def paletteCommandDef) bool {
	if def.RequiresTask && (len(tasks) == 0 || selectedTask < 0 || selectedTask >= len(tasks)) {
		return false
	}
	if def.RequiresGit && !gitRepo {
		return false
	}
	if def.RequiresTrash && !hasTrash() {
		return false
	}
	return true
}

func buildPaletteItems() []helpItem {
	items := make([]helpItem, 0, len(paletteCommands))
	for _, def := range paletteCommands {
		if !paletteCommandAvailable(def) {
			continue
		}
		var binding keymap.Binding
		found := false
		for _, b := range activeKeymap.Bindings(def.Screen) {
			if b.Action == def.Action {
				binding = b
				found = true
				break
			}
		}
		if !found || len(binding.Defaults) == 0 {
			continue
		}
		plainKeys := make([]string, 0, len(binding.Defaults))
		styledKeys := make([]string, 0, len(binding.Defaults))
		for _, key := range binding.Defaults {
			display := displayKeyName(key)
			plainKeys = append(plainKeys, display)
			styledKeys = append(styledKeys, activeTheme.HelpKey.Render(display))
		}
		items = append(items, helpItem{
			Screen:      def.Screen,
			Section:     "",
			KeysPlain:   strings.Join(plainKeys, ", "),
			KeysStyled:  strings.Join(styledKeys, ", "),
			Description: def.Label,
			Action:      def.Action,
		})
	}
	currentTheme := cfg.Theme
	for _, themeName := range settingsThemeOptionList(currentTheme) {
		label := "Theme: " + themeName
		if strings.EqualFold(themeName, currentTheme) {
			label += " (current)"
		}
		items = append(items, helpItem{
			Screen:      "palette",
			Description: label,
			Action:      "theme:" + themeName,
		})
	}
	if cfg.UI.Mouse {
		items = append(items, helpItem{Screen: "palette", Description: "Disable mouse support", Action: "toggle_mouse"})
	} else {
		items = append(items, helpItem{Screen: "palette", Description: "Enable mouse support", Action: "toggle_mouse"})
	}
	if cfg.UI.Watch {
		items = append(items, helpItem{Screen: "palette", Description: "Disable task watcher", Action: "toggle_watcher"})
	} else {
		items = append(items, helpItem{Screen: "palette", Description: "Enable task watcher", Action: "toggle_watcher"})
	}
	return items
}

func buildHelpEntries(popupG *gocui.Gui, groups []helpScreenGroup) []helpItem {
	entries := make([]helpItem, 0, 64)
	for _, group := range groups {
		bindings := activeKeymap.Bindings(group.screen)
		for _, binding := range bindings {
			if len(binding.Defaults) == 0 {
				continue
			}
			plainKeys := make([]string, 0, len(binding.Defaults))
			styledKeys := make([]string, 0, len(binding.Defaults))
			for _, key := range binding.Defaults {
				display := displayKeyName(key)
				plainKeys = append(plainKeys, display)
				styledKeys = append(styledKeys, activeTheme.HelpKey.Render(display))
			}
			entries = append(entries, helpItem{
				Screen:      group.screen,
				Section:     group.title,
				KeysPlain:   strings.Join(plainKeys, ", "),
				KeysStyled:  strings.Join(styledKeys, ", "),
				Description: binding.Description,
				Action:      binding.Action,
				Disabled:    helpEntryUnavailable(popupG, group.screen),
			})
		}
	}
	return entries
}

func filterHelpEntries(entries []helpItem, query string) []helpItem {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return append([]helpItem(nil), entries...)
	}
	out := make([]helpItem, 0, len(entries))
	for _, entry := range entries {
		haystack := strings.ToLower(strings.Join([]string{
			entry.Section, entry.KeysPlain, entry.Description, entry.Action,
		}, " "))
		if strings.Contains(haystack, q) {
			out = append(out, entry)
		}
	}
	return out
}

func splitRunesByDisplayWidth(text string, width int) []string {
	if width < 1 {
		width = 1
	}
	if text == "" {
		return []string{""}
	}
	var chunks []string
	var b strings.Builder
	used := 0
	for _, r := range text {
		rw := runeWidth(r)
		if used > 0 && used+rw > width {
			chunks = append(chunks, b.String())
			b.Reset()
			used = 0
		}
		b.WriteRune(r)
		used += rw
	}
	if b.Len() > 0 || len(chunks) == 0 {
		chunks = append(chunks, b.String())
	}
	return chunks
}

func wrapHelpText(text string, width int) []string {
	if width < 1 {
		width = 1
	}
	words := strings.Fields(text)
	if len(words) == 0 {
		return []string{""}
	}
	var lines []string
	current := ""
	currentWidth := 0
	flush := func() {
		if current != "" {
			lines = append(lines, current)
			current = ""
			currentWidth = 0
		}
	}
	for _, word := range words {
		wordWidth := displayWidth(word)
		if wordWidth > width {
			flush()
			chunks := splitRunesByDisplayWidth(word, width)
			for i, chunk := range chunks {
				if i < len(chunks)-1 {
					lines = append(lines, chunk)
				} else {
					current = chunk
					currentWidth = displayWidth(chunk)
				}
			}
			continue
		}
		if currentWidth > 0 && currentWidth+1+wordWidth > width {
			flush()
		}
		if currentWidth == 0 {
			current = word
			currentWidth = wordWidth
		} else {
			current += " " + word
			currentWidth += 1 + wordWidth
		}
	}
	flush()
	if len(lines) == 0 {
		return []string{""}
	}
	return lines
}

func helpEntryPrefix(entryIdx int) (plain string, styled string, selected bool, hovered bool) {
	selected = entryIdx >= 0 && entryIdx == helpPopupState.Selected
	hovered = entryIdx >= 0 && entryIdx == helpPopupState.HoverEntry && !selected
	switch {
	case selected:
		return "> ", activeTheme.Selected.Render("> "), true, false
	case hovered:
		return "~ ", activeTheme.SelectedAccent.Render("~ "), false, true
	default:
		return "  ", "  ", false, false
	}
}

func buildHelpVisualRows(entries []helpItem, width int) ([]helpVisualRow, []int) {
	if width < 8 {
		width = 8
	}
	rows := make([]helpVisualRow, 0, len(entries)+8)
	starts := make([]int, len(entries))
	if len(entries) == 0 {
		msg := "No matching shortcuts"
		if strings.TrimSpace(helpPopupState.Query) != "" {
			msg += fmt.Sprintf(" for %q", strings.TrimSpace(helpPopupState.Query))
		}
		rows = append(rows, helpVisualRow{Kind: helpRowMessage, Entry: -1, Text: activeTheme.Error.Render(msg), Plain: msg})
		return rows, starts
	}

	// Column width across all entries so keys align.
	keysWidth := 0
	for _, entry := range entries {
		keysWidth = max(keysWidth, displayWidth(entry.KeysPlain))
	}
	stacked := width < 30
	keyCol := 0
	descWidth := width - 4
	if !stacked {
		keyCol = min(keysWidth, max(8, width/3))
		if keyCol > width-12 {
			keyCol = max(4, width-12)
		}
		descWidth = width - 2 - keyCol - 2
		if descWidth < 4 {
			descWidth = 4
		}
	}

	lastSection := ""
	for i, entry := range entries {
		if entry.Section != lastSection {
			lastSection = entry.Section
			label := "▾ " + entry.Section
			rows = append(rows, helpVisualRow{
				Kind:  helpRowHeader,
				Entry: -1,
				Text:  activeTheme.Title.Render(label),
				Plain: label,
			})
		}
		starts[i] = len(rows)
		prefixPlain, prefixStyled, selected, hovered := helpEntryPrefix(i)
		displayDesc := entry.Description
		if entry.Disabled {
			displayDesc += " (unavailable)"
		}
		descLines := wrapHelpText(displayDesc, descWidth)
		firstDesc := ""
		if len(descLines) > 0 {
			firstDesc = descLines[0]
		}
		keyWidth := displayWidth(entry.KeysPlain)
		var firstPlain, firstStyled string
		if stacked {
			firstPlain = prefixPlain + entry.KeysPlain
			if selected || hovered {
				style := activeTheme.Selected
				if hovered {
					style = activeTheme.SelectedAccent
				}
				firstStyled = style.Render(prefixPlain + entry.KeysPlain)
			} else if entry.Disabled {
				firstStyled = prefixStyled + activeTheme.Muted.Render(entry.KeysPlain)
			} else {
				firstStyled = prefixStyled + entry.KeysStyled
			}
			if firstDesc != "" {
				rows = append(rows, helpVisualRow{Kind: helpRowEntry, Entry: i, Text: firstStyled, Plain: firstPlain})
				for _, dl := range descLines {
					plain := "    " + dl
					styled := activeTheme.Body.Render(plain)
					if selected {
						styled = activeTheme.Selected.Render(plain)
					} else if entry.Disabled {
						styled = activeTheme.Muted.Render(plain)
					}
					rows = append(rows, helpVisualRow{Kind: helpRowContinuation, Entry: i, Text: styled, Plain: plain})
				}
				continue
			}
			rows = append(rows, helpVisualRow{Kind: helpRowEntry, Entry: i, Text: firstStyled, Plain: firstPlain})
			continue
		}
		pad := max(0, keyCol-keyWidth)
		firstPlain = prefixPlain + entry.KeysPlain + strings.Repeat(" ", pad) + "  " + firstDesc
		if selected || hovered {
			style := activeTheme.Selected
			if hovered {
				style = activeTheme.SelectedAccent
			}
			firstStyled = style.Render(firstPlain)
		} else if entry.Disabled {
			firstStyled = prefixStyled + activeTheme.Muted.Render(entry.KeysPlain+strings.Repeat(" ", pad)+"  "+firstDesc)
		} else {
			firstStyled = prefixStyled + entry.KeysStyled + strings.Repeat(" ", pad) + "  " + activeTheme.Body.Render(firstDesc)
		}
		rows = append(rows, helpVisualRow{Kind: helpRowEntry, Entry: i, Text: firstStyled, Plain: firstPlain})
		indent := "  " + strings.Repeat(" ", keyCol) + "  "
		for _, dl := range descLines[1:] {
			plain := indent + dl
			styled := activeTheme.Body.Render(plain)
			if selected {
				styled = activeTheme.Selected.Render(plain)
			} else if entry.Disabled {
				styled = activeTheme.Muted.Render(plain)
			}
			rows = append(rows, helpVisualRow{Kind: helpRowContinuation, Entry: i, Text: styled, Plain: plain})
		}
	}
	return rows, starts
}

func buildHelpTabLine(width int) (string, []helpTabHit) {
	activeIdx := 0
	for i, tab := range helpTabs {
		if tab.ID == helpPopupState.ActiveTab {
			activeIdx = i
			break
		}
	}
	labelFor := func(idx int) string {
		if idx == activeIdx {
			return "[" + helpTabs[idx].Label + "]"
		}
		return helpTabs[idx].Label
	}
	startIdx, endIdx := activeIdx, activeIdx
	used := displayWidth(labelFor(activeIdx))
	for {
		changed := false
		if startIdx > 0 {
			add := displayWidth(labelFor(startIdx - 1))
			if used+1+add <= width {
				startIdx--
				used += 1 + add
				changed = true
			}
		}
		if endIdx+1 < len(helpTabs) {
			add := displayWidth(labelFor(endIdx + 1))
			if used+1+add <= width {
				endIdx++
				used += 1 + add
				changed = true
			}
		}
		if !changed {
			break
		}
	}
	var styled strings.Builder
	hits := make([]helpTabHit, 0, endIdx-startIdx+1)
	cursor := 0
	for idx := startIdx; idx <= endIdx; idx++ {
		if idx > startIdx {
			styled.WriteString(activeTheme.Separator.Render(" "))
			cursor++
		}
		label := labelFor(idx)
		if idx == activeIdx {
			styled.WriteString(activeTheme.TabActive.Render(label))
		} else {
			styled.WriteString(activeTheme.TabIdle.Render(label))
		}
		w := displayWidth(label)
		hits = append(hits, helpTabHit{Start: cursor, End: cursor + w, ID: helpTabs[idx].ID})
		cursor += w
	}
	return styled.String(), hits
}

func buildHelpSearchLine(matchCount int) string {
	query := helpPopupState.Query
	if query == "" {
		return activeTheme.HelpKey.Render("Search: ") + activeTheme.Muted.Render("type to filter")
	}
	suffix := fmt.Sprintf("  (%d match", matchCount)
	if matchCount != 1 {
		suffix += "es"
	}
	suffix += ")"
	return activeTheme.HelpKey.Render("Search: ") + activeTheme.Body.Render(query) + activeTheme.Muted.Render(suffix)
}

func buildHelpFooterLine(width, selected, total int) string {
	closePlain := ""
	closeStyled := ""
	if mouseEnabled() {
		closePlain = "[Close]"
		closeStyled = activeTheme.HelpKey.Render(closePlain)
		helpHasCloseChip = true
		helpCloseHit = hitSpan{Start: 0, End: displayWidth(closePlain)}
	} else {
		helpHasCloseChip = false
		helpCloseHit = hitSpan{}
	}
	leftPlain := closePlain
	leftStyled := closeStyled
	if closePlain != "" {
		leftPlain += "  Close help (Esc)"
		leftStyled += "  " + activeTheme.Muted.Render("Close help (Esc)")
	} else {
		leftPlain = "Esc: close"
		leftStyled = activeTheme.Muted.Render(leftPlain)
	}
	hintsPlain := "Tab: views  Type: filter  Enter: run  PgUp/PgDn: page"
	if helpPopupState.Mode == "palette" {
		hintsPlain = "Type: filter  Enter/dbl-click: run  PgUp/PgDn: page"
	}
	scrollPlain := "0/0"
	if total > 0 && selected >= 0 {
		scrollPlain = fmt.Sprintf("Row %d/%d", selected+1, total)
	}
	withHints := leftPlain + "  " + hintsPlain
	if displayWidth(withHints)+2+displayWidth(scrollPlain) <= width {
		pad := width - displayWidth(withHints) - displayWidth(scrollPlain)
		return leftStyled + "  " + activeTheme.Muted.Render(hintsPlain) +
			strings.Repeat(" ", max(0, pad)) + activeTheme.Muted.Render(scrollPlain)
	}
	if displayWidth(leftPlain)+2+displayWidth(scrollPlain) <= width {
		pad := width - displayWidth(leftPlain) - displayWidth(scrollPlain)
		return leftStyled + strings.Repeat(" ", max(0, pad)) + activeTheme.Muted.Render(scrollPlain)
	}
	if displayWidth(leftPlain)+1+displayWidth(scrollPlain) <= width {
		pad := width - displayWidth(leftPlain) - displayWidth(scrollPlain)
		return leftStyled + strings.Repeat(" ", max(0, pad)) + activeTheme.Muted.Render(scrollPlain)
	}
	return leftStyled
}

func buildPaletteVisualRows(entries []helpItem, width int) ([]helpVisualRow, []int) {
	if width < 8 {
		width = 8
	}
	rows := make([]helpVisualRow, 0, len(entries)+1)
	starts := make([]int, len(entries))
	if len(entries) == 0 {
		msg := "No matching commands"
		if strings.TrimSpace(helpPopupState.Query) != "" {
			msg += fmt.Sprintf(" for %q", strings.TrimSpace(helpPopupState.Query))
		}
		rows = append(rows, helpVisualRow{Kind: helpRowMessage, Entry: -1, Text: activeTheme.Muted.Render(msg), Plain: msg})
		return rows, starts
	}
	maxKeys := 0
	for _, entry := range entries {
		if displayWidth(entry.KeysPlain) <= width/2 {
			maxKeys = max(maxKeys, displayWidth(entry.KeysPlain))
		}
	}
	for i, entry := range entries {
		starts[i] = len(rows)
		prefixPlain, prefixStyled, selected, hovered := helpEntryPrefix(i)
		label := entry.Description
		keyWidth := displayWidth(entry.KeysPlain)
		showKeys := keyWidth > 0 && keyWidth <= width/2 && displayWidth(label)+2+maxKeys+3 <= width
		labelWidth := width - 2
		if showKeys {
			labelWidth = width - 2 - maxKeys - 2
		}
		if labelWidth < 1 {
			labelWidth = 1
		}
		if displayWidth(label) > labelWidth {
			chunks := splitRunesByDisplayWidth(label, labelWidth)
			label = chunks[0]
			if len(chunks) > 1 && displayWidth(label) > 1 {
				labelRunes := []rune(label)
				label = string(labelRunes[:len(labelRunes)-1]) + "…"
			}
		}
		var plain, styled string
		if showKeys {
			pad := max(1, width-2-displayWidth(label)-keyWidth)
			plain = prefixPlain + label + strings.Repeat(" ", pad) + entry.KeysPlain
			if selected || hovered {
				style := activeTheme.Selected
				if hovered {
					style = activeTheme.SelectedAccent
				}
				styled = style.Render(plain)
			} else {
				styled = prefixStyled + activeTheme.Body.Render(label) +
					strings.Repeat(" ", pad) + activeTheme.HelpKey.Render(entry.KeysPlain)
			}
		} else {
			plain = prefixPlain + label
			if selected || hovered {
				style := activeTheme.Selected
				if hovered {
					style = activeTheme.SelectedAccent
				}
				styled = style.Render(plain)
			} else {
				styled = prefixStyled + activeTheme.Body.Render(label)
			}
		}
		rows = append(rows, helpVisualRow{Kind: helpRowEntry, Entry: i, Text: styled, Plain: plain})
	}
	return rows, starts
}

func buildPaletteQueryLine() string {
	if helpPopupState.Query == "" {
		return activeTheme.HelpKey.Render(": ") + activeTheme.Muted.Render("type to filter commands")
	}
	return activeTheme.HelpKey.Render(": ") + activeTheme.Body.Render(helpPopupState.Query)
}

func helpEntryRowForVisual(row int) int {
	if row < 0 || row >= len(helpVisualRows) {
		return -1
	}
	return helpVisualRows[row].Entry
}

func renderHelp(g *gocui.Gui) error {
	body, err := g.View("help")
	if err != nil {
		return err
	}
	header, err := g.View("helpHeader")
	if err != nil {
		return err
	}
	footer, _ := g.View("helpFooter")
	width, bodyRows := body.Size()
	if width < 1 {
		width = 1
	}
	if bodyRows < 1 {
		bodyRows = 1
	}
	helpInnerWidth = width
	helpBodyRows = bodyRows

	var allEntries []helpItem
	var rows []helpVisualRow
	var starts []int
	if helpPopupState.Mode == "palette" {
		allEntries = buildPaletteItems()
	} else {
		allEntries = buildHelpEntries(g, helpGroupsForTab(helpPopupState.ActiveTab))
	}
	entries := filterHelpEntries(allEntries, helpPopupState.Query)
	helpFiltered = entries
	if len(entries) == 0 {
		helpPopupState.Selected = -1
		helpPopupState.HoverEntry = -1
		helpPopupState.ScrollTop = 0
	} else {
		if helpPopupState.Selected < 0 {
			helpPopupState.Selected = 0
		}
		if helpPopupState.Selected >= len(entries) {
			helpPopupState.Selected = len(entries) - 1
		}
		if helpPopupState.HoverEntry >= len(entries) {
			helpPopupState.HoverEntry = -1
		}
	}
	if helpPopupState.Mode == "palette" {
		rows, starts = buildPaletteVisualRows(entries, width)
	} else {
		rows, starts = buildHelpVisualRows(entries, width)
	}
	helpVisualRows = rows
	helpEntryStarts = starts

	selectedRow := 0
	if len(entries) > 0 && helpPopupState.Selected >= 0 {
		selectedRow = starts[helpPopupState.Selected]
		if selectedRow < helpPopupState.ScrollTop {
			helpPopupState.ScrollTop = selectedRow
		}
		if selectedRow >= helpPopupState.ScrollTop+bodyRows {
			helpPopupState.ScrollTop = selectedRow - bodyRows + 1
		}
	}
	maxScroll := max(0, len(rows)-bodyRows)
	helpPopupState.ScrollTop = clampInt(helpPopupState.ScrollTop, 0, maxScroll)

	body.Clear()
	for _, row := range rows {
		writelnThemed(body, row.Text)
	}
	_ = body.SetOrigin(0, helpPopupState.ScrollTop)
	cursorY := 0
	if len(entries) > 0 {
		cursorY = clampInt(selectedRow-helpPopupState.ScrollTop, 0, max(0, bodyRows-1))
	}
	_ = body.SetCursor(0, cursorY)

	header.Clear()
	if helpPopupState.Mode == "palette" {
		writelnThemed(header, buildPaletteQueryLine())
		helpTabHits = nil
	} else {
		tabStyled, hits := buildHelpTabLine(width)
		helpTabHits = hits
		writelnThemed(header, tabStyled)
		writelnThemed(header, buildHelpSearchLine(len(entries)))
	}
	_ = header.SetOrigin(0, 0)
	_ = header.SetCursor(0, 0)

	if helpPopupState.Mode == "palette" {
		helpHasCloseChip = false
		helpCloseHit = hitSpan{}
	} else if footer != nil {
		footer.Clear()
		writeThemed(footer, buildHelpFooterLine(width, helpPopupState.Selected, len(entries)))
		_ = footer.SetOrigin(0, 0)
		_ = footer.SetCursor(0, 0)
	}
	return nil
}

func layoutPalettePopup(g *gocui.Gui) error {
	maxX, maxY := g.Size()
	available := 0
	for _, def := range paletteCommands {
		if paletteCommandAvailable(def) {
			available++
		}
	}
	bodyRows := min(max(1, available), 9)
	if maxY > 6 {
		bodyRows = min(bodyRows, max(1, maxY-4))
	}
	width := maxX * 6 / 10
	if width > 64 {
		width = 64
	}
	if width > maxX-4 {
		width = maxX - 4
	}
	if width < 24 {
		width = maxX
	}
	if width < 10 {
		width = 10
	}
	height := bodyRows + 2
	if height > maxY-2 {
		height = maxY - 2
	}
	if height < 4 {
		height = maxY
	}
	if height < 4 {
		height = 4
	}
	x0 := (maxX - width) / 2
	if x0 < 0 {
		x0 = 0
	}
	y0 := (maxY - height) / 2
	if y0 < 0 {
		y0 = 0
	}
	x1 := x0 + width
	y1 := y0 + height
	if x1 > maxX {
		x1 = maxX
	}
	if y1 > maxY {
		y1 = maxY
	}
	frame, err := g.SetView("helpFrame", x0, y0, x1, y1, 0)
	if err != nil && err != gocui.ErrUnknownView {
		return err
	}
	applyPaletteToView(frame)
	frame.Title = " Command Palette "
	frame.Frame = true
	frame.Wrap = false
	frame.Editable = false
	frame.Highlight = false
	headerView, err := g.SetView("helpHeader", x0, y0, x1, y0+2, 0)
	if err != nil && err != gocui.ErrUnknownView {
		return err
	}
	applyPaletteToView(headerView)
	headerView.Frame = false
	headerView.Wrap = false
	headerView.Editable = false
	headerView.Highlight = false
	body, err := g.SetView("help", x0, y0+1, x1, y1, 0)
	if err != nil && err != gocui.ErrUnknownView {
		return err
	}
	applyPaletteToView(body)
	body.Frame = false
	body.Wrap = false
	body.Highlight = false
	body.Editable = true
	body.Editor = gocui.EditorFunc(helpEditor)
	body.Title = ""
	_ = g.DeleteView("helpFooter")
	return renderHelp(g)
}

func layoutHelpPopup(g *gocui.Gui) error {
	if helpPopupState.Mode == "palette" {
		return layoutPalettePopup(g)
	}
	maxX, maxY := g.Size()
	width := maxX * 9 / 10
	if width > maxX-2 {
		width = maxX - 2
	}
	if width < 20 {
		width = maxX
	}
	if width < 10 {
		width = 10
	}
	height := maxY * 9 / 10
	if height > maxY-2 {
		height = maxY - 2
	}
	if height < 6 {
		height = maxY
	}
	if height < 4 {
		height = 4
	}
	x0 := (maxX - width) / 2
	if x0 < 0 {
		x0 = 0
	}
	y0 := (maxY - height) / 2
	if y0 < 0 {
		y0 = 0
	}
	x1 := x0 + width
	y1 := y0 + height
	if x1 > maxX {
		x1 = maxX
	}
	if y1 > maxY {
		y1 = maxY
	}

	frame, err := g.SetView("helpFrame", x0, y0, x1, y1, 0)
	if err != nil && err != gocui.ErrUnknownView {
		return err
	}
	applyPaletteToView(frame)
	title := " Help / Keybindings "
	if helpPopupState.Mode == "palette" {
		title = " Command Palette "
	}
	frame.Title = title
	frame.Frame = true
	frame.Wrap = false
	frame.Editable = false
	frame.Highlight = false

	bodyRows := max(1, (y1-y0-1)-3)
	headerView, err := g.SetView("helpHeader", x0, y0, x1, y0+3, 0)
	if err != nil && err != gocui.ErrUnknownView {
		return err
	}
	applyPaletteToView(headerView)
	headerView.Frame = false
	headerView.Wrap = false
	headerView.Editable = false
	headerView.Highlight = false

	body, err := g.SetView("help", x0, y0+2, x1, y0+2+bodyRows+1, 0)
	if err != nil && err != gocui.ErrUnknownView {
		return err
	}
	applyPaletteToView(body)
	body.Frame = false
	body.Wrap = false
	body.Highlight = false
	body.Editable = true
	body.Editor = gocui.EditorFunc(helpEditor)
	body.Title = ""

	footerView, err := g.SetView("helpFooter", x0, y1-2, x1, y1, 0)
	if err != nil && err != gocui.ErrUnknownView {
		return err
	}
	applyPaletteToView(footerView)
	footerView.Frame = false
	footerView.Wrap = false
	footerView.Editable = false
	footerView.Highlight = false

	return renderHelp(g)
}

func closeHelpPopup(g *gocui.Gui) error {
	state := helpPopupState
	if !state.Active {
		return nil
	}
	helpPopupState = helpPopupStateType{}
	helpFiltered = nil
	helpVisualRows = nil
	helpEntryStarts = nil
	helpTabHits = nil
	helpHasCloseChip = false
	helpCloseHit = hitSpan{}
	helpLastClickAt = time.Time{}
	helpLastClickIdx = 0
	for _, view := range []string{"help", "helpHeader", "helpFooter", "helpFrame"} {
		g.DeleteKeybindings(view)
		_ = g.DeleteView(view)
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

func helpEditor(v *gocui.View, key gocui.Key, ch rune, mod gocui.Modifier) {
	g := helpPopupState.G
	if g == nil || !helpPopupActive(g) {
		return
	}
	if ch != 0 && mod == 0 {
		_ = helpAppendQuery(g, ch)
		return
	}
	if key == gocui.KeySpace {
		_ = helpAppendQuery(g, ' ')
		return
	}
}

func helpAppendQuery(g *gocui.Gui, ch rune) error {
	helpPopupState.Query += string(ch)
	helpPopupState.Selected = 0
	helpPopupState.ScrollTop = 0
	helpPopupState.HoverEntry = -1
	return renderHelp(g)
}

func helpBackspace(g *gocui.Gui, _ *gocui.View) error {
	runes := []rune(helpPopupState.Query)
	if len(runes) > 0 {
		helpPopupState.Query = string(runes[:len(runes)-1])
		helpPopupState.Selected = 0
		helpPopupState.ScrollTop = 0
		helpPopupState.HoverEntry = -1
		return renderHelp(g)
	}
	return nil
}

func helpClearQuery(g *gocui.Gui, _ *gocui.View) error {
	if helpPopupState.Query == "" {
		return nil
	}
	helpPopupState.Query = ""
	helpPopupState.Selected = 0
	helpPopupState.ScrollTop = 0
	helpPopupState.HoverEntry = -1
	return renderHelp(g)
}

func helpHandleEsc(g *gocui.Gui, _ *gocui.View) error {
	if helpPopupState.Query != "" {
		return helpClearQuery(g, nil)
	}
	return closeHelpPopup(g)
}

func helpSwitchTab(g *gocui.Gui, tabID string) error {
	if helpPopupState.Mode == "palette" {
		return nil
	}
	if helpTabByID(tabID).ID != tabID {
		return nil
	}
	helpPopupState.ActiveTab = tabID
	helpPopupState.Query = ""
	helpPopupState.Selected = 0
	helpPopupState.ScrollTop = 0
	helpPopupState.HoverEntry = -1
	return renderHelp(g)
}

func helpCycleTab(g *gocui.Gui, delta int) error {
	if helpPopupState.Mode == "palette" || len(helpTabs) == 0 {
		return nil
	}
	idx := 0
	for i, tab := range helpTabs {
		if tab.ID == helpPopupState.ActiveTab {
			idx = i
			break
		}
	}
	idx = (idx + delta + len(helpTabs)) % len(helpTabs)
	return helpSwitchTab(g, helpTabs[idx].ID)
}

func helpNextTab(g *gocui.Gui, _ *gocui.View) error { return helpCycleTab(g, 1) }
func helpPrevTab(g *gocui.Gui, _ *gocui.View) error { return helpCycleTab(g, -1) }

func helpMoveSelection(g *gocui.Gui, delta int) error {
	if len(helpFiltered) == 0 {
		return nil
	}
	if helpPopupState.Selected < 0 {
		helpPopupState.Selected = 0
	} else {
		helpPopupState.Selected += delta
		if helpPopupState.Selected < 0 {
			helpPopupState.Selected = 0
		}
		if helpPopupState.Selected >= len(helpFiltered) {
			helpPopupState.Selected = len(helpFiltered) - 1
		}
	}
	helpPopupState.HoverEntry = -1
	return renderHelp(g)
}

func helpMovePage(g *gocui.Gui, dir int) error {
	if len(helpFiltered) == 0 || len(helpEntryStarts) == 0 {
		return nil
	}
	rows := max(1, helpBodyRows-1)
	currentRow := helpEntryStarts[clampInt(helpPopupState.Selected, 0, len(helpEntryStarts)-1)]
	targetRow := currentRow + dir*rows
	target := helpPopupState.Selected
	if dir > 0 {
		target = len(helpFiltered) - 1
		for i, start := range helpEntryStarts {
			if start > targetRow {
				break
			}
			target = i
		}
		if target <= helpPopupState.Selected && helpPopupState.Selected < len(helpFiltered)-1 {
			target = helpPopupState.Selected + 1
		}
	} else {
		target = 0
		for i := len(helpEntryStarts) - 1; i >= 0; i-- {
			if helpEntryStarts[i] < targetRow {
				target = i
				break
			}
		}
		if target >= helpPopupState.Selected && helpPopupState.Selected > 0 {
			target = helpPopupState.Selected - 1
		}
	}
	helpPopupState.Selected = clampInt(target, 0, len(helpFiltered)-1)
	helpPopupState.HoverEntry = -1
	return renderHelp(g)
}

func helpMoveHome(g *gocui.Gui, _ *gocui.View) error {
	if len(helpFiltered) == 0 {
		return nil
	}
	helpPopupState.Selected = 0
	helpPopupState.ScrollTop = 0
	helpPopupState.HoverEntry = -1
	return renderHelp(g)
}

func helpMoveEnd(g *gocui.Gui, _ *gocui.View) error {
	if len(helpFiltered) == 0 {
		return nil
	}
	helpPopupState.Selected = len(helpFiltered) - 1
	helpPopupState.HoverEntry = -1
	return renderHelp(g)
}

func helpWheel(g *gocui.Gui, delta int) error {
	if delta == 0 {
		return nil
	}
	return helpMoveSelection(g, delta)
}

func helpExecuteSelected(g *gocui.Gui) error {
	if helpPopupState.Selected < 0 || helpPopupState.Selected >= len(helpFiltered) {
		return nil
	}
	entry := helpFiltered[helpPopupState.Selected]
	if entry.Disabled {
		return nil
	}
	if entry.Screen == "help" {
		switch entry.Action {
		case "scroll_down":
			return helpMoveSelection(g, 1)
		case "scroll_up":
			return helpMoveSelection(g, -1)
		}
		return nil
	}
	if err := closeHelpPopup(g); err != nil {
		return err
	}
	return executeHelpAction(g, entry)
}

func executeHelpAction(g *gocui.Gui, entry helpItem) error {
	if entry.Screen == "palette" {
		return executePaletteCommand(g, entry.Action)
	}
	handler := keyHandlers[entry.Screen][entry.Action]
	if handler == nil {
		return nil
	}
	if entry.Screen == "global" {
		origin := g.CurrentView()
		if origin == nil {
			origin, _ = g.View("tasks")
		}
		return handler(g, origin)
	}
	target, _, ok := helpScreenTargetView(entry.Screen)
	if !ok || target == "" {
		return nil
	}
	targetView, err := g.View(target)
	if err != nil {
		return nil
	}
	if _, err := g.SetCurrentView(target); err != nil {
		return err
	}
	return handler(g, targetView)
}

func applyPaletteConfig(g *gocui.Gui, next *config.TigoConfig, message string) error {
	if err := applySettingsConfig(g, next); err != nil {
		return err
	}
	if err := config.SaveLocalConfig(tigoRoot, next); err != nil {
		logs.Append(logs.LevelError, "Failed to save settings: %v", err)
		return promptMessageBox(g, "Settings Save Failed",
			activeTheme.Error.Render("Failed to save local config:")+fmt.Sprintf("\n%v", err), "", false)
	}
	logs.Append(logs.LevelInfo, "%s", message)
	return nil
}

func executePaletteCommand(g *gocui.Gui, action string) error {
	if cfg == nil {
		return nil
	}
	next := cfg.Clone()
	switch {
	case action == "toggle_mouse":
		value := strconv.FormatBool(!cfg.UI.Mouse)
		if err := config.SetSetting(next, "ui.mouse", value); err != nil {
			return err
		}
		return applyPaletteConfig(g, next, "ui.mouse = "+value)
	case action == "toggle_watcher":
		value := strconv.FormatBool(!cfg.UI.Watch)
		if err := config.SetSetting(next, "ui.watch", value); err != nil {
			return err
		}
		return applyPaletteConfig(g, next, "ui.watch = "+value)
	case strings.HasPrefix(action, "theme:"):
		name := strings.TrimPrefix(action, "theme:")
		if err := config.SetSetting(next, "theme", name); err != nil {
			return err
		}
		return applyPaletteConfig(g, next, "theme = "+name)
	}
	return nil
}

func promptCommandPalette(g *gocui.Gui, v *gocui.View) error {
	return openHelpPopup(g, v, "palette")
}

func promptHelpKeybindings(g *gocui.Gui, v *gocui.View) error {
	return openHelpPopup(g, v, "help")
}

func openHelpPopup(g *gocui.Gui, v *gocui.View, mode string) error {
	if helpPopupState.Active {
		_ = closeHelpPopup(g)
	}
	origin := v
	if origin == nil {
		origin = g.CurrentView()
	}
	originName := "tasks"
	if origin != nil && origin.Name() != "" {
		originName = origin.Name()
	}
	activeTab := helpTabForOrigin(originName)
	if mode == "palette" {
		activeTab = "global"
	}
	state := helpPopupStateType{
		Active:         true,
		Mode:           mode,
		G:              g,
		OriginView:     originName,
		OriginalCursor: g.Cursor,
		ActiveTab:      activeTab,
		Selected:       0,
		HoverEntry:     -1,
	}
	if ov, err := g.View(originName); err == nil {
		state.OriginCX, state.OriginCY = ov.Cursor()
		state.OriginOX, state.OriginOY = ov.Origin()
		state.OriginValid = true
	}
	helpPopupState = state
	helpLastClickAt = time.Time{}
	helpLastClickIdx = 0
	for _, name := range []string{"help", "helpHeader", "helpFooter", "helpFrame"} {
		g.DeleteKeybindings(name)
	}
	if err := layoutHelpPopup(g); err != nil {
		helpPopupState = helpPopupStateType{}
		return err
	}
	g.Cursor = false
	bind := func(view string, key any, handler func(*gocui.Gui, *gocui.View) error) error {
		return g.SetKeybinding(view, key, gocui.ModNone, handler)
	}
	executeHandler := func(g *gocui.Gui, _ *gocui.View) error { return helpExecuteSelected(g) }
	if err := bind("help", gocui.KeyEnter, executeHandler); err != nil {
		return err
	}
	if err := bind("help", gocui.KeyEsc, helpHandleEsc); err != nil {
		return err
	}
	if err := bind("help", gocui.KeyBackspace, helpBackspace); err != nil {
		return err
	}
	if err := bind("help", gocui.KeyBackspace2, helpBackspace); err != nil {
		return err
	}
	if err := bind("help", gocui.KeyDelete, helpClearQuery); err != nil {
		return err
	}
	if err := bind("help", gocui.KeyTab, helpNextTab); err != nil {
		return err
	}
	if err := bind("help", gocui.KeyBacktab, helpPrevTab); err != nil {
		return err
	}
	if err := bind("help", gocui.KeyArrowLeft, helpPrevTab); err != nil {
		return err
	}
	if err := bind("help", gocui.KeyArrowRight, helpNextTab); err != nil {
		return err
	}
	if err := bind("help", gocui.KeyArrowUp, func(g *gocui.Gui, _ *gocui.View) error {
		return helpMoveSelection(g, -1)
	}); err != nil {
		return err
	}
	if err := bind("help", gocui.KeyArrowDown, func(g *gocui.Gui, _ *gocui.View) error {
		return helpMoveSelection(g, 1)
	}); err != nil {
		return err
	}
	if err := bind("help", gocui.KeyPgup, func(g *gocui.Gui, _ *gocui.View) error {
		return helpMovePage(g, -1)
	}); err != nil {
		return err
	}
	if err := bind("help", gocui.KeyPgdn, func(g *gocui.Gui, _ *gocui.View) error {
		return helpMovePage(g, 1)
	}); err != nil {
		return err
	}
	if err := bind("help", gocui.KeyHome, helpMoveHome); err != nil {
		return err
	}
	if err := bind("help", gocui.KeyEnd, helpMoveEnd); err != nil {
		return err
	}
	mouseBinds := []struct {
		view    string
		key     any
		handler func(*gocui.Gui, *gocui.View) error
	}{
		{"help", gocui.MouseLeft, mouseHelpBodyLeft},
		{"help", gocui.MouseMotion, mouseHelpBodyMotion},
		{"helpHeader", gocui.MouseLeft, mouseHelpHeaderLeft},
		{"helpFooter", gocui.MouseLeft, mouseHelpFooterLeft},
		{"helpFrame", gocui.MouseLeft, mouseHelpFrameLeft},
	}
	for _, mb := range mouseBinds {
		if err := bind(mb.view, mb.key, mb.handler); err != nil {
			return err
		}
	}
	_, err := g.SetCurrentView("help")
	return err
}

func mouseHelpBodyLeft(g *gocui.Gui, v *gocui.View) error {
	if !mouseEnabled() || v == nil || !helpPopupActive(g) {
		return nil
	}
	_, cellY := clickCell(g, v)
	_, oy := v.Origin()
	row := cellY + oy
	entry := helpEntryRowForVisual(row)
	if entry < 0 || entry >= len(helpFiltered) {
		return nil
	}
	now := time.Now()
	double := isDoubleClick(now, helpLastClickAt, entry, helpLastClickIdx, doubleClickWindow)
	helpLastClickAt = now
	helpLastClickIdx = entry
	if helpPopupState.Selected != entry {
		helpPopupState.Selected = entry
	}
	if double {
		helpLastClickAt = time.Time{}
		return helpExecuteSelected(g)
	}
	return renderHelp(g)
}

func mouseHelpBodyMotion(g *gocui.Gui, v *gocui.View) error {
	if !mouseEnabled() || v == nil || !helpPopupActive(g) {
		return nil
	}
	_, cellY, ok := mouseViewCell(g, v)
	if !ok {
		return nil
	}
	_, oy := v.Origin()
	row := cellY + oy
	entry := helpEntryRowForVisual(row)
	if entry == helpPopupState.HoverEntry {
		return nil
	}
	helpPopupState.HoverEntry = entry
	return renderHelp(g)
}

func mouseHelpHeaderLeft(g *gocui.Gui, v *gocui.View) error {
	if !mouseEnabled() || v == nil || !helpPopupActive(g) {
		return nil
	}
	cellX, cellY := clickCell(g, v)
	if cellY != 0 {
		return nil
	}
	for _, hit := range helpTabHits {
		if cellX >= hit.Start && cellX < hit.End {
			return helpSwitchTab(g, hit.ID)
		}
	}
	return nil
}

func mouseHelpFooterLeft(g *gocui.Gui, v *gocui.View) error {
	if !mouseEnabled() || v == nil || !helpPopupActive(g) {
		return nil
	}
	cellX, cellY := clickCell(g, v)
	if cellY != 0 {
		return nil
	}
	if helpHasCloseChip && helpCloseHit.contains(cellX) {
		return closeHelpPopup(g)
	}
	return nil
}

func mouseHelpFrameLeft(g *gocui.Gui, _ *gocui.View) error {
	if !mouseEnabled() || !helpPopupActive(g) {
		return nil
	}
	return nil
}
