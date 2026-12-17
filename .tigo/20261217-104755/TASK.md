# Add in-TUI settings screen for configuration

- STATUS: CLOSED
- PRIORITY: 60
- TAGS: config, settings, ui

Tigo can only open the local config in $EDITOR (Alt+C) and reload it (Alt+R). Digo provides an in-app Settings screen with grouped/collapsible fields, search with /, inline validation, save, reset-to-defaults without saving, revert, and external-editor reload.

Add a Settings view/dialog for Tigo config (default_priority, sort_by, show_closed, frame_style, due_color_enabled, tag_sort_order, theme, and keymap summary). Validate values inline without closing on error. Save atomically to the local .tigo/config.yaml. Provide save, revert, load-defaults, and open-in-editor actions; apply safe changes live where possible.

Acceptance criteria:
- Settings can be opened from the TUI and edited without leaving the app.
- Invalid values stay visible with a clear message and are never saved.
- Save writes local config atomically; revert restores last saved values; defaults reset the form without saving.
- Updated options apply to the running UI where safe (theme, frame style, sorting, colors).
- Tests cover validation, save/revert/defaults, and YAML round-tripping.

Reference: digo internal/ui/screens/settings.go, settings_editor_test.go and docs/CONFIGURATION.md.
