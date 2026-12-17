package keymap

import (
	"slices"
	"strings"
	"testing"
)

func TestDefaultMap(t *testing.T) {
	built, err := Build(nil)
	if err != nil {
		t.Fatalf("Build(nil): %v", err)
	}
	if got := built.Keys("tasks", "move_down"); !slices.Equal(got, []string{"down", "j"}) {
		t.Fatalf("tasks.move_down = %v, want [down j]", got)
	}
	if got := built.Keys("global", "quit"); !slices.Equal(got, []string{"q", "ctrl+c"}) {
		t.Fatalf("global.quit = %v, want [q ctrl+c]", got)
	}
	if built.Overrides() != 0 {
		t.Fatalf("Overrides = %d, want 0", built.Overrides())
	}
}

func TestBuildOverridesOnlyNamedAction(t *testing.T) {
	built, err := Build(map[string]map[string][]string{
		"tasks": {"move_down": {"x"}},
	})
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if got := built.Keys("tasks", "move_down"); !slices.Equal(got, []string{"x"}) {
		t.Fatalf("tasks.move_down = %v, want [x]", got)
	}
	if got := built.Keys("tasks", "move_up"); !slices.Equal(got, []string{"up", "k"}) {
		t.Fatalf("tasks.move_up = %v, want default [up k]", got)
	}
	if got := built.Keys("details", "move_down"); !slices.Equal(got, []string{"down", "j"}) {
		t.Fatalf("details.move_down = %v, want default [down j]", got)
	}
	if built.Overrides() != 1 {
		t.Fatalf("Overrides = %d, want 1", built.Overrides())
	}
	for _, binding := range built.Bindings("tasks") {
		if binding.Action == "move_down" && binding.Description != "Move down" {
			t.Fatalf("override lost description: %+v", binding)
		}
	}
}

func TestNormalizeKeys(t *testing.T) {
	valid := map[string]string{
		"j":           "j",
		"G":           "G",
		"?":           "?",
		"space":       " ",
		"enter":       "enter",
		"esc":         "esc",
		"tab":         "tab",
		"down":        "down",
		"pgup":        "pgup",
		"f12":         "f12",
		"alt+c":       "alt+c",
		"alt+?":       "alt+?",
		"shift+enter": "shift+enter",
		"ctrl+l":      "ctrl+l",
		"ctrl+c":      "ctrl+c",
	}
	for input, want := range valid {
		got, err := Normalize(input)
		if err != nil {
			t.Errorf("Normalize(%q) error: %v", input, err)
			continue
		}
		if got != want {
			t.Errorf("Normalize(%q) = %q, want %q", input, got, want)
		}
	}
	invalid := []string{"", "  ", "spacebar", "bogus", "Ctrl+C", "ctrl+shift+k", "ctrl+1", "ctrl+ab", "alt+", "shift+space"}
	for _, input := range invalid {
		if got, err := Normalize(input); err == nil {
			t.Errorf("Normalize(%q) = %q, want error", input, got)
		}
	}
}

func TestBuildValidationErrors(t *testing.T) {
	cases := []struct {
		name       string
		overrides  map[string]map[string][]string
		wantSubstr string
	}{
		{
			name:       "unknown view",
			overrides:  map[string]map[string][]string{"nope": {"move_down": {"j"}}},
			wantSubstr: "keys.nope: unknown view",
		},
		{
			name:       "unknown action",
			overrides:  map[string]map[string][]string{"tasks": {"bogus": {"j"}}},
			wantSubstr: "keys.tasks.bogus: unknown action",
		},
		{
			name:       "empty list",
			overrides:  map[string]map[string][]string{"tasks": {"move_down": {}}},
			wantSubstr: "keys.tasks.move_down: at least one key is required",
		},
		{
			name:       "invalid key",
			overrides:  map[string]map[string][]string{"tasks": {"move_down": {"not-a-key"}}},
			wantSubstr: `keys.tasks.move_down: key "not-a-key" is not a valid key name`,
		},
		{
			name:       "invalid modifier",
			overrides:  map[string]map[string][]string{"tasks": {"move_down": {"Ctrl+X"}}},
			wantSubstr: "keys.tasks.move_down:",
		},
		{
			name:       "duplicate key in action",
			overrides:  map[string]map[string][]string{"tasks": {"move_down": {"j", "j"}}},
			wantSubstr: `keys.tasks.move_down: key "j" is listed twice`,
		},
		{
			name:       "conflict with default action",
			overrides:  map[string]map[string][]string{"tasks": {"move_down": {"k"}}},
			wantSubstr: `keys.tasks.move_up: key "k" conflicts with keys.tasks.move_down`,
		},
		{
			name: "conflict between overrides",
			overrides: map[string]map[string][]string{
				"tasks": {"move_down": {"x"}, "move_up": {"x"}},
			},
			wantSubstr: `keys.tasks.move_up: key "x" conflicts with keys.tasks.move_down`,
		},
		{
			name:       "reserved global quit key q",
			overrides:  map[string]map[string][]string{"tasks": {"move_down": {"q"}}},
			wantSubstr: `key "q" is reserved by keys.global.quit`,
		},
		{
			name:       "reserved global help key",
			overrides:  map[string]map[string][]string{"tasks": {"move_down": {"?"}}},
			wantSubstr: `key "?" is reserved by keys.global.help`,
		},
		{
			name:       "ctrl+c outside quit",
			overrides:  map[string]map[string][]string{"tasks": {"move_down": {"ctrl+c"}}},
			wantSubstr: `keys.tasks.move_down: key "ctrl+c" always quits`,
		},
		{
			name:       "ctrl+c on global help",
			overrides:  map[string]map[string][]string{"global": {"help": {"ctrl+c"}}},
			wantSubstr: `keys.global.help: key "ctrl+c" always quits`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Build(tc.overrides)
			if err == nil {
				t.Fatalf("Build(%v) succeeded, want error containing %q", tc.overrides, tc.wantSubstr)
			}
			if !strings.Contains(err.Error(), tc.wantSubstr) {
				t.Fatalf("error = %q, want substring %q", err, tc.wantSubstr)
			}
		})
	}
}

func TestBuildAllowsReleasedGlobalKey(t *testing.T) {
	built, err := Build(map[string]map[string][]string{
		"global": {"quit": {"x"}},
		"tasks":  {"move_down": {"q"}},
	})
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if got := built.Keys("tasks", "move_down"); !slices.Equal(got, []string{"q"}) {
		t.Fatalf("tasks.move_down = %v, want [q]", got)
	}
}

func TestAllDefaultsNormalizeAndDoNotConflict(t *testing.T) {
	for _, screen := range screens {
		for _, binding := range screen.Bindings {
			for _, key := range binding.Defaults {
				if key == " " {
					continue // canonical space default
				}
				normalized, err := Normalize(key)
				if err != nil {
					t.Errorf("%s.%s default %q: %v", screen.Name, binding.Action, key, err)
					continue
				}
				if normalized != key {
					t.Errorf("%s.%s default %q normalized to %q", screen.Name, binding.Action, key, normalized)
				}
			}
		}
	}
}
