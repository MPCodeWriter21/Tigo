package ui

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/MPCodeWriter21/Tigo/internal/gocui"

	"github.com/MPCodeWriter21/Tigo/internal/config"
	"github.com/MPCodeWriter21/Tigo/internal/ui/theme"
	"github.com/MPCodeWriter21/Tigo/pkg/logs"
	"github.com/MPCodeWriter21/Tigo/pkg/utils"
)

type settingsStateType struct {
	Active     bool
	Saved      *config.TigoConfig
	Working    *config.TigoConfig
	Selected   int
	Search     string
	Collapsed  map[string]bool
	EditingKey string
	InputMode  string // "edit" or "search"
	Message    string
	IsError    bool
}

type settingsRow struct {
	Header   bool
	Group    string
	Spec     config.SettingSpec
	Value    string
	ReadOnly bool
}

var settingsState = settingsStateType{Collapsed: map[string]bool{}}

var settingsGroupOrder = []string{"General", "Appearance", "Input", "Keys"}

var (
	settingsThemeChoices    []string
	settingsThemeSelected   int
	settingsThemePreviewing bool
	settingsThemeOriginal   theme.Styles
)

type settingsFooterItem struct {
	Action string
	Label  string
}

var settingsFooterItems = []settingsFooterItem{
	{"save", "Save"},
	{"revert", "Revert"},
	{"defaults", "Defaults"},
	{"editor", "Open Editor"},
	{"close", "Close"},
}

var (
	settingsFooterChips []actionChip
	settingsFooterLine  = -1
)

var (
	settingsSuspend      = gocui.Suspend
	settingsResume       = gocui.Resume
	settingsOpenInEditor = utils.OpenInEditor
)

func buildSettingsFooterText(mouse bool) (string, []actionChip) {
	if !mouse {
		return "Ctrl+S save | Ctrl+R revert | Ctrl+D defaults | Ctrl+E editor | Esc close", nil
	}
	var b strings.Builder
	chips := make([]actionChip, 0, len(settingsFooterItems))
	for i, item := range settingsFooterItems {
		if i > 0 {
			b.WriteString(" ")
		}
		start := displayWidth(b.String())
		b.WriteString("[" + item.Label + "]")
		end := displayWidth(b.String()) - 1
		chips = append(chips, actionChip{Key: item.Action, Label: item.Label, Start: start, End: end})
	}
	return b.String(), chips
}

func clipActionChips(chips []actionChip, width int) []actionChip {
	if len(chips) == 0 {
		return nil
	}
	if width <= 0 {
		return append([]actionChip(nil), chips...)
	}
	out := make([]actionChip, 0, len(chips))
	for _, chip := range chips {
		if chip.Start >= width {
			continue
		}
		if chip.End >= width {
			chip.End = width - 1
		}
		if chip.Start <= chip.End {
			out = append(out, chip)
		}
	}
	return out
}

func keymapSummary() string {
	return keymapSummaryText
}

func settingsVisibleRows() []settingsRow {
	query := strings.ToLower(strings.TrimSpace(settingsState.Search))
	rows := make([]settingsRow, 0, len(config.SettingSpecs())+4)
	for _, group := range settingsGroupOrder {
		var entries []settingsRow
		for _, spec := range config.SettingSpecs() {
			if spec.Group != group {
				continue
			}
			value, _ := config.GetSetting(settingsState.Working, spec.Key)
			if query != "" && !strings.Contains(strings.ToLower(spec.Label+" "+spec.Key+" "+value+" "+group), query) {
				continue
			}
			entries = append(entries, settingsRow{Spec: spec, Value: value})
		}
		if group == "Keys" {
			value := keymapSummary()
			if query == "" || strings.Contains(strings.ToLower("keymap keys shortcuts "+value), query) {
				entries = append(entries, settingsRow{
					Spec:     config.SettingSpec{Key: "keymap", Label: "Keymap", Group: group},
					Value:    value,
					ReadOnly: true,
				})
			}
		}
		if len(entries) == 0 {
			continue
		}
		rows = append(rows, settingsRow{Header: true, Group: group})
		if query == "" && settingsState.Collapsed[group] {
			continue
		}
		rows = append(rows, entries...)
	}
	return rows
}

func settingsEnsureSelection(rows []settingsRow) {
	if len(rows) == 0 {
		settingsState.Selected = 0
		return
	}
	if settingsState.Selected >= 0 && settingsState.Selected < len(rows) {
		row := rows[settingsState.Selected]
		if !row.ReadOnly {
			return
		}
	}
	for i, row := range rows {
		if !row.ReadOnly {
			settingsState.Selected = i
			return
		}
	}
	settingsState.Selected = 0
}

func firstEditableRow(rows []settingsRow) int {
	for i, row := range rows {
		if !row.Header && !row.ReadOnly {
			return i
		}
	}
	return 0
}

func promptSettings(g *gocui.Gui, _ *gocui.View) error {
	settingsState = settingsStateType{
		Active:    true,
		Saved:     cfg.Clone(),
		Working:   cfg.Clone(),
		Collapsed: map[string]bool{},
		Message:   "Enter edits/toggles; groups collapse with Enter; / filters.",
	}
	settingsFooterChips = nil
	settingsFooterLine = -1
	settingsThemeChoices = nil
	settingsThemeSelected = 0
	settingsThemePreviewing = false
	rows := settingsVisibleRows()
	settingsState.Selected = firstEditableRow(rows)
	return renderSettings(g)
}

func renderSettings(g *gocui.Gui) error {
	if !settingsState.Active {
		return nil
	}
	rows := settingsVisibleRows()
	settingsEnsureSelection(rows)

	maxX, maxY := g.Size()
	width := max(54, maxX*2/3)
	if width > maxX-2 {
		width = max(20, maxX-2)
	}
	height := len(rows) + 5
	if maxHeight := maxY - 2; height > maxHeight {
		height = maxHeight
	}
	if height < 7 {
		height = min(7, maxY-1)
	}
	x0 := maxX/2 - width/2
	y0 := maxY/2 - height/2
	if x0 < 0 {
		x0 = 0
	}
	if y0 < 0 {
		y0 = 0
	}

	v, err := g.SetView("settings", x0, y0, x0+width, y0+height, 0)
	if err != nil && err != gocui.ErrUnknownView {
		return err
	}
	applyPaletteToView(v)
	v.Title = " Settings "
	v.Wrap = false
	v.Highlight = false
	v.Clear()
	v.Frame = true

	selectedLine := 0
	lineIndex := 0
	for i, row := range rows {
		if row.Header {
			marker := "▾"
			if settingsState.Collapsed[row.Group] && settingsState.Search == "" {
				marker = "▸"
			}
			header := fmt.Sprintf("%s %s", marker, row.Group)
			if i == settingsState.Selected {
				writelnThemed(v, activeTheme.SelectedAccent.Render(header))
				selectedLine = lineIndex
			} else {
				writelnThemed(v, activeTheme.Title.Render(header))
			}
			lineIndex++
			continue
		}
		label := row.Spec.Label
		if row.ReadOnly {
			label += " (read-only)"
		}
		line := fmt.Sprintf("  %-22s = %s", label, row.Value)
		if i == settingsState.Selected {
			line = activeTheme.Selected.Render(line)
			selectedLine = lineIndex
		}
		writelnThemed(v, line)
		lineIndex++
	}
	writelnThemed(v, "")
	lineIndex++
	if settingsState.Message != "" {
		if settingsState.IsError {
			writelnThemed(v, activeTheme.Error.Render(settingsState.Message))
		} else {
			writelnThemed(v, activeTheme.Success.Render(settingsState.Message))
		}
		lineIndex++
	}
	footerText, footerChips := buildSettingsFooterText(cfg.UI.Mouse)
	settingsFooterLine = lineIndex
	innerWidth, _ := v.Size()
	settingsFooterChips = clipActionChips(footerChips, innerWidth)
	writeThemed(v, activeTheme.Muted.Render(footerText))

	// Keep the selected row visible.
	innerHeight := max(height-1, 1)
	originY := 0
	if selectedLine >= innerHeight-2 {
		originY = selectedLine - innerHeight + 3
	}
	if originY < 0 {
		originY = 0
	}
	_ = v.SetOrigin(0, originY)
	_ = v.SetCursor(0, selectedLine-originY)

	if settingsState.InputMode == "" {
		g.Cursor = false
		keepThemeSelect := g.CurrentView() != nil && g.CurrentView().Name() == "settingsTheme" && settingsThemeChoices != nil
		if !keepThemeSelect {
			if _, err := g.SetCurrentView("settings"); err != nil {
				return err
			}
		}
	}
	return nil
}

func applySettingsConfig(g *gocui.Gui, conf *config.TigoConfig) error {
	if err := applyKeymap(g, conf); err != nil {
		return err
	}
	cfg = conf
	applyThemeConfig(cfg, true)
	applyPaletteToGui(g)
	g.Mouse = cfg.UI.Mouse
	updateActiveTaskWatcher()
	if err := applyTaskFilters(); err != nil {
		return err
	}
	return layout(g)
}

func settingsMove(g *gocui.Gui, delta int) error {
	if !settingsState.Active {
		return nil
	}
	rows := settingsVisibleRows()
	if len(rows) == 0 {
		return nil
	}
	idx := settingsState.Selected
	for range len(rows) {
		idx = (idx + delta + len(rows)) % len(rows)
		if !rows[idx].ReadOnly {
			settingsState.Selected = idx
			break
		}
	}
	return renderSettings(g)
}

func settingsDown(g *gocui.Gui, _ *gocui.View) error { return settingsMove(g, 1) }
func settingsUp(g *gocui.Gui, _ *gocui.View) error   { return settingsMove(g, -1) }

func settingsSetMessage(message string, isError bool) {
	settingsState.Message = message
	settingsState.IsError = isError
}

func settingsActivate(g *gocui.Gui, _ *gocui.View) error {
	if !settingsState.Active {
		return nil
	}
	rows := settingsVisibleRows()
	settingsEnsureSelection(rows)
	if len(rows) == 0 || settingsState.Selected < 0 || settingsState.Selected >= len(rows) {
		return nil
	}
	row := rows[settingsState.Selected]
	if row.Header {
		group := row.Group
		settingsState.Collapsed[group] = !settingsState.Collapsed[group]
		rows = settingsVisibleRows()
		for i, r := range rows {
			if r.Header && r.Group == group {
				settingsState.Selected = i
				break
			}
		}
		return renderSettings(g)
	}
	if row.ReadOnly {
		return nil
	}
	spec := row.Spec
	if spec.Kind == config.SettingTheme {
		return openSettingsThemeSelect(g)
	}
	if spec.Kind == config.SettingBool || spec.Kind == config.SettingEnum {
		next, err := config.NextSettingValue(settingsState.Working, spec.Key)
		if err != nil {
			settingsSetMessage(err.Error(), true)
			return renderSettings(g)
		}
		if err := config.SetSetting(settingsState.Working, spec.Key, next); err != nil {
			settingsSetMessage(err.Error(), true)
			return renderSettings(g)
		}
		if err := applySettingsConfig(g, settingsState.Working); err != nil {
			settingsSetMessage(err.Error(), true)
			return renderSettings(g)
		}
		settingsSetMessage(fmt.Sprintf("%s = %s", spec.Key, next), false)
		return renderSettings(g)
	}
	return openSettingsInput(g, "edit", spec.Key, row.Value)
}

func settingsThemeOptionList(current string) []string {
	options := []string{"default"}
	seen := map[string]bool{"default": true}
	for _, name := range theme.Names() {
		key := strings.ToLower(name)
		if seen[key] {
			continue
		}
		seen[key] = true
		options = append(options, name)
	}
	if current != "" && !seen[strings.ToLower(current)] {
		options = append(options, current)
	}
	return options
}

func openSettingsThemeSelect(g *gocui.Gui) error {
	if !settingsState.Active {
		return nil
	}
	current := settingsState.Working.Theme
	settingsThemeChoices = settingsThemeOptionList(current)
	settingsThemeSelected = 0
	settingsThemeOriginal = activeTheme
	settingsThemePreviewing = true
	for i, option := range settingsThemeChoices {
		if strings.EqualFold(option, current) {
			settingsThemeSelected = i
			break
		}
	}
	maxX, maxY := g.Size()
	maxWidth := 20
	for _, option := range settingsThemeChoices {
		maxWidth = max(maxWidth, displayWidth(option)+8)
	}
	width := maxWidth
	if width > maxX-2 {
		width = max(20, maxX-2)
	}
	maxRows := max(3, maxY-4)
	rows := min(len(settingsThemeChoices), maxRows)
	if rows < 1 {
		rows = 1
	}
	heightParam := rows + 1
	x0 := maxX/2 - width/2
	if x0 < 0 {
		x0 = 0
	}
	y0 := maxY/2 - heightParam/2
	if y0 < 0 {
		y0 = 0
	}
	if y0+heightParam >= maxY {
		y0 = max(0, maxY-heightParam-1)
	}
	v, err := g.SetView("settingsTheme", x0, y0, x0+width, y0+heightParam, 0)
	if err != nil && err != gocui.ErrUnknownView {
		return err
	}
	applyPaletteToView(v)
	v.Title = " Select Theme "
	v.Wrap = false
	v.Highlight = false
	v.Frame = true
	if err := renderSettingsThemeSelect(g); err != nil {
		return err
	}
	g.Cursor = false
	if _, err := g.SetCurrentView("settingsTheme"); err != nil {
		return err
	}
	return nil
}

func renderSettingsThemeSelect(g *gocui.Gui) error {
	v, err := g.View("settingsTheme")
	if err != nil {
		return err
	}
	_, oldOY := v.Origin()
	v.Clear()
	for i, option := range settingsThemeChoices {
		if i == settingsThemeSelected {
			writelnThemed(v, activeTheme.Selected.Render("> "+option))
			continue
		}
		writelnThemed(v, activeTheme.Body.Render("  "+option))
	}
	_, height := v.Size()
	if height < 1 {
		height = 1
	}
	oy := oldOY
	if settingsThemeSelected < oy {
		oy = settingsThemeSelected
	}
	if settingsThemeSelected-oy >= height {
		oy = settingsThemeSelected - height + 1
	}
	maxOY := max(0, len(settingsThemeChoices)-height)
	oy = clampInt(oy, 0, maxOY)
	_ = v.SetOrigin(0, oy)
	_ = v.SetCursor(0, settingsThemeSelected-oy)
	return nil
}

func previewSettingsThemeSelection(g *gocui.Gui) error {
	if !settingsThemePreviewing || settingsThemeSelected < 0 || settingsThemeSelected >= len(settingsThemeChoices) {
		return renderSettingsThemeSelect(g)
	}
	option := settingsThemeChoices[settingsThemeSelected]
	palette, _ := theme.Resolve(option)
	activeTheme = theme.NewStyles(palette)
	applyPaletteToGui(g)
	if err := renderSettings(g); err != nil {
		return err
	}
	if err := updateViews(g); err != nil {
		return err
	}
	return renderSettingsThemeSelect(g)
}

func restoreSettingsThemePreview(g *gocui.Gui) {
	if !settingsThemePreviewing {
		return
	}
	activeTheme = settingsThemeOriginal
	settingsThemePreviewing = false
	if g != nil {
		applyPaletteToGui(g)
		_ = updateViews(g)
	}
}

func settingsThemeMove(g *gocui.Gui, delta int) error {
	if len(settingsThemeChoices) == 0 {
		return nil
	}
	previous := settingsThemeSelected
	settingsThemeSelected += delta
	if settingsThemeSelected < 0 {
		settingsThemeSelected = 0
	}
	if settingsThemeSelected >= len(settingsThemeChoices) {
		settingsThemeSelected = len(settingsThemeChoices) - 1
	}
	if settingsThemeSelected == previous {
		return nil
	}
	return previewSettingsThemeSelection(g)
}

func settingsThemeDown(g *gocui.Gui, _ *gocui.View) error { return settingsThemeMove(g, 1) }
func settingsThemeUp(g *gocui.Gui, _ *gocui.View) error   { return settingsThemeMove(g, -1) }

func closeSettingsThemeSelect(g *gocui.Gui) error {
	settingsThemeChoices = nil
	settingsThemeSelected = 0
	if err := g.DeleteView("settingsTheme"); err != nil && err != gocui.ErrUnknownView {
		return err
	}
	return nil
}

func settingsThemeChoose(g *gocui.Gui, _ *gocui.View) error {
	if settingsThemeSelected < 0 || settingsThemeSelected >= len(settingsThemeChoices) {
		return nil
	}
	choice := settingsThemeChoices[settingsThemeSelected]
	if err := closeSettingsThemeSelect(g); err != nil {
		return err
	}
	settingsThemePreviewing = false
	settingsState.Working.Theme = choice
	if err := applySettingsConfig(g, settingsState.Working); err != nil {
		activeTheme = settingsThemeOriginal
		applyPaletteToGui(g)
		_ = updateViews(g)
		settingsSetMessage(err.Error(), true)
		return renderSettings(g)
	}
	settingsSetMessage(fmt.Sprintf("theme = %s", choice), false)
	return renderSettings(g)
}

func settingsThemeCancel(g *gocui.Gui, _ *gocui.View) error {
	restoreSettingsThemePreview(g)
	if err := closeSettingsThemeSelect(g); err != nil {
		return err
	}
	return renderSettings(g)
}

func openSettingsInput(g *gocui.Gui, mode, key, current string) error {
	maxX, maxY := g.Size()
	width := max(44, maxX/2)
	if width > maxX-2 {
		width = max(20, maxX-2)
	}
	x0 := maxX/2 - width/2
	y0 := maxY/2 + 2
	if y0+2 >= maxY {
		y0 = maxY - 3
	}
	v, err := g.SetView("settingsInput", x0, y0, x0+width, y0+2, 0)
	if err != nil && err != gocui.ErrUnknownView {
		return err
	}
	applyPaletteToView(v)
	settingsState.InputMode = mode
	if mode == "search" {
		settingsState.EditingKey = ""
		v.Title = " Search Settings "
	} else {
		settingsState.EditingKey = key
		v.Title = fmt.Sprintf(" %s ", key)
	}
	v.Editable = true
	v.Wrap = false
	v.Editor = gocui.EditorFunc(oneLineEditor)
	v.Clear()
	writeThemed(v, current)
	_ = v.SetCursor(len([]rune(current)), 0)
	g.Cursor = true
	if _, err := g.SetCurrentView("settingsInput"); err != nil {
		return err
	}
	return renderSettings(g)
}

func settingsSearchPrompt(g *gocui.Gui, _ *gocui.View) error {
	return openSettingsInput(g, "search", "", settingsState.Search)
}

func closeSettingsInput(g *gocui.Gui) error {
	settingsState.InputMode = ""
	settingsState.EditingKey = ""
	g.Cursor = false
	if err := g.DeleteView("settingsInput"); err != nil && err != gocui.ErrUnknownView {
		return err
	}
	return renderSettings(g)
}

func cancelSettingsInput(g *gocui.Gui, _ *gocui.View) error {
	return closeSettingsInput(g)
}

func submitSettingsInput(g *gocui.Gui, v *gocui.View) error {
	value := strings.TrimSpace(v.Buffer())
	mode := settingsState.InputMode
	if mode == "search" {
		settingsState.Search = value
		if err := closeSettingsInput(g); err != nil {
			return err
		}
		rows := settingsVisibleRows()
		settingsState.Selected = firstEditableRow(rows)
		return renderSettings(g)
	}

	key := settingsState.EditingKey
	if err := config.SetSetting(settingsState.Working, key, value); err != nil {
		settingsSetMessage(err.Error(), true)
		v.Title = fmt.Sprintf(" %s: invalid ", key)
		_ = renderSettings(g)
		if _, err := g.SetCurrentView("settingsInput"); err != nil {
			return err
		}
		g.Cursor = true
		return nil
	}
	settingsState.InputMode = ""
	settingsState.EditingKey = ""
	g.Cursor = false
	if err := g.DeleteView("settingsInput"); err != nil && err != gocui.ErrUnknownView {
		return err
	}
	if err := applySettingsConfig(g, settingsState.Working); err != nil {
		settingsSetMessage(err.Error(), true)
		return renderSettings(g)
	}
	settingsSetMessage(fmt.Sprintf("%s = %s", key, value), false)
	return renderSettings(g)
}

func settingsSave(g *gocui.Gui, _ *gocui.View) error {
	if err := config.SaveLocalConfig(tigoRoot, settingsState.Working); err != nil {
		settingsSetMessage("Save failed: "+err.Error(), true)
		return renderSettings(g)
	}
	settingsState.Saved = settingsState.Working.Clone()
	settingsSetMessage("Saved local config.yaml", false)
	logs.Append(logs.LevelInfo, "Saved configuration to %s", tigoRoot)
	return renderSettings(g)
}

func settingsRevert(g *gocui.Gui, _ *gocui.View) error {
	settingsState.Working = settingsState.Saved.Clone()
	if err := applySettingsConfig(g, settingsState.Working); err != nil {
		settingsSetMessage(err.Error(), true)
		return renderSettings(g)
	}
	settingsSetMessage("Reverted to last saved values.", false)
	return renderSettings(g)
}

func settingsDefaults(g *gocui.Gui, _ *gocui.View) error {
	settingsState.Working = config.DefaultConfig()
	if err := applySettingsConfig(g, settingsState.Working); err != nil {
		settingsSetMessage(err.Error(), true)
		return renderSettings(g)
	}
	settingsSetMessage("Loaded defaults (not saved).", false)
	return renderSettings(g)
}

func settingsOpenEditor(g *gocui.Gui, _ *gocui.View) error {
	settingsSuspend()
	configFilePath := filepath.Join(tigoRoot, "config.yaml")
	err := settingsOpenInEditor(configFilePath, tigoRoot)
	_ = settingsResume()
	if err != nil {
		settingsSetMessage("Editor failed: "+err.Error(), true)
		return renderSettings(g)
	}
	loaded, err := config.LoadConfig(tigoRoot)
	if err != nil {
		settingsSetMessage("Reload failed: "+err.Error(), true)
		return renderSettings(g)
	}
	settingsState.Saved = loaded.Clone()
	settingsState.Working = loaded.Clone()
	if err := applySettingsConfig(g, settingsState.Working); err != nil {
		settingsSetMessage(err.Error(), true)
		return renderSettings(g)
	}
	settingsSetMessage("Reloaded config from editor.", false)
	return renderSettings(g)
}

func settingsClose(g *gocui.Gui, _ *gocui.View) error {
	if !settingsState.Active {
		return nil
	}
	restore := settingsState.Saved.Clone()
	settingsState.Active = false
	settingsState.InputMode = ""
	settingsState.EditingKey = ""
	settingsFooterChips = nil
	settingsFooterLine = -1
	settingsThemeChoices = nil
	settingsThemeSelected = 0
	settingsThemePreviewing = false
	g.Cursor = false
	if err := g.DeleteView("settingsTheme"); err != nil && err != gocui.ErrUnknownView {
		return err
	}
	if err := g.DeleteView("settingsInput"); err != nil && err != gocui.ErrUnknownView {
		return err
	}
	if err := g.DeleteView("settings"); err != nil && err != gocui.ErrUnknownView {
		return err
	}
	if err := applySettingsConfig(g, restore); err != nil {
		return err
	}
	if _, err := g.SetCurrentView("tasks"); err != nil {
		return err
	}
	return updateViews(g)
}

func mouseSettingsLeft(g *gocui.Gui, v *gocui.View) error {
	if !mouseEnabled() || v == nil || !settingsState.Active || settingsState.InputMode != "" {
		return nil
	}
	cellX, cellY := clickCell(g, v)
	ox, oy := v.Origin()
	col := cellX + ox
	line := cellY + oy
	if line == settingsFooterLine {
		chip, ok := hitActionChip(settingsFooterChips, col)
		if !ok {
			return nil
		}
		switch chip.Key {
		case "save":
			return settingsSave(g, v)
		case "revert":
			return settingsRevert(g, v)
		case "defaults":
			return settingsDefaults(g, v)
		case "editor":
			return settingsOpenEditor(g, v)
		case "close":
			return settingsClose(g, v)
		}
		return nil
	}
	rows := settingsVisibleRows()
	if line < 0 || line >= len(rows) {
		return nil
	}
	if rows[line].ReadOnly {
		return nil
	}
	settingsState.Selected = line
	return settingsActivate(g, v)
}

func mouseSettingsThemeLeft(g *gocui.Gui, v *gocui.View) error {
	if !mouseEnabled() || v == nil || !settingsState.Active || len(settingsThemeChoices) == 0 {
		return nil
	}
	_, cellY := clickCell(g, v)
	_, oy := v.Origin()
	row := cellY + oy
	if row < 0 || row >= len(settingsThemeChoices) {
		return nil
	}
	settingsThemeSelected = row
	return settingsThemeChoose(g, v)
}

func mouseSettingsThemeMotion(g *gocui.Gui, v *gocui.View) error {
	if !mouseEnabled() || v == nil || !settingsState.Active || len(settingsThemeChoices) == 0 {
		return nil
	}
	_, cellY, ok := mouseViewCell(g, v)
	if !ok {
		return nil
	}
	_, oy := v.Origin()
	row := cellY + oy
	if row < 0 || row >= len(settingsThemeChoices) || row == settingsThemeSelected {
		return nil
	}
	settingsThemeSelected = row
	return previewSettingsThemeSelection(g)
}

func initSettingsBindings(g *gocui.Gui) error {
	bind := func(view string, key any, handler func(*gocui.Gui, *gocui.View) error) error {
		if err := g.SetKeybinding(view, key, gocui.ModNone, handler); err != nil {
			return fmt.Errorf("bind %v to view %q: %w", key, view, err)
		}
		return nil
	}
	if err := bind("settings", gocui.KeyArrowDown, settingsDown); err != nil {
		return err
	}
	if err := bind("settings", 'j', settingsDown); err != nil {
		return err
	}
	if err := bind("settings", gocui.KeyArrowUp, settingsUp); err != nil {
		return err
	}
	if err := bind("settings", 'k', settingsUp); err != nil {
		return err
	}
	if err := bind("settings", gocui.KeyEnter, settingsActivate); err != nil {
		return err
	}
	if err := bind("settings", gocui.KeyCtrlS, settingsSave); err != nil {
		return err
	}
	if err := bind("settings", gocui.KeyCtrlR, settingsRevert); err != nil {
		return err
	}
	if err := bind("settings", gocui.KeyCtrlD, settingsDefaults); err != nil {
		return err
	}
	if err := bind("settings", gocui.KeyCtrlE, settingsOpenEditor); err != nil {
		return err
	}
	if err := bind("settings", '/', settingsSearchPrompt); err != nil {
		return err
	}
	if err := bind("settings", gocui.KeyEsc, settingsClose); err != nil {
		return err
	}
	if err := bind("settingsInput", gocui.KeyEnter, submitSettingsInput); err != nil {
		return err
	}
	if err := bind("settingsInput", gocui.KeyEsc, cancelSettingsInput); err != nil {
		return err
	}
	if err := bind("settingsTheme", gocui.KeyArrowDown, settingsThemeDown); err != nil {
		return err
	}
	if err := bind("settingsTheme", 'j', settingsThemeDown); err != nil {
		return err
	}
	if err := bind("settingsTheme", gocui.KeyArrowUp, settingsThemeUp); err != nil {
		return err
	}
	if err := bind("settingsTheme", 'k', settingsThemeUp); err != nil {
		return err
	}
	if err := bind("settingsTheme", gocui.KeyEnter, settingsThemeChoose); err != nil {
		return err
	}
	if err := bind("settingsTheme", gocui.KeyEsc, settingsThemeCancel); err != nil {
		return err
	}
	return nil
}
