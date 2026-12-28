package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/MPCodeWriter21/Tigo/internal/gocui"

	"github.com/MPCodeWriter21/Tigo/internal/config"
)

func setupSettingsMouseFixture(t *testing.T) (*gocui.Gui, *gocui.View) {
	t.Helper()
	oldCfg, oldRoot := cfg, tigoRoot
	oldState := settingsState
	oldFooter, oldLine := settingsFooterChips, settingsFooterLine
	oldThemeChoices, oldThemeSelected := settingsThemeChoices, settingsThemeSelected
	oldThemePreviewing, oldThemeOriginal := settingsThemePreviewing, settingsThemeOriginal
	oldActiveTheme, oldThemeWarning := activeTheme, themeWarning
	oldSuspend, oldResume, oldOpen := settingsSuspend, settingsResume, settingsOpenInEditor
	oldAll := allTasks
	t.Cleanup(func() {
		cfg, tigoRoot = oldCfg, oldRoot
		settingsState = oldState
		settingsFooterChips, settingsFooterLine = oldFooter, oldLine
		settingsThemeChoices, settingsThemeSelected = oldThemeChoices, oldThemeSelected
		settingsThemePreviewing, settingsThemeOriginal = oldThemePreviewing, oldThemeOriginal
		activeTheme, themeWarning = oldActiveTheme, oldThemeWarning
		settingsSuspend, settingsResume, settingsOpenInEditor = oldSuspend, oldResume, oldOpen
		allTasks = oldAll
	})

	root := t.TempDir()
	tigoRoot = root
	cfg = config.DefaultConfig()
	cfg.UI.Mouse = true
	allTasks = nil
	settingsState = settingsStateType{Collapsed: map[string]bool{}}

	g, err := gocui.NewGui(gocui.OutputSimulator, true)
	if err != nil {
		t.Fatal(err)
	}
	g.Mouse = true
	settingsSuspend = func() {}
	settingsResume = func() error { return nil }
	settingsOpenInEditor = func(string, string) error { return nil }
	if err := layout(g); err != nil {
		t.Fatal(err)
	}
	if err := promptSettings(g, nil); err != nil {
		t.Fatal(err)
	}
	return g, nil
}

func settingsRowByKey(t *testing.T, key string) (int, settingsRow) {
	t.Helper()
	rows := settingsVisibleRows()
	for i, row := range rows {
		if row.Spec.Key == key {
			return i, row
		}
	}
	t.Fatalf("settings row %q not found", key)
	return 0, settingsRow{}
}

func clickSettingsCell(t *testing.T, g *gocui.Gui, cellX, line int) {
	t.Helper()
	v, err := g.View("settings")
	if err != nil {
		t.Fatal(err)
	}
	_, oy := v.Origin()
	cellY := line - oy
	if cellY < 0 {
		t.Fatalf("logical line %d is above origin %d", line, oy)
	}
	if err := v.SetCursor(cellX, cellY); err != nil {
		t.Fatal(err)
	}
	if err := mouseSettingsLeft(g, v); err != nil {
		t.Fatal(err)
	}
}

func footerChipByAction(t *testing.T, action string) actionChip {
	t.Helper()
	for _, chip := range settingsFooterChips {
		if chip.Key == action {
			return chip
		}
	}
	t.Fatalf("footer chip %q not found in %+v", action, settingsFooterChips)
	return actionChip{}
}

func TestSettingsMouseRowsAndActivation(t *testing.T) {
	t.Run("header toggle and collapse", func(t *testing.T) {
		g, _ := setupSettingsMouseFixture(t)
		if settingsFooterLine <= 0 || len(settingsFooterChips) == 0 {
			t.Fatal("mouse-enabled footer controls missing")
		}
		rows := settingsVisibleRows()
		headerIdx := -1
		for i, row := range rows {
			if row.Header && row.Group == "General" {
				headerIdx = i
				break
			}
		}
		if headerIdx < 0 {
			t.Fatal("General header missing")
		}
		clickSettingsCell(t, g, 1, headerIdx)
		if !settingsState.Collapsed["General"] {
			t.Fatal("clicking General header did not collapse group")
		}
		if settingsState.Selected != 0 {
			t.Fatalf("selected after header click = %d, want header row", settingsState.Selected)
		}
		rows = settingsVisibleRows()
		for _, row := range rows {
			if row.Spec.Key == "default_priority" {
				t.Fatal("collapsed group still shows General rows")
			}
		}
		// Header remains line 0; click again to expand.
		clickSettingsCell(t, g, 1, 0)
		if settingsState.Collapsed["General"] {
			t.Fatal("second header click did not expand group")
		}
	})

	t.Run("bool and enum apply", func(t *testing.T) {
		g, _ := setupSettingsMouseFixture(t)
		idx, row := settingsRowByKey(t, "show_closed")
		if row.Spec.Kind != config.SettingBool {
			t.Fatalf("show_closed kind = %v", row.Spec.Kind)
		}
		before := settingsState.Working.ShowClosed
		clickSettingsCell(t, g, 2, idx)
		if settingsState.Selected != idx {
			t.Fatalf("selected after bool click = %d, want %d", settingsState.Selected, idx)
		}
		if settingsState.Working.ShowClosed == before {
			t.Fatal("bool row click did not toggle value")
		}
		if settingsState.IsError || !strings.Contains(settingsState.Message, "show_closed =") {
			t.Fatalf("bool message = %q error=%v", settingsState.Message, settingsState.IsError)
		}

		idx, row = settingsRowByKey(t, "sort_by")
		if row.Spec.Kind != config.SettingEnum {
			t.Fatalf("sort_by kind = %v", row.Spec.Kind)
		}
		clickSettingsCell(t, g, 2, idx)
		if settingsState.Working.SortBy != "priority" {
			t.Fatalf("sort_by after click = %q, want priority", settingsState.Working.SortBy)
		}
		// Clicking the same row again cycles to the next enum value.
		clickSettingsCell(t, g, 2, idx)
		if settingsState.Working.SortBy != "due-date" {
			t.Fatalf("sort_by after second click = %q, want due-date", settingsState.Working.SortBy)
		}
	})

	t.Run("editable opens input", func(t *testing.T) {
		g, _ := setupSettingsMouseFixture(t)
		idx, _ := settingsRowByKey(t, "default_priority")
		clickSettingsCell(t, g, 2, idx)
		if settingsState.Selected != idx {
			t.Fatalf("selected after editable click = %d, want %d", settingsState.Selected, idx)
		}
		if settingsState.InputMode != "edit" || settingsState.EditingKey != "default_priority" {
			t.Fatalf("input state mode=%q key=%q", settingsState.InputMode, settingsState.EditingKey)
		}
		if cur := g.CurrentView(); cur == nil || cur.Name() != "settingsInput" {
			t.Fatalf("current view = %v, want settingsInput", cur)
		}
		iv, err := g.View("settingsInput")
		if err != nil {
			t.Fatal(err)
		}
		if got, want := iv.Buffer(), "50"; got != want {
			t.Fatalf("settingsInput buffer = %q, want %q", got, want)
		}
		if cx, _ := iv.Cursor(); cx != 2 {
			t.Fatalf("settingsInput cursor = %d, want 2", cx)
		}
	})

	t.Run("readonly no-op", func(t *testing.T) {
		g, _ := setupSettingsMouseFixture(t)
		idx, row := settingsRowByKey(t, "keymap")
		if !row.ReadOnly {
			t.Fatal("keymap row should be read-only")
		}
		selected := settingsState.Selected
		clickSettingsCell(t, g, 2, idx)
		if settingsState.Selected != selected {
			t.Fatalf("read-only click changed selection from %d to %d", selected, settingsState.Selected)
		}
		if settingsState.InputMode != "" {
			t.Fatal("read-only click opened input")
		}
		if cur := g.CurrentView(); cur == nil || cur.Name() != "settings" {
			t.Fatalf("focus changed to %v", cur)
		}
	})

	t.Run("scroll origin and search filtering", func(t *testing.T) {
		g, _ := setupSettingsMouseFixture(t)
		v, _ := g.View("settings")
		idx, row := settingsRowByKey(t, "ui.theme_dir")
		if err := v.SetOrigin(0, 4); err != nil {
			t.Fatal(err)
		}
		// Verify handler honors origin; clicking cellY = idx-origin selects idx.
		cellY := idx - 4
		if cellY < 0 {
			t.Fatalf("theme dir line %d not below origin 4", idx)
		}
		if err := v.SetCursor(2, cellY); err != nil {
			t.Fatal(err)
		}
		if err := mouseSettingsLeft(g, v); err != nil {
			t.Fatal(err)
		}
		if row.Spec.Kind != config.SettingString {
			t.Fatalf("theme_dir kind = %v", row.Spec.Kind)
		}
		if settingsState.Selected != idx || settingsState.EditingKey != "ui.theme_dir" {
			t.Fatalf("scrolled click selected=%d key=%q", settingsState.Selected, settingsState.EditingKey)
		}

		// Fresh screen with search filter; header/rows reflect filtered list.
		g2, _ := setupSettingsMouseFixture(t)
		settingsState.Search = "theme"
		if err := renderSettings(g2); err != nil {
			t.Fatal(err)
		}
		filtered := settingsVisibleRows()
		themeDirLine := -1
		for i, r := range filtered {
			if r.Spec.Key == "ui.theme_dir" {
				themeDirLine = i
			}
			if r.Spec.Key == "sort_by" {
				t.Fatal("filtered rows include sort_by")
			}
		}
		if themeDirLine < 0 {
			t.Fatal("filtered rows missing ui.theme_dir")
		}
		clickSettingsCell(t, g2, 2, themeDirLine)
		if settingsState.Selected != themeDirLine || settingsState.EditingKey != "ui.theme_dir" {
			t.Fatalf("filtered click selected=%d key=%q", settingsState.Selected, settingsState.EditingKey)
		}
	})
}

func TestSettingsMouseFooterActions(t *testing.T) {
	t.Run("save revert defaults close", func(t *testing.T) {
		g, _ := setupSettingsMouseFixture(t)
		if err := config.SetSetting(settingsState.Working, "default_priority", "77"); err != nil {
			t.Fatal(err)
		}
		save := footerChipByAction(t, "save")
		clickSettingsCell(t, g, save.Start+1, settingsFooterLine)
		if settingsState.IsError || !strings.Contains(settingsState.Message, "Saved local config.yaml") {
			t.Fatalf("save message = %q error=%v", settingsState.Message, settingsState.IsError)
		}
		if data, err := os.ReadFile(filepath.Join(tigoRoot, "config.yaml")); err != nil || len(data) == 0 {
			t.Fatalf("saved config missing: %v", err)
		}
		if settingsState.Saved.DefaultPriority != 77 {
			t.Fatalf("saved default priority = %d, want 77", settingsState.Saved.DefaultPriority)
		}

		// Revert discards unsaved working changes.
		_ = config.SetSetting(settingsState.Working, "default_priority", "12")
		revert := footerChipByAction(t, "revert")
		clickSettingsCell(t, g, revert.Start+1, settingsFooterLine)
		if settingsState.Working.DefaultPriority != 77 || settingsState.IsError {
			t.Fatalf("revert priority=%d error=%v msg=%q", settingsState.Working.DefaultPriority, settingsState.IsError, settingsState.Message)
		}
		if !strings.Contains(settingsState.Message, "Reverted") {
			t.Fatalf("revert message = %q", settingsState.Message)
		}

		defaults := footerChipByAction(t, "defaults")
		clickSettingsCell(t, g, defaults.Start+1, settingsFooterLine)
		if settingsState.Working.DefaultPriority != config.DefaultConfig().DefaultPriority || settingsState.IsError {
			t.Fatalf("defaults priority=%d error=%v", settingsState.Working.DefaultPriority, settingsState.IsError)
		}
		if !strings.Contains(settingsState.Message, "defaults") {
			t.Fatalf("defaults message = %q", settingsState.Message)
		}

		closeChip := footerChipByAction(t, "close")
		clickSettingsCell(t, g, closeChip.Start+1, settingsFooterLine)
		if settingsState.Active {
			t.Fatal("Close footer chip did not close settings")
		}
		if _, err := g.View("settings"); err == nil {
			t.Fatal("settings view still exists after Close")
		}
		if cur := g.CurrentView(); cur == nil || cur.Name() != "tasks" {
			t.Fatalf("focus after Close = %v, want tasks", cur)
		}
		if len(settingsFooterChips) != 0 || settingsFooterLine != -1 {
			t.Fatal("footer controls not cleared on close")
		}
	})

	t.Run("open editor reload and error", func(t *testing.T) {
		g, _ := setupSettingsMouseFixture(t)
		calledPath, calledRoot := "", ""
		settingsOpenInEditor = func(path, root string) error {
			calledPath, calledRoot = path, root
			return nil
		}
		custom := config.DefaultConfig()
		custom.DefaultPriority = 88
		if err := config.SaveLocalConfig(tigoRoot, custom); err != nil {
			t.Fatal(err)
		}
		chip := footerChipByAction(t, "editor")
		clickSettingsCell(t, g, chip.Start+1, settingsFooterLine)
		if calledPath != filepath.Join(tigoRoot, "config.yaml") || calledRoot != tigoRoot {
			t.Fatalf("editor args = %q,%q", calledPath, calledRoot)
		}
		if settingsState.IsError || settingsState.Working.DefaultPriority != 88 {
			t.Fatalf("editor reload priority=%d error=%v msg=%q", settingsState.Working.DefaultPriority, settingsState.IsError, settingsState.Message)
		}
		if !strings.Contains(settingsState.Message, "Reloaded config from editor") {
			t.Fatalf("editor message = %q", settingsState.Message)
		}

		settingsOpenInEditor = func(string, string) error {
			return os.ErrInvalid
		}
		chip = footerChipByAction(t, "editor")
		clickSettingsCell(t, g, chip.Start+1, settingsFooterLine)
		if !settingsState.IsError || !strings.HasPrefix(settingsState.Message, "Editor failed:") {
			t.Fatalf("editor error message = %q error=%v", settingsState.Message, settingsState.IsError)
		}
	})

	t.Run("save error reported", func(t *testing.T) {
		g, _ := setupSettingsMouseFixture(t)
		file := filepath.Join(t.TempDir(), "not-a-dir")
		if err := os.WriteFile(file, []byte("x"), 0644); err != nil {
			t.Fatal(err)
		}
		tigoRoot = filepath.Join(file, "child")
		chip := footerChipByAction(t, "save")
		clickSettingsCell(t, g, chip.Start+1, settingsFooterLine)
		if !settingsState.IsError || !strings.HasPrefix(settingsState.Message, "Save failed:") {
			t.Fatalf("save error message = %q error=%v", settingsState.Message, settingsState.IsError)
		}
	})
}

func TestSettingsMouseOutsideAndDisabled(t *testing.T) {
	t.Run("blank message footer gaps and out of range no-op", func(t *testing.T) {
		g, _ := setupSettingsMouseFixture(t)
		v, _ := g.View("settings")
		rows := settingsVisibleRows()
		selected := settingsState.Selected
		// Blank line after rows, message line, footer gap, and past end.
		clickSettingsCell(t, g, 1, len(rows))
		if settingsState.Selected != selected || settingsState.InputMode != "" {
			t.Fatal("blank line click changed settings state")
		}
		if settingsFooterLine > 0 {
			// Space between first and second footer chips.
			gap := settingsFooterChips[0].End + 1
			clickSettingsCell(t, g, gap, settingsFooterLine)
			if settingsState.Selected != selected || settingsState.Active == false {
				t.Fatal("footer gap click changed settings state")
			}
			// Click past footer text on the same line.
			clickSettingsCell(t, g, maxXForTest(g), settingsFooterLine)
			if settingsState.Selected != selected || !settingsState.Active {
				t.Fatal("footer outside click changed settings state")
			}
		}
		clickSettingsCell(t, g, 1, len(rows)+10)
		if settingsState.Selected != selected || settingsState.InputMode != "" {
			t.Fatal("out-of-range line click changed settings state")
		}
		if cur := g.CurrentView(); cur == nil || cur.Name() != "settings" {
			t.Fatalf("no-op click changed focus to %v", cur)
		}
		_ = v
	})

	t.Run("mouse disabled keyboard only", func(t *testing.T) {
		oldCfg := cfg
		oldChips, oldLine := settingsFooterChips, settingsFooterLine
		t.Cleanup(func() {
			cfg = oldCfg
			settingsFooterChips, settingsFooterLine = oldChips, oldLine
		})
		g, _ := setupSettingsMouseFixture(t)
		cfg.UI.Mouse = false
		g.Mouse = false
		if err := renderSettings(g); err != nil {
			t.Fatal(err)
		}
		if len(settingsFooterChips) != 0 {
			t.Fatalf("mouse-disabled footer chips = %+v", settingsFooterChips)
		}
		v, _ := g.View("settings")
		line, err := v.Line(settingsFooterLine)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(line, "[") || !strings.Contains(line, "Ctrl+S save") {
			t.Fatalf("mouse-disabled footer = %q", line)
		}
		selected := settingsState.Selected
		idx, _ := settingsRowByKey(t, "show_closed")
		if err := v.SetCursor(1, idx); err != nil {
			t.Fatal(err)
		}
		if err := mouseSettingsLeft(g, v); err != nil {
			t.Fatal(err)
		}
		if settingsState.Selected != selected || settingsState.InputMode != "" {
			t.Fatal("mouse-disabled row click changed state")
		}
		// Keyboard navigation still works.
		if err := settingsDown(g, v); err != nil {
			t.Fatal(err)
		}
		if settingsState.Selected == selected {
			t.Fatal("keyboard navigation stopped working when mouse disabled")
		}
	})
}

func maxXForTest(g *gocui.Gui) int {
	maxX, _ := g.Size()
	return maxX - 1
}
