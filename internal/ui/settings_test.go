package ui

import (
	"testing"

	"github.com/MPCodeWriter21/Tigo/internal/config"
)

func TestSettingsRowsGroupsAndSearch(t *testing.T) {
	old := settingsState
	t.Cleanup(func() { settingsState = old })

	cfg := config.DefaultConfig()
	settingsState = settingsStateType{
		Active:    true,
		Saved:     cfg.Clone(),
		Working:   cfg.Clone(),
		Collapsed: map[string]bool{},
	}
	rows := settingsVisibleRows()
	groups := map[string]bool{}
	for _, row := range rows {
		if row.Header {
			groups[row.Group] = true
		}
	}
	for _, want := range []string{"General", "Appearance", "Input", "Keys"} {
		if !groups[want] {
			t.Fatalf("settings rows missing group %q", want)
		}
	}

	settingsState.Collapsed["General"] = true
	rows = settingsVisibleRows()
	for _, row := range rows {
		if row.Spec.Key == "sort_by" {
			t.Fatal("collapsed General group still showed sort_by")
		}
	}

	settingsState.Collapsed = map[string]bool{}
	settingsState.Search = "theme"
	rows = settingsVisibleRows()
	foundTheme, foundThemeDir := false, false
	for _, row := range rows {
		if row.Header {
			continue
		}
		switch row.Spec.Key {
		case "theme":
			foundTheme = true
		case "ui.theme_dir":
			foundThemeDir = true
		default:
			t.Fatalf("search rows include %q, want only theme settings", row.Spec.Key)
		}
	}
	if !foundTheme || !foundThemeDir {
		t.Fatalf("search for theme found theme=%v theme_dir=%v, want both", foundTheme, foundThemeDir)
	}
}
