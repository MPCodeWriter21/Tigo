// Package keymap stores Tigo's built-in key bindings and applies user
// overrides from the configuration file.
package keymap

import (
	"fmt"
	"sort"
	"strings"
	"unicode/utf8"
)

// Binding is one configurable action for one view.
type Binding struct {
	Action      string
	Description string
	// Defaults are the built-in keys in normalized form.
	Defaults []string
}

// Screen is one configurable keymap: the global keys or one view.
type Screen struct {
	Name     string
	Bindings []Binding
}

func binding(action, description string, keys ...string) Binding {
	return Binding{Action: action, Description: description, Defaults: keys}
}

// screens lists every configurable screen in display order.
var screens = []Screen{
	{Name: "tasks", Bindings: []Binding{
		binding("toggle_status", "Toggle the status of the selected task", " "),
		binding("move_down", "Move down", "down", "j"),
		binding("move_up", "Move up", "up", "k"),
		binding("new_task", "Create a new task", "a", "n"),
		binding("delete_task", "Move the selected task to trash", "d"),
		binding("undo_delete", "Restore the last deleted task from trash", "u"),
		binding("edit_task", "Edit the selected task", "e"),
		binding("show_blame", "Show blame summary", "b"),
		binding("sort", "Sort tasks", "s"),
		binding("first_task", "Move to the top", "g"),
		binding("last_task", "Move to the bottom", "G"),
		binding("copy_task", "Copy the selected task to the clipboard", "y"),
		binding("toggle_show_closed", "Toggle showing closed tasks", "H"),
		binding("reload_tasks", "Reload tasks from disk", "r"),
		binding("clear_search", "Clear the search query", "esc"),
		binding("commit", "Commit changes", "c"),
		binding("git_fetch", "Fetch from remote", "f"),
		binding("git_pull", "Pull commits from remote", "p"),
		binding("git_push", "Push commits to remote", "P"),
		binding("history_back", "Go back in task history", "["),
		binding("history_forward", "Go forward in task history", "]"),
		binding("switch_branch", "Switch git branch", "B"),
		binding("search", "Search tasks", "/"),
		binding("settings", "Open settings", "S"),
		binding("open_task_dir", "Open the directory of the selected task", "o"),
		binding("open_task_file", "Open the selected task in the default editor", "O"),
		binding("show_tigo_dir", "Show the current Tigo directory", "`"),
		binding("focus_logs", "Focus the logs view", "L"),
		binding("open_config", "Open local config", "alt+c"),
		binding("reload_config", "Reload tigo config", "alt+r"),
		binding("focus_details", "Focus the details view", "tab", "enter", "l"),
	}},
	{Name: "details", Bindings: []Binding{
		binding("follow_detail", "Follow the selected detail", " "),
		binding("move_down", "Move down", "down", "j"),
		binding("move_up", "Move up", "up", "k"),
		binding("move_left", "Move left", "left", "h"),
		binding("move_right", "Move right", "right", "l"),
		binding("undo_delete", "Restore the last deleted task from trash", "u"),
		binding("edit_task", "Edit the selected task", "e"),
		binding("show_line_blame", "Show blame for the current line", "b"),
		binding("first_line", "Move to the top", "g"),
		binding("last_line", "Move to the bottom", "G"),
		binding("copy_detail", "Copy the selected detail to the clipboard", "y"),
		binding("copy_line", "Copy the selected line to the clipboard", "Y"),
		binding("commit", "Commit changes", "c"),
		binding("git_fetch", "Fetch from remote", "f"),
		binding("git_pull", "Pull commits from remote", "p"),
		binding("git_push", "Push commits to remote", "P"),
		binding("history_back", "Go back in task history", "["),
		binding("history_forward", "Go forward in task history", "]"),
		binding("switch_branch", "Switch git branch", "B"),
		binding("search", "Search tasks", "/"),
		binding("settings", "Open settings", "S"),
		binding("open_task_dir", "Open the directory of the selected task", "o"),
		binding("open_task_file", "Open the selected task in the default editor", "O"),
		binding("show_tigo_dir", "Show the current Tigo directory", "`"),
		binding("focus_logs", "Focus the logs view", "L"),
		binding("open_config", "Open local config", "alt+c"),
		binding("reload_config", "Reload tigo config", "alt+r"),
		binding("focus_tasks", "Focus the tasks view", "tab", "esc"),
	}},
	{Name: "logs", Bindings: []Binding{
		binding("focus_tasks", "Focus the tasks view", "tab", "esc"),
		binding("focus_details", "Focus the details view", "h", "left"),
		binding("scroll_down", "Scroll down", "down", "j"),
		binding("scroll_up", "Scroll up", "up", "k"),
		binding("scroll_top", "Scroll to the top", "g"),
		binding("scroll_bottom", "Scroll to the bottom", "G"),
		binding("clear_logs", "Clear all log entries", "ctrl+l"),
		binding("commit", "Commit changes", "c"),
		binding("git_fetch", "Fetch from remote", "f"),
		binding("git_pull", "Pull commits from remote", "p"),
		binding("git_push", "Push commits to remote", "P"),
		binding("switch_branch", "Switch git branch", "B"),
		binding("settings", "Open settings", "S"),
		binding("open_config", "Open local config", "alt+c"),
		binding("reload_config", "Reload tigo config", "alt+r"),
	}},
	{Name: "help", Bindings: []Binding{
		binding("scroll_down", "Scroll down", "down", "j"),
		binding("scroll_up", "Scroll up", "up", "k"),
	}},
	{Name: "deleteDialog", Bindings: []Binding{
		binding("confirm_delete", "Confirm deleting the selected task", "enter"),
		binding("cancel_delete", "Cancel deleting the selected task", "esc"),
	}},
	{Name: "sort", Bindings: []Binding{
		binding("sort_by_id", "Sort by task ID", "1"),
		binding("sort_by_priority", "Sort by priority", "2"),
		binding("sort_by_due", "Sort by due-date", "3"),
		binding("sort_by_title", "Sort by title", "4"),
		binding("move_down", "Select next sort option", "j", "down"),
		binding("move_up", "Select previous sort option", "k", "up"),
		binding("apply_sort", "Apply the selected sort option", "enter"),
		binding("close_sort", "Close the sort menu", "esc"),
	}},
	{Name: "search", Bindings: []Binding{
		binding("close_search", "Close the search prompt", "esc"),
		binding("submit_search", "Submit the search query", "enter"),
		binding("previous_search", "Fill the search view with the previous search query", "up"),
	}},
	{Name: "commitSubject", Bindings: []Binding{
		binding("submit_commit", "Submit the commit message", "enter"),
		binding("focus_commit_body", "Switch to the commit description field", "tab"),
		binding("close_commit", "Close the commit dialog", "esc"),
	}},
	{Name: "commitBody", Bindings: []Binding{
		binding("submit_commit", "Submit the commit message", "shift+enter"),
		binding("focus_files", "Switch to the file list", "tab"),
		binding("close_commit", "Close the commit dialog", "esc"),
	}},
	{Name: "commitFiles", Bindings: []Binding{
		binding("submit_commit", "Submit the commit message", "enter"),
		binding("toggle_file", "Toggle file selection", " "),
		binding("focus_subject", "Switch to the commit message field", "tab"),
		binding("scroll_down", "Scroll down", "j", "down"),
		binding("scroll_up", "Scroll up", "k", "up"),
		binding("scroll_top", "Scroll to the top", "g"),
		binding("scroll_bottom", "Scroll to the bottom", "G"),
		binding("close_commit", "Close the commit dialog", "esc"),
	}},
	{Name: "branches", Bindings: []Binding{
		binding("switch_branch", "Switch to the selected branch", "enter"),
		binding("close_branches", "Close the branch switcher", "esc"),
		binding("move_down", "Select next branch", "j", "down"),
		binding("move_up", "Select previous branch", "k", "up"),
		binding("first_branch", "Go to first branch", "g"),
		binding("last_branch", "Go to last branch", "G"),
	}},
	{Name: "global", Bindings: []Binding{
		binding("help", "Show help / keybindings", "?", "alt+?"),
		binding("command_palette", "Open command palette", ":"),
		binding("quit", "Quit the application", "q", "ctrl+c"),
	}},
}

// Map is an effective keymap. The zero value uses the built-in defaults.
type Map struct {
	screens   map[string]map[string][]string
	overrides int
}

// Default returns the built-in keymap.
func Default() Map {
	built := Map{
		screens: make(map[string]map[string][]string, len(screens)),
	}
	for _, screen := range screens {
		built.screens[screen.Name] = make(map[string][]string, len(screen.Bindings))
		for _, binding := range screen.Bindings {
			built.screens[screen.Name][binding.Action] = append([]string(nil), binding.Defaults...)
		}
	}
	return built
}

// Build applies overrides on top of the defaults. A nil or empty override map
// returns the defaults. Unknown screens and actions, invalid key names, empty
// binding lists, duplicate keys, within-view conflicts, and keys reserved by
// the global keymap are rejected.
func Build(overrides map[string]map[string][]string) (Map, error) {
	built := Default()
	if len(overrides) > 0 {
		names := make([]string, 0, len(overrides))
		for name := range overrides {
			names = append(names, name)
		}
		sort.Strings(names)
		for _, name := range names {
			screen, ok := findScreen(name)
			if !ok {
				return Map{}, fmt.Errorf("keys.%s: unknown view; valid views are %s", name, strings.Join(Screens(), ", "))
			}
			actions := overrides[name]
			actionNames := make([]string, 0, len(actions))
			for action := range actions {
				actionNames = append(actionNames, action)
			}
			sort.Strings(actionNames)
			for _, action := range actionNames {
				keys := actions[action]
				if _, ok := findBinding(screen, action); !ok {
					return Map{}, fmt.Errorf("keys.%s.%s: unknown action; see docs/KEYBINDINGS.md", name, action)
				}
				if len(keys) == 0 {
					return Map{}, fmt.Errorf("keys.%s.%s: at least one key is required", name, action)
				}
				normalized := make([]string, 0, len(keys))
				seen := make(map[string]struct{}, len(keys))
				for _, key := range keys {
					value, err := Normalize(key)
					if err != nil {
						return Map{}, fmt.Errorf("keys.%s.%s: %w", name, action, err)
					}
					if _, duplicate := seen[value]; duplicate {
						return Map{}, fmt.Errorf("keys.%s.%s: key %q is listed twice", name, action, DisplayKey(value))
					}
					seen[value] = struct{}{}
					normalized = append(normalized, value)
				}
				built.screens[name][action] = normalized
				built.overrides++
			}
		}
	}

	if err := built.validate(); err != nil {
		return Map{}, err
	}
	return built, nil
}

// validate rejects collisions inside a screen and keys reserved by the global
// keymap or by ctrl+c.
func (m Map) validate() error {
	globalOwners := make(map[string]string)
	for _, binding := range screenByName("global").Bindings {
		for _, key := range m.keysFor("global", binding.Action) {
			globalOwners[key] = binding.Action
			if key == "ctrl+c" && binding.Action != "quit" {
				return fmt.Errorf("keys.global.%s: key %q always quits; bind it only to keys.global.quit", binding.Action, DisplayKey(key))
			}
		}
	}
	for _, screen := range screens {
		owners := make(map[string]string, len(screen.Bindings))
		for _, binding := range screen.Bindings {
			for _, key := range m.keysFor(screen.Name, binding.Action) {
				if previous, clash := owners[key]; clash && previous != binding.Action {
					return fmt.Errorf("keys.%s.%s: key %q conflicts with keys.%s.%s",
						screen.Name, binding.Action, DisplayKey(key), screen.Name, previous)
				}
				owners[key] = binding.Action
				if key == "ctrl+c" && (screen.Name != "global" || binding.Action != "quit") {
					return fmt.Errorf("keys.%s.%s: key %q always quits; bind it only to keys.global.quit",
						screen.Name, binding.Action, DisplayKey(key))
				}
				if screen.Name == "global" {
					continue
				}
				if action, reserved := globalOwners[key]; reserved {
					return fmt.Errorf("keys.%s.%s: key %q is reserved by keys.global.%s",
						screen.Name, binding.Action, DisplayKey(key), action)
				}
			}
		}
	}
	return nil
}

func (m Map) keysFor(screen, action string) []string {
	if effective, ok := m.screens[screen]; ok {
		if keys, ok := effective[action]; ok {
			return keys
		}
	}
	if binding, ok := findBindingByScreen(screen, action); ok {
		return binding.Defaults
	}
	return nil
}

// Keys returns the effective keys for one action, in configuration order.
func (m Map) Keys(screen, action string) []string {
	return append([]string(nil), m.keysFor(screen, action)...)
}

// Bindings returns the effective bindings for one screen.
func (m Map) Bindings(screen string) []Binding {
	declared, ok := findScreen(screen)
	if !ok {
		return nil
	}
	result := make([]Binding, 0, len(declared.Bindings))
	for _, binding := range declared.Bindings {
		result = append(result, Binding{
			Action:      binding.Action,
			Description: binding.Description,
			Defaults:    m.Keys(screen, binding.Action),
		})
	}
	return result
}

// Overrides reports how many actions were replaced by the configuration.
func (m Map) Overrides() int { return m.overrides }

// Screens lists the configurable screen names.
func Screens() []string {
	names := make([]string, 0, len(screens))
	for _, screen := range screens {
		names = append(names, screen.Name)
	}
	return names
}

// Normalize validates one key name and returns its canonical form. "space" is
// accepted as an alias for the space bar and normalized to " ".
func Normalize(key string) (string, error) {
	trimmed := strings.TrimSpace(key)
	if trimmed == "" {
		return "", fmt.Errorf("key %q is empty", key)
	}
	if trimmed == "space" {
		return " ", nil
	}
	if validKeyName(trimmed) {
		return trimmed, nil
	}
	for _, prefix := range []string{"ctrl+", "alt+", "shift+"} {
		if !strings.HasPrefix(trimmed, prefix) {
			continue
		}
		rest := strings.TrimPrefix(trimmed, prefix)
		if !validKeyName(rest) || rest == " " {
			break
		}
		if prefix == "ctrl+" && (len(rest) != 1 || rest[0] < 'a' || rest[0] > 'z') {
			break
		}
		return trimmed, nil
	}
	return "", fmt.Errorf("key %q is not a valid key name", key)
}

// validKeyName reports whether name is a named key or a single printable rune.
func validKeyName(name string) bool {
	if _, ok := namedKeys[name]; ok {
		return true
	}
	r, size := utf8.DecodeRuneInString(name)
	return size == len(name) && r >= 0x20 && r != utf8.RuneError
}

var namedKeys = map[string]struct{}{
	"enter": {}, "esc": {}, "tab": {}, "backspace": {}, "delete": {},
	"insert": {}, "home": {}, "end": {}, "pgup": {}, "pgdown": {},
	"up": {}, "down": {}, "left": {}, "right": {},
	"f1": {}, "f2": {}, "f3": {}, "f4": {}, "f5": {}, "f6": {},
	"f7": {}, "f8": {}, "f9": {}, "f10": {}, "f11": {}, "f12": {},
}

// DisplayKey formats a normalized key for help and error messages.
func DisplayKey(key string) string {
	if key == " " {
		return "space"
	}
	return key
}

func findScreen(name string) (Screen, bool) {
	for _, screen := range screens {
		if screen.Name == name {
			return screen, true
		}
	}
	return Screen{}, false
}

func screenByName(name string) Screen {
	screen, _ := findScreen(name)
	return screen
}

func findBinding(screen Screen, action string) (Binding, bool) {
	for _, binding := range screen.Bindings {
		if binding.Action == action {
			return binding, true
		}
	}
	return Binding{}, false
}

func findBindingByScreen(screen, action string) (Binding, bool) {
	declared, ok := findScreen(screen)
	if !ok {
		return Binding{}, false
	}
	return findBinding(declared, action)
}
