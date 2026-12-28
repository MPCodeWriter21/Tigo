Tigo
====

TODO/Task management program written in Go, featuring a Terminal User Interface (TUI).

https://github.com/user-attachments/assets/a7a52e12-5e93-424e-9e98-2c85e4cd55ed

Features
--------

- **Store Tasks Locally**: Keeps tasks as `TASK.md` files within structured
  directories (`YYYYMMDD-HHmmss`). Portable, grep-able, and git-friendly.
- **TUI interface**: Uses `awesome-gocui/gocui` for a responsive and intuitive
  three-panel layout (tasks list, details, logs).
- **Git Integration**: Tracks session changes and provides a commit dialog with
  auto-filled messages.
- **Git Blame**: Per-line metadata and description blame via `git blame`,
  accessible with the `b` keybinding from any view.
- **Jump History**: Every task selection is recorded in a history buffer.
  Use `[` and `]` to go back and forward through your navigation history.
- **Hyperlinks**: Task references (`TASK(20260601-123456)`), URLs, file paths,
  and tags are recognized and clickable in the details view.
- **Relative Dates**: Supports "tomorrow", "next week", "3 days", "2 months",
  etc. when setting due dates.
- **Search**: RegEx-powered search across title, description, and tags. Filter
  by tag by clicking on tag hyperlinks.
- **Clipboard**: Yank individual detail fields or entire lines to the clipboard.
- **Configurable**: YAML config with per-directory overrides for sort order,
  default priority, frame style, showing closed tasks, and tag sorting.

Installation
------------

### Download from GitHub Releases

Pre-built binaries and packages are available for download from the
[releases page](https://github.com/MPCodeWriter21/Tigo/releases).
Supported platforms:

| Platform | amd64 | arm64 | arm |
|----------|-------|-------|-----|
| Linux    |   ✓   |   ✓   |  ✓  |
| Windows  |   ✓   |   ✓   |     |
| macOS    |   ✓   |   ✓   |     |
| FreeBSD  |   ✓   |   ✓   |  ✓  |
| NetBSD   |   ✓   |   ✓   |  ✓  |
| Android  |       |   ✓   |     |

Download the binary for your platform, rename it to `tigo`, place it somewhere
in your `PATH`, and use it wherever you want.

### Install via `go install`

If you have [Go](https://go.dev/) installed:

```bash
go install github.com/MPCodeWriter21/Tigo/cmd/tigo@latest
```

### Build from Source

```bash
git clone https://github.com/MPCodeWriter21/Tigo.git
cd Tigo
go install ./cmd/tigo

# Directly run without installing
go run ./cmd/tigo
```

Usage
-----

```text
tigo [root]

By default tigo looks for a `.tigo` directory in the current working directory
or its parent directories and use that as the root directory of tasks. If
`.tigo` does not exist, it will use `$HOME/.local/share/tigo`.

An explicit root may be a repository directory containing `.tigo` or a `.tigo`
store directory directly. Paths without a task store are rejected.

    -h --help             Show this help and exit
    -v --version          Show the version and exit
    --root <path>         Pin the task store root (any position in arguments)
    --default-config      Print the default configuration and exit
    --user-config-path    Print the path to the user configuration and exit
    -c <command> [...]    Run a CLI command (use 'help' for available commands)

`TIGO_ROOT` sets the default value for `--root`.
```

### Keybindings (TUI)

Full per-view keymaps live in [docs/KEYBINDINGS.md](docs/KEYBINDINGS.md).
Mouse controls, popup dismissal, wheel routing, modal blocking, and the
`ui.mouse` opt-out are documented in the
[Mouse section](docs/KEYBINDINGS.md#mouse). The task list refreshes
automatically when task files change when `ui.watch` is enabled (default), with
`ui.watch_interval` controlling the polling interval in milliseconds.

- `q` / `Ctrl+C`: Quit Tigo
- `?`: Show the searchable help browser (tabs, live filtering, paging, execute commands, mouse/wheel support)
- `:`: Open the minimal command palette (flat list of common actions, search/run with Enter or double-click)
- `n`: Create a new task
- `e`: Edit the selected task
- `d`: Delete the selected task
- `H`: Hide/show CLOSED tasks
- `j` / `<arrow-down>`: Cursor down in the task list
- `k` / `<arrow-up>`: Cursor up in the task list
- `h` / `<arrow-left>`: Move to the previous selectable item / focus tasks list
- `l` / `<arrow-right>`: Move to the next selectable item / details view
- `g` / `G`: Jump to the top/bottom
- `L`: Focus the logs view
- `b`: Show blame summary for the selected task or line
- `p`: Push local commits to the remote
- `P`: Pull commits from the remote
- `/`: Search tasks by title, description or tags (supports RegEx)
- `s`: Sort tasks by priority, due date, ID or title
- `[` / `]`: Go back/forward in task navigation history
- `y`: Yank (copy) the selected task's content to the clipboard
- `Y`: Yank the whole current line
- `o`: Open the tasks containing directory in the file explorer
- `O`: Open the selected task's TASK.md in the default editor
- `r`: Refresh the task list (useful if tasks are modified outside Tigo)
- `<alt+c>`: Open local Tigo config in the default editor
- `<alt+r>`: Reload the Tigo configuration from disk
- `` ` ``: Show the current Tigo directory
- `<space>`: Toggle task status (OPEN/CLOSED) / Follow hyperlink
- `<tab>`: Switch between different views (e.g., task list, task details)
- `<enter>`: Submit dialogs / Go to the selected task's details
- `<esc>`: Cancel dialogs / Clear search / Exit task details view

### CLI Commands

Tigo includes a command-line interface (CLI) mode for scripting and quick operations.
Use the `-c` flag followed by a command:

```text
tigo -c help                  Show available commands
tigo -c help <cmd>            Show detailed help for a command
tigo -c create <title>        Create a new task
tigo -c list                  List open tasks
tigo -c show <id>             Show task details
tigo -c edit <id>             Edit a task
tigo -c delete <id>           Delete a task
tigo -c open <id>             Set task status to OPEN
tigo -c close <id>            Set task status to CLOSED
tigo -c tags                  Show task counts per tag
tigo -c top <n>               Show top n tasks by priority
tigo -c next                  Show the next task due
tigo -c overdue               Show overdue tasks
tigo -c search <query>        Search tasks by title/description/tags/ID
tigo -c stats                 Show task statistics
```

Flags like `--status`, `--priority`, `--tags`, `--due`, `--description`, `--sort`,
`--limit`, `--priority-min`, `--priority-max`, and `--tag` are available on
applicable commands. `edit` also supports `--add-tag`, `--remove-tag`,
`--append-description`, and `--description-file`.
Use `tigo -c help <cmd>` for full usage details.

By default status-filtered commands include every status except `CLOSED`,
matching the TUI. Use `--status open` to show only `OPEN` tasks, or `--status '*'`
to include closed tasks as well. Custom statuses are supported by `edit --status`.

Every command accepts `--json` (or `--format json`) to emit one JSON value on
stdout instead of human text. `create --print-id` prints only the new task ID.

Task Format
-----------

Each task directory contains a `TASK.md` containing task metadata and a description.

```md
# <title-of-the-task>

- STATUS: OPEN
- PRIORITY: 70
[- TAGS: bug, UI]
[- DUE: 2026-05-11]

[description-of-the-task]
```

`STATUS` can be `OPEN`, `CLOSED`, or any custom workflow state. `PRIORITY` is an
integer (higher = more important).
`DUE` accepts absolute dates (`2026-05-11`, `2026-05-11 23:59`) but you can enter
relative expressions (`tomorrow`, `next week`, `3 days`, `2 months`) in the TUI.

Configuration
-------------

Tigo looks for config in this order:

1. `$XDG_CONFIG_HOME/tigo/config.yaml` (or `~/.config/tigo/config.yaml`)
2. `.tigo/config.yaml` in the current working directory (overrides user config for that directory)
3. `$HOME/.local/share/tigo/config.yaml`

```yaml
sort_by: id              # Sort tasks by id, priority, due-date, or title
default_priority: 50     # The default priority for new tasks
frame_style: round       # The style of the frames (round, double, single)
show_closed: false       # Whether to show closed tasks in the list by default
due_color_enabled: true  # Whether to color the due date based on how close it is
tag_sort_order: none     # Sort tags: none, alphabetical, reverse-alphabetical, length, reverse-length
theme: default           # Built-in or custom theme name
ui:
  mouse: true            # Enable terminal mouse support
  watch: true            # Auto-refresh the task list when task files change
  watch_interval: 1000   # Task file watcher polling interval in milliseconds (10-3600000)
  theme_dir: ""          # Custom theme TOML directory; empty uses the user config themes directory
```

`ui.watch: false` disables automatic task-list refresh; press `r` to reload
manually. `ui.watch_interval` accepts `10` to `3600000` milliseconds. Both
settings can also be changed live from the Settings screen under Input.
See [docs/KEYBINDINGS.md](docs/KEYBINDINGS.md#mouse) for the complete mouse
controls and `ui.mouse: false` opt-out behavior.

Themes
------

Tigo includes named color themes: `digo-dark` (default), `digo-light`,
`catppuccin-mocha`, `catppuccin-latte`, `dracula`, `nord`, `gruvbox-dark`,
`gruvbox-light`, `solarized-dark`, `solarized-light`, `tokyo-night`,
`one-dark`, and `monokai`. Set `theme` in `config.yaml` and press `Alt+R` to
apply changes. Unknown theme names fall back to the default palette with a
warning in the status bar and logs.

Custom themes are TOML files in `ui.theme_dir` (empty uses
`<user-config-dir>/tigo/themes`; relative paths resolve against the startup
directory; `~` expands to the home directory). Each file defines ten required
colors and rejects unknown fields:

```toml
name = "my-theme"
description = "Optional description"
background = "#101820"
foreground = "#f0f4f8"
accent = "#22aaff"
muted = "#7f8fa6"
border = "#2b3a4a"
selection = "#1d3b5c"
selected = "#19324e"
error = "#ff5566"
success = "#55cc88"
warning = "#ffcc44"
```

Colors use `#rgb` or `#rrggbb`. Invalid theme files are skipped and reported
without blocking startup. See [docs/THEMES.md](docs/THEMES.md) for details.

Git Integration
---------------

Tigo tracks session changes (create, edit, delete, toggle) and autofills the
commit dialog. The dialog has three panels: a file list, commit subject,
and description body. Tab cycles through them.

At startup, Tigo fetches from the remote for all git repos. The status bar
shows `↓N↑M` when ahead/behind, or `push`/`pull` during background operations.
`p` pulls, `P` pushes.

Press `b` for git blame: task-level summary in the tasks view, per-line blame
in the details view.

Git commands are logged in the logs view (`L` to focus, `C` to clear).

Contributing
------------

Contributions are welcome! Feel free to open issues and submit pull requests. If you
find Tigo useful, consider starring the repo on [GitHub](https://github.com/MPCodeWriter21/Tigo).

Inspired by
-----------

- [lazygit](https://github.com/jesseduffield/lazygit)
- [ticko](https://github.com/CESA-UT/os-lab-1404-Ticko-TUI)
- [Tsoding's task database](https://www.youtube.com/watch?v=QH6KOEVnSZA)
