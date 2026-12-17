# Add configurable keymap with conflict validation

- STATUS: CLOSED
- PRIORITY: 45
- TAGS: config, keymap, ui

Tigo keybindings are hardcoded in internal/ui/keybinds.go. Digo builds a validated keymap from config tables (internal/keymap/keymap.go): per-screen action key lists, defaults for omitted actions, reserved keys, conflict detection, and help that renders the effective bindings.

Add [keys.<view>.<action>] overrides to Tigo config while keeping current defaults. Validate key names and modifiers, reject empty lists and duplicate keys, reject same-key conflicts within a view, keep q/ctrl+c/help reserved appropriately, and apply reloaded bindings on Alt+R. Make the ? help popup use effective bindings and show the active view's shortcuts.

Acceptance criteria:
- Config overrides replace only the named action's keys; omitted actions keep defaults.
- Invalid keys, empty lists, duplicate keys, and within-view conflicts fail with an error naming the table/action and do not leave a half-bound keymap.
- Help popup reflects overrides and filtering by current view.
- Tests cover valid overrides, each validation error, reload behavior, and help output.

Reference: digo internal/keymap/keymap.go, internal/ui/keys.go, internal/ui/screens/help.go and docs/KEYBINDINGS.md.
