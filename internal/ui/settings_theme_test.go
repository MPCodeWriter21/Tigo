package ui

import (
	"strings"
	"testing"

	"github.com/awesome-gocui/gocui"

	"github.com/MPCodeWriter21/Tigo/internal/config"
	"github.com/MPCodeWriter21/Tigo/internal/ui/theme"
)

func openThemeSelectForTest(t *testing.T, g *gocui.Gui) {
	t.Helper()
	idx, row := settingsRowByKey(t, "theme")
	if row.Spec.Kind != config.SettingTheme {
		t.Fatalf("theme setting kind = %v, want SettingTheme", row.Spec.Kind)
	}
	settingsState.Selected = idx
	if err := settingsActivate(g, nil); err != nil {
		t.Fatal(err)
	}
	if cur := g.CurrentView(); cur == nil || cur.Name() != "settingsTheme" {
		t.Fatalf("theme activation focus = %v, want settingsTheme", cur)
	}
	if settingsState.InputMode != "" {
		t.Fatalf("theme activation opened text input mode %q", settingsState.InputMode)
	}
	if _, err := g.View("settingsInput"); err == nil {
		t.Fatal("theme activation created settingsInput")
	}
}

func TestSettingsThemeSelectorShowsOptionsAndApplies(t *testing.T) {
	t.Cleanup(theme.ResetRegistry)
	theme.ResetRegistry()
	theme.Register(theme.Palette{Name: "my-custom-theme"})

	g, _ := setupSettingsMouseFixture(t)
	openThemeSelectForTest(t, g)
	v, err := g.View("settingsTheme")
	if err != nil {
		t.Fatal(err)
	}
	if len(settingsThemeChoices) < len(theme.Names()) {
		t.Fatalf("theme choices = %v, want all registered themes %v", settingsThemeChoices, theme.Names())
	}
	buf := v.Buffer()
	for _, want := range []string{"default", "digo-dark", "dracula", "my-custom-theme"} {
		if !strings.Contains(buf, want) {
			t.Fatalf("theme selector missing option %q in %q", want, buf)
		}
	}
	// Current config value "default" is selected and marked.
	if settingsThemeChoices[settingsThemeSelected] != "default" {
		t.Fatalf("initial selected theme = %q, want default", settingsThemeChoices[settingsThemeSelected])
	}
	if line, _ := v.Line(0); !strings.Contains(line, "> default") {
		t.Fatalf("selected theme row = %q, want > default", line)
	}
	// Navigation updates selection without applying.
	settingsThemeDown(g, v)
	if settingsThemeSelected != 1 || settingsState.Working.Theme != "default" {
		t.Fatalf("after down selected=%d theme=%q", settingsThemeSelected, settingsState.Working.Theme)
	}
	settingsThemeUp(g, v)
	if settingsThemeSelected != 0 {
		t.Fatalf("after up selected=%d, want 0", settingsThemeSelected)
	}
	// Choose dracula.
	draculaIdx := -1
	for i, opt := range settingsThemeChoices {
		if opt == "dracula" {
			draculaIdx = i
			break
		}
	}
	if draculaIdx < 0 {
		t.Fatal("dracula option missing")
	}
	for settingsThemeSelected < draculaIdx {
		if err := settingsThemeDown(g, v); err != nil {
			t.Fatal(err)
		}
	}
	if err := settingsThemeChoose(g, v); err != nil {
		t.Fatal(err)
	}
	if settingsState.Working.Theme != "dracula" || cfg.Theme != "dracula" {
		t.Fatalf("chosen theme working=%q cfg=%q, want dracula", settingsState.Working.Theme, cfg.Theme)
	}
	if settingsState.IsError || settingsState.Message != "theme = dracula" {
		t.Fatalf("theme message = %q error=%v", settingsState.Message, settingsState.IsError)
	}
	if _, err := g.View("settingsTheme"); err == nil {
		t.Fatal("settingsTheme view remains after choose")
	}
	if cur := g.CurrentView(); cur == nil || cur.Name() != "settings" {
		t.Fatalf("focus after theme choose = %v, want settings", cur)
	}
	_, row := settingsRowByKey(t, "theme")
	if row.Value != "dracula" {
		t.Fatalf("settings row theme value = %q, want dracula", row.Value)
	}
}

func TestSettingsThemeSelectorMouseWheelCancelAndDisabled(t *testing.T) {
	t.Run("click option applies", func(t *testing.T) {
		g, _ := setupSettingsMouseFixture(t)
		idx, _ := settingsRowByKey(t, "theme")
		clickSettingsCell(t, g, 2, idx)
		if cur := g.CurrentView(); cur == nil || cur.Name() != "settingsTheme" {
			t.Fatalf("clicking theme row opened %v, want settingsTheme", cur)
		}
		v, err := g.View("settingsTheme")
		if err != nil {
			t.Fatal(err)
		}
		draculaIdx := -1
		for i, opt := range settingsThemeChoices {
			if opt == "dracula" {
				draculaIdx = i
				break
			}
		}
		if draculaIdx < 0 {
			t.Fatal("dracula option missing")
		}
		if err := v.SetCursor(0, draculaIdx); err != nil {
			t.Fatal(err)
		}
		if err := mouseSettingsThemeLeft(g, v); err != nil {
			t.Fatal(err)
		}
		if settingsState.Working.Theme != "dracula" || cfg.Theme != "dracula" {
			t.Fatalf("mouse theme choice working=%q cfg=%q", settingsState.Working.Theme, cfg.Theme)
		}
		if cur := g.CurrentView(); cur == nil || cur.Name() != "settings" {
			t.Fatalf("focus after mouse choose = %v", cur)
		}
	})

	t.Run("wheel moves selection and cancel keeps value", func(t *testing.T) {
		g, _ := setupSettingsMouseFixture(t)
		openThemeSelectForTest(t, g)
		v, _ := g.View("settingsTheme")
		if err := handleMouseWheel(g, v, 1); err != nil {
			t.Fatal(err)
		}
		if settingsThemeSelected != 1 {
			t.Fatalf("wheel selected = %d, want 1", settingsThemeSelected)
		}
		if settingsState.Working.Theme != "default" {
			t.Fatalf("wheel applied theme early: %q", settingsState.Working.Theme)
		}
		if line, _ := v.Line(1); !strings.Contains(line, "> ") {
			t.Fatalf("wheel selection row = %q, want selected marker", line)
		}
		if err := settingsThemeCancel(g, v); err != nil {
			t.Fatal(err)
		}
		if settingsState.Working.Theme != "default" {
			t.Fatalf("cancel changed theme to %q", settingsState.Working.Theme)
		}
		if _, err := g.View("settingsTheme"); err == nil {
			t.Fatal("cancel left settingsTheme view")
		}
		if cur := g.CurrentView(); cur == nil || cur.Name() != "settings" {
			t.Fatalf("focus after cancel = %v", cur)
		}
	})

	t.Run("mouse disabled", func(t *testing.T) {
		g, _ := setupSettingsMouseFixture(t)
		cfg.UI.Mouse = false
		g.Mouse = false
		openThemeSelectForTest(t, g)
		v, _ := g.View("settingsTheme")
		draculaIdx := -1
		for i, opt := range settingsThemeChoices {
			if opt == "dracula" {
				draculaIdx = i
				break
			}
		}
		if err := v.SetCursor(0, draculaIdx); err != nil {
			t.Fatal(err)
		}
		if err := mouseSettingsThemeLeft(g, v); err != nil {
			t.Fatal(err)
		}
		if settingsState.Working.Theme != "default" || len(settingsThemeChoices) == 0 {
			t.Fatalf("disabled mouse changed theme=%q", settingsState.Working.Theme)
		}
		// Keyboard selection and activation still work.
		want := settingsThemeChoices[1]
		if err := settingsThemeDown(g, v); err != nil {
			t.Fatal(err)
		}
		if err := settingsThemeChoose(g, v); err != nil {
			t.Fatal(err)
		}
		if settingsState.Working.Theme != want {
			t.Fatalf("keyboard theme choice = %q, want %q", settingsState.Working.Theme, want)
		}
	})
}
