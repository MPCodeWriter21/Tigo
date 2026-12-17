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
	foundTheme := false
	for _, row := range rows {
		if row.Header {
			continue
		}
		if row.Spec.Key != "theme" {
			t.Fatalf("search rows include %q, want only theme", row.Spec.Key)
		}
		foundTheme = true
	}
	if !foundTheme {
		t.Fatal("search for theme found no setting row")
	}
}
