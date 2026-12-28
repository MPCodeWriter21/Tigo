package ui

import (
	"fmt"
	"strings"

	"github.com/awesome-gocui/gocui"
)

type helpPopupStateType struct {
	Active         bool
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

func buildHelpEntries(tabID string) []helpItem {
	tab := helpTabByID(tabID)
	type group struct {
		screen string
		title  string
	}
	var groups []group
	for _, screen := range tab.Screens {
		groups = append(groups, group{screen: screen, title: helpScreenTitle(screen)})
	}
	if tab.IncludeGlobal && !strings.EqualFold(tab.ID, "global") {
		groups = append(groups, group{screen: "global", title: "Global"})
	}
	entries := make([]helpItem, 0, 48)
	for _, g := range groups {
		bindings := activeKeymap.Bindings(g.screen)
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
				Screen:      g.screen,
				Section:     g.title,
				KeysPlain:   strings.Join(plainKeys, ", "),
				KeysStyled:  strings.Join(styledKeys, ", "),
				Description: binding.Description,
				Action:      binding.Action,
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
		descLines := wrapHelpText(entry.Description, descWidth)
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
		leftPlain += "  Close help (Esc/Enter)"
		leftStyled += "  " + activeTheme.Muted.Render("Close help (Esc/Enter)")
	} else {
		leftPlain = "Esc/Enter: close"
		leftStyled = activeTheme.Muted.Render(leftPlain)
	}
	hintsPlain := "Tab: views  Type: filter  Arrows/PgUp/PgDn: scroll"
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
	footer, err := g.View("helpFooter")
	if err != nil {
		return err
	}
	width, bodyRows := body.Size()
	if width < 1 {
		width = 1
	}
	if bodyRows < 1 {
		bodyRows = 1
	}
	helpInnerWidth = width
	helpBodyRows = bodyRows

	allEntries := buildHelpEntries(helpPopupState.ActiveTab)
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
	rows, starts := buildHelpVisualRows(entries, width)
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

	tabStyled, hits := buildHelpTabLine(width)
	helpTabHits = hits
	header.Clear()
	writelnThemed(header, tabStyled)
	writelnThemed(header, buildHelpSearchLine(len(entries)))
	_ = header.SetOrigin(0, 0)
	_ = header.SetCursor(0, 0)

	footer.Clear()
	writeThemed(footer, buildHelpFooterLine(width, helpPopupState.Selected, len(entries)))
	_ = footer.SetOrigin(0, 0)
	_ = footer.SetCursor(0, 0)
	return nil
}

func layoutHelpPopup(g *gocui.Gui) error {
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
	frame.Title = " Help / Keybindings "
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
	if len(helpTabs) == 0 {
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

func promptHelpKeybindings(g *gocui.Gui, v *gocui.View) error {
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
	state := helpPopupStateType{
		Active:         true,
		G:              g,
		OriginView:     originName,
		OriginalCursor: g.Cursor,
		ActiveTab:      helpTabForOrigin(originName),
		Selected:       0,
		HoverEntry:     -1,
	}
	if ov, err := g.View(originName); err == nil {
		state.OriginCX, state.OriginCY = ov.Cursor()
		state.OriginOX, state.OriginOY = ov.Origin()
		state.OriginValid = true
	}
	helpPopupState = state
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
	closeHandler := func(g *gocui.Gui, _ *gocui.View) error { return closeHelpPopup(g) }
	if err := bind("help", gocui.KeyEnter, closeHandler); err != nil {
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
	if helpPopupState.Selected != entry {
		helpPopupState.Selected = entry
		return renderHelp(g)
	}
	return nil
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
