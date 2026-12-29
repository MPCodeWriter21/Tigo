# Changelog

All notable changes to Tigo are documented in this file. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and releases use
[Semantic Versioning](https://semver.org/).

## [1.2.2] - 2026-12-29

### Added

- Command palette theme switching (`Theme: <name>` for all available themes)
  plus mouse-support and task-watcher toggles; changes apply and save local
  configuration.

### Changed

- Restored the original Tigo 1.0/1.1 ANSI terminal color scheme as the default
  `classic` theme; `digo-dark` remains available as a named theme.
- Updated indirect dependency `golang.org/x/text` from 0.3.3 to 0.3.8.

### Fixed

- Clicking empty space or an empty task list inside the Tasks view now focuses
  that view while preserving the current task selection.

## [1.2.1] - 2026-12-28

### Fixed

- Removed the local `replace` directive for the gocui fork by vendoring the fork
  as `internal/gocui`. This restores `go install
  github.com/MPCodeWriter21/Tigo/cmd/tigo@v1.2.1` and normal Go module
  consumption.

## [1.2.0] - 2026-12-28

### Added

- In-TUI Settings screen (`S`) with validation, atomic save, revert/defaults,
  external config editing, mouse support, and a theme picker with live preview.
- Named built-in themes and custom TOML palettes under `ui.theme_dir`.
- Configurable, validated per-view keymap overrides under `keys`.
- Searchable help browser (`?`) with view tabs, Global section, live filtering,
  paging, mouse support, and executable command rows.
- Minimal keyboard-first command palette (`:`), configurable as
  `keys.global.command_palette`, for running common commands.
- Full mouse support with `ui.mouse` opt-out: action-bar chips, task selection
  and double-click edit, context menus with hover, field-aware details menus,
  editable-field caret placement, settings and dialog controls, autocomplete,
  help/palette interactions, wheel routing, and modal background blocking.
- Configurable automatic task file watcher (`ui.watch`, `ui.watch_interval`)
  that refreshes the list after external task edits, creates, and deletes.
- Recoverable task deletion using a project-local `.trash/` store and
  `tigo -c undo [id]`; permanent deletion requires `--permanent --yes`.
- Versioned CLI JSON contract (`tigo.cli/v1`) for `--json` / `--format json`,
  plus `create --print-id`.
- CLI edit options `--add-tag`, `--remove-tag`, `--append-description`, and
  `--description-file`.
- `--root`, positional root resolution, and `TIGO_ROOT` support, with strict
  validation of explicit stores and parent-directory `.tigo` discovery.
- Partial task-ID matching for CLI commands, custom status support in CLI/TUI,
  and task-ID matching in CLI search.

### Changed

- Details view supports right-click Copy/Edit menus with wrapped and scrolled
  caret mapping; left-click link behavior is preserved.
- Help popup click handling now retains content clicks; it has an explicit Close
  control, tab/search UI, and origin cursor/origin restoration.
- Settings theme row now opens a selectable option list instead of a text input.
- Task writes are atomic and protected by per-task locks; concurrent task
  creation reserves IDs atomically.
- CLI failures exit non-zero; JSON output is emitted only on success.
- Status-filtered CLI defaults include custom statuses except `CLOSED`.
- Due dates are interpreted in local time and `--due ""` clears them.

### Fixed

- Passive mouse motion no longer changes view cursors, carets, selections,
  highlights, or scroll origins.
- Delete confirmation is click-safe with ANSI/Unicode display-column hitboxes
  and never confirms on empty/error lines.
- Modal dialogs and popups block background clicks and wheel events; nested
  message boxes restore focus and cursor state.
- Action-bar chip hitboxes align with search-count prefixes, styling, and narrow
  terminal clipping.
- Context-menu actions target the captured task/field and safely no-op when the
  target disappears; Copy uses clean task content.
- Autocomplete outside clicks dismiss stale popups without modifying editor
  text.
- Task metadata parsing is limited to the TASK.md header block; descriptions
  containing metadata-like lines are preserved.
- Non-ID task directories are ignored during discovery.
- Tags are aggregated case-insensitively and deduplicated on create/edit.
- Overdue tasks are excluded from `next` and from `stats` overdue counts for
  closed tasks.
