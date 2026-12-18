package ui

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/MPCodeWriter21/Tigo/internal/keymap"
)

func TestKeymapActionsHaveHandlersAndConvertKeys(t *testing.T) {
	effective := keymap.Default()
	for _, screen := range keymap.Screens() {
		handlers := keyHandlers[screen]
		if handlers == nil {
			t.Fatalf("screen %q has no handler table", screen)
		}
		bindings := effective.Bindings(screen)
		actions := make(map[string]bool, len(bindings))
		for _, binding := range bindings {
			actions[binding.Action] = true
			if handlers[binding.Action] == nil {
				t.Errorf("screen %q action %q has no handler", screen, binding.Action)
			}
			for _, key := range binding.Defaults {
				if _, _, err := keyToGocui(key); err != nil {
					t.Errorf("screen %q action %q key %q: %v", screen, binding.Action, key, err)
				}
			}
		}
		for action := range handlers {
			if !actions[action] {
				t.Errorf("screen %q has handler for unknown action %q", screen, action)
			}
		}
	}
}

func TestHelpEntriesFilterByViewAndReflectOverrides(t *testing.T) {
	effective, err := keymap.Build(map[string]map[string][]string{
		"tasks":   {"move_down": {"x"}},
		"details": {"move_down": {"z"}},
	})
	if err != nil {
		t.Fatal(err)
	}

	tasksEntries := helpEntriesFor("tasks", effective)
	var foundX, foundQuit, foundDetailsOnly bool
	for _, entry := range tasksEntries {
		if entry.description == "Move down" {
			foundX = slices.Equal(entry.keys, []string{"x"})
		}
		if entry.description == "Quit the application" {
			foundQuit = slices.Equal(entry.keys, []string{"q", "ctrl+c"})
		}
		if entry.description == "Follow the selected detail" {
			foundDetailsOnly = true
		}
	}
	if !foundX {
		t.Fatalf("tasks help entries missing overridden move_down: %+v", tasksEntries)
	}
	if !foundQuit {
		t.Fatalf("tasks help entries missing global quit: %+v", tasksEntries)
	}
	if foundDetailsOnly {
		t.Fatal("tasks help entries leaked details-only shortcut")
	}

	message, _ := buildHelpMessage(tasksEntries)
	if !strings.Contains(message, activeTheme.HelpKey.Render("x")) || !strings.Contains(message, "Move down") {
		t.Fatalf("help output missing effective override:\n%s", message)
	}
	if strings.Contains(message, "Follow the selected detail") || strings.Contains(message, activeTheme.HelpKey.Render("z")) {
		t.Fatalf("help output leaked details shortcut:\n%s", message)
	}

	detailsEntries := helpEntriesFor("details", effective)
	var foundZ, foundFollow bool
	for _, entry := range detailsEntries {
		if entry.description == "Move down" && slices.Equal(entry.keys, []string{"z"}) {
			foundZ = true
		}
		if entry.description == "Follow the selected detail" {
			foundFollow = true
		}
	}
	if !foundZ || !foundFollow {
		t.Fatalf("details help entries = %+v, want z move_down and follow detail", detailsEntries)
	}
}

func TestDisplayKeyNames(t *testing.T) {
	cases := map[string]string{
		" ":           "<space>",
		"down":        "↓",
		"alt+c":       "Alt+c",
		"shift+enter": "Shift+<enter>",
		"ctrl+c":      "<ctrl+c>",
		"q":           "q",
	}
	for input, want := range cases {
		if got := displayKeyName(input); got != want {
			t.Errorf("displayKeyName(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestPrepareConfigReload(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("APPDATA", filepath.Join(home, ".config"))
	t.Setenv("USERPROFILE", home)
	root := t.TempDir()
	configPath := filepath.Join(root, "config.yaml")

	writeConfig := func(content string) {
		t.Helper()
		if err := os.WriteFile(configPath, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}

	writeConfig("keys:\n  tasks:\n    move_down: [x]\n")
	conf, err := prepareConfigReload(root)
	if err != nil {
		t.Fatalf("prepareConfigReload valid: %v", err)
	}
	effective, err := keymap.Build(conf.Keys)
	if err != nil {
		t.Fatal(err)
	}
	if got := effective.Keys("tasks", "move_down"); !slices.Equal(got, []string{"x"}) {
		t.Fatalf("reloaded tasks.move_down = %v, want [x]", got)
	}
	activeKeymap = effective
	t.Cleanup(func() { activeKeymap = keymap.Default() })

	// Reloading an invalid config fails and leaves the current keymap intact.
	writeConfig("keys:\n  tasks:\n    move_down: [k]\n")
	if _, err := prepareConfigReload(root); err == nil || !strings.Contains(err.Error(), "keys.tasks.move_down") {
		t.Fatalf("prepareConfigReload invalid error = %v, want keys.tasks.move_down", err)
	}
	if got := activeKeymap.Keys("tasks", "move_down"); !slices.Equal(got, []string{"x"}) {
		t.Fatalf("current keymap changed after failed reload: %v", got)
	}

	// A later valid reload applies the new binding.
	writeConfig("keys:\n  tasks:\n    move_down: [w]\n")
	conf, err = prepareConfigReload(root)
	if err != nil {
		t.Fatalf("prepareConfigReload second valid: %v", err)
	}
	effective, err = keymap.Build(conf.Keys)
	if err != nil {
		t.Fatal(err)
	}
	if got := effective.Keys("tasks", "move_down"); !slices.Equal(got, []string{"w"}) {
		t.Fatalf("second reload tasks.move_down = %v, want [w]", got)
	}
}
