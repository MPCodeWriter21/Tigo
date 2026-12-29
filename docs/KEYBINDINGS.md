# Keybindings

Tigo loads a validated keymap from the configuration. Built-in bindings are
defined in `internal/keymap`; user overrides live under `keys` in
`config.yaml`.

## Configuring keys

Each view has a table of actions. Override an action with a list of keys:

```yaml
keys:
  tasks:
    move_down: [x]
    move_up: [up, k]
  global:
    quit: [q, ctrl+c]
  deleteDialog:
    confirm_delete: [enter]
```

- Overriding an action replaces its default key list completely. Omitted
  actions keep their built-in defaults.
- Overrides are scoped to one view. Overriding `tasks.move_down` does not
  change `details.move_down`.
- An empty list is invalid. Listing the same key twice in one action is
  invalid.
- Invalid key names, modifiers, unknown views or actions, and conflicts within
  a view are reported with the table and action, for example
  `keys.tasks.move_down: key "k" conflicts with keys.tasks.move_up`.
- A failed keymap is rejected before any binding changes, so Tigo never runs
  with a half-applied keymap.

## Key names

- Named keys are lowercase: `enter`, `esc`, `tab`, `backspace`, `delete`,
  `insert`, `home`, `end`, `pgup`, `pgdown`, `up`, `down`, `left`, `right`, and
  `f1` through `f12`.
- `space` is accepted as an alias for the space bar.
- Any other single character is a key. Letters are case-sensitive: `j` and
  `J` are different keys.
- One modifier prefix is supported: `alt+`, `shift+`, or `ctrl+`. The prefix
  is lowercase. `ctrl+` accepts one letter (`ctrl+c`, `ctrl+l`). Combinations
  such as `ctrl+shift+k` are rejected.
- The global view also accepts `alt+?`.

## Reserved keys

- Keys bound in the effective `global` table cannot be bound in another view.
  With defaults, `q`, `ctrl+c`, `?`, `alt+?`, and `:` are reserved for global
  actions. Rebinding a global action frees its old keys.
- `ctrl+c` always quits. It may only be bound to `keys.global.quit`; binding
  it to any other action is rejected.

## Reloading

Press `Alt+R` in the tasks, details, or logs view to reload `config.yaml`.
Keybindings, mouse support, watcher settings, and task filters are applied live.
If the new config or keymap is invalid, the current config and keymap stay active
and a message box reports the error. `Alt+C` opens the local config in your
editor and reloads after the editor exits.

Task files are also watched automatically by default (`ui.watch: true`). Changes
to, creation of, and deletion of task `TASK.md` files refresh the task list while
preserving the selected task when possible. The polling interval is configurable
with `ui.watch_interval` in milliseconds (default `1000`, allowed range `10` to
`3600000`). Set `ui.watch: false` to disable automatic refresh; `r` still reloads
manually. Both watcher settings are available in the Settings screen under
Input, and changing them takes effect immediately.

Press `?` to open the searchable help browser. It has tabs for each view plus
`Global`, live filtering, paging, and executable rows; `:` opens the minimal
command palette. Effective keymap overrides appear immediately in both. See the
[Mouse section](#mouse) and the popup sections below for full controls.

## Mouse

Mouse support is enabled by default and controlled by `ui.mouse` in
`config.yaml` (or Mouse Support in the Settings screen):

```yaml
ui:
  mouse: true
```

- `ui.mouse: true` enables click, double-click, right-click, hover, and wheel
  handling. Changing the value through Settings or reloading the config applies
  it live.
- `ui.mouse: false` is a full opt-out. Every mouse handler and wheel route is a
  no-op, hover is not delivered, modal/popup mouse interception still consumes
  events, and mouse-only affordances (action-bar chips, settings footer chips,
  the help Close control) are hidden. Keyboard behavior is unchanged.
- Passive pointer motion is delivered only to explicit `MouseMotion` hover
  bindings. Merely moving the pointer never moves a cursor, caret, selection,
  highlight, or scroll origin; only clicks position cursors.
- Mouse features require a terminal with mouse reporting enabled by the
  terminal application. Many terminals reserve right-click or drag for native
  selection/copy; hold `Shift` while clicking or dragging if your terminal
  supports that override. Terminals may also differ in how they report button
  releases, modifiers, and wheel events.

### Action bar (status bar)

When mouse support is enabled, the bottom status bar shows bracketed action
chips after the search/task count and separators:

```text
Showing X of Y | [n New] [e Edit] [d Delete] [s Sort] [/ Search] [? Help] | ...
```

- Clicking any visible cell of a chip runs exactly that action, even when the
  `Showing X of Y` prefix changes width or the status bar is clipped by a narrow
  terminal. Clicking between chips, on plain status text, or outside the chips
  does nothing.
- Actions run with the active content view as their originating context. In
  particular, Help shows the active view's shortcuts and closes back to that
  view with its cursor state restored.
- Chips are hidden and clicks do nothing when `ui.mouse: false`.

### Task list (`tasks`)

- Left-click anywhere inside the task list to focus it. Clicking a task row
  selects that task; clicking empty space below the rows or an empty list keeps
  the current selection unchanged. Clicking the same task row twice within
  400 ms opens the Edit dialog for that task.
- Right-click a task row to open the anchored context menu (Open, Edit, Toggle
  Status, Copy, Undo Delete, Delete). The menu clamps to screen edges. It
  captures the clicked task ID when it opens, so changes to ambient selection or
  background wheel events cannot retarget it; if the captured task disappears,
  the action is a safe no-op. Right-clicking another task retargets the menu.
- Hovering an enabled menu item with the pointer updates the highlighted row via
  `MouseMotion` without executing it. Disabled items (such as Undo Delete with
  no trash entry) are never selected. Arrow keys, `j`/`k`, and the wheel still
  move the menu selection.
- `Copy` writes the captured task's clean `[STATUS] Title` text without ANSI
  escapes or menu labels. `Open`, `Edit`, `Toggle Status`, and `Delete` act on
  the captured task rather than whichever task is selected later.
- The wheel over the task list moves the selection like `j`/`k`. While a context
  menu is open, wheel events outside the menu and clicks on background views do
  not retarget the menu; `Esc` and outside clicks close it without action.

### Details (`details`)

- Left-click focuses the details view; clicking a hyperlink (`TASK(id)`, URL,
  tag, or relative file path) follows it as the `space` / `follow_detail` key
  does when details is already focused.
- Right-click anywhere in the rendered details content opens a field-aware
  context menu anchored to the pointer. It resolves the clicked screen cell
  through scroll origin and wrapped description rows to the clicked task, field,
  and logical text offset.
- `Copy` copies the exact clicked value: task ID, title, status, priority, due
  date, clicked tag, clicked description line, or a URL/file-path/task-link token
  under the pointer. `Edit` is offered only for editable fields (Title,
  Priority, Due Date, Tags, Description). It opens the task editor focused on
  that field with the caret at the clicked logical rune, clamped to valid line
  boundaries; wrapped and scrolled description positions map to the correct
  logical line and column. Non-editable fields such as ID and Status offer Copy
  only. Right-click never follows a link.
- Menu actions use the task ID and field/caret captured at open time, survive
  ambient selection or detail-state changes, and close safely if the task
  disappears. `Esc` and outside clicks close the menu without action.

### Editable fields

Click-to-focus and caret placement work in the task dialog fields (Title,
Description, Priority, Due Date, Tags), task search, settings input, commit
subject, and multiline commit body. Clicking focuses the field and places the
caret at the clicked rune; wrapped lines map visual cells back to logical lines
and columns, wide Unicode characters use terminal display widths, and clicks
past a line end clamp to the line end. The Priority field accounts for its
centered padding. Every click-to-focus field remains editable with its normal
keyboard editor.

### Settings

- The Settings screen maps clicked content cells through the view origin to the
  visible row, including after scrolling, search filtering, and group collapse.
- Clicking a group header toggles collapse/expand. Clicking a boolean or enum
  row applies and validates the next value, like `Enter`. Clicking an editable
  text/integer row opens `settingsInput` focused with its caret placed; read-only
  rows are no-ops. Clicks on blank lines, messages, or empty space do not select
  an unrelated row.
- Activating the Theme row opens a selectable list of available themes
  (`default`, built-in palettes, and loaded custom themes) instead of a text
  input. Highlighting an option previews that theme live across the UI without
  committing it. Use Up/Down or `j`/`k` (or hover/wheel) to move, Enter or click
  to apply, and Esc to cancel and restore the previous theme.
- With mouse support enabled, the footer shows clickable controls:
  `[Save] [Revert] [Defaults] [Open Editor] [Close]`. They invoke the same
  handlers, validation, and error messages as `Ctrl+S`, `Ctrl+R`, `Ctrl+D`,
  `Ctrl+E`, and `Esc`. With mouse disabled, the footer reverts to keyboard hints
  and clicks are inert.
- `settingsInput` supports click-to-focus and caret placement; `Esc` cancels
  and `Enter` submits as before.

### Search and autocomplete

- Click the search field to focus it and place the caret; live filtering still
  updates as you type. `Enter` submits and `Esc` clears/closes as before.
- The autocomplete popup (opened by `Task(` or `./` / `../` in the task
  description and other multiline editors) supports clicking an item row to
  select and accept it exactly like `Enter`/`Tab`, inserting the completion into
  the recorded parent editor for both task and file-path modes. Clicked rows are
  resolved through the popup's scroll origin; empty or out-of-range rows are
  no-ops.
- Hovering an item moves the highlighted selection via `MouseMotion` without
  inserting text. Up/Down, `Enter`/`Tab`, and `Esc` remain keyboard-equivalent.
- Clicking outside the popup dismisses it without completing or modifying the
  parent editor text. Dismissing clears stale popup state so a later accept
  cannot insert an old selection. While a popup is open, wheel events over the
  background do not scroll underlying views; the wheel over the popup moves its
  selection.

### Git dialog lists

- In the commit dialog, clicking a file row focuses `commitFiles` and toggles
  that row's checkbox, matching `space` / `toggle_file`. Repeated clicks toggle
  back, and `submitCommit` uses the clicked selections. Clicking empty list
  space, the frame, or out-of-range rows does nothing.
- In the branch switcher, clicking a branch row focuses the popup and updates
  `selectedBranch`, highlight, cursor, and scroll origin to that row even in
  scrolled lists. Double-clicking a branch activates it like `Enter`; a single
  click followed by `Enter` also switches the clicked branch. Empty space/frame
  clicks are no-ops. `Esc` closes the dialog, and keyboard navigation remains
  intact.
- The wheel scrolls both lists while keeping the active row/cursor visible;
  wheel events over covered background views are blocked while a dialog is open.

### Delete confirmation and modal blocking

- The delete confirmation dialog hit-tests the displayed `[Enter] Delete` and
  `[Esc] Cancel` button text using ANSI-stripped display columns (wide Unicode
  safe). Only clicking the Confirm span confirms deletion; clicking the Cancel
  span cancels; clicks elsewhere, empty line errors, and out-of-range clicks are
  no-ops and never fall through to confirmation. When mouse is disabled, the
  dialog is keyboard-only.
- While a modal dialog is active (task editor, Settings / settings input,
  commit dialog, branch switcher, sort menu, delete confirmation, or message
  box), clicks and wheel events over covered background views are consumed and
  cannot change background selection, text, cursor, or dialog state. Nested
  message boxes restore their originating view, focus, cursor, and scroll state.
- While a context menu or autocomplete popup is open, only the topmost popup
  receives events at its pointer location; wheel events elsewhere are ignored.
- Wheel scrolling also works in overflowing message boxes and help content;
  `ui.mouse: false` disables all wheel handling.

### Help popup

The help popup is a responsive searchable shortcut browser with pinned header,
scrollable body, and pinned footer.

- **Tabs**: opens on the originating view tab with its bindings plus a `Global`
  section. The header tab strip includes `Global`, `Tasks`, `Details`, `Logs`,
  `Help`, `Delete`, `Sort`, `Search`, `Commit`, and `Branches`. Click a visible
  tab, or use `Tab`/`Shift+Tab` or `Left`/`Right` to cycle tabs. Switching tabs
  clears the filter and resets the selection to the top.
- **Live search**: start typing to filter the active tab live by key,
  description, action, or section name. `Backspace` edits the query and
  `Delete` clears it. `Esc` clears a non-empty query first, then a second `Esc`
  closes help. Typing shortcut characters such as `q` or `?` filters the list
  instead of triggering shortcuts.
- **Navigation**: `Up`/`Down`, `PgUp`/`PgDn`, `Home`/`End`, and the mouse wheel
  move the selected row while keeping it visible. The footer shows the row
  position (`Row N/M`). Empty results show a "No matching shortcuts" message.
- **Execution**: pressing `Enter` or double-clicking a binding row runs that
  command and closes the popup. Commands for `Tasks`, `Details`, and `Logs`
  focus their target view first; global commands run from the originating view.
  Dialog-only commands (delete confirmation, sort, search prompt, commit fields,
  branch switcher) are shown as `(unavailable)` and are no-ops unless that
  dialog is already open.
- **Mouse**: hovering a binding row highlights it without action; single-click
  selects/highlights the row; double-click runs it; clicks on header/search or
  empty content are retained. Clicking a tab switches tabs. Clicking the footer
  `[Close]` control or clicking outside the popup closes it; `Esc` remains the
  keyboard dismissal path (`Esc` clears a filter first).
- **Sizing**: the popup uses up to about 90% of terminal width and height. Long
  descriptions wrap with a hanging indent; narrow terminals stack keys above
  descriptions. Header, search, footer, Close control, and scroll indicator
  stay pinned while the body scrolls.
- **Origin restoration**: closing restores the originating view (tasks, details,
  logs, etc.), its cursor and scroll origin, and the previous terminal cursor
  visibility.
- **Mouse disabled**: with `ui.mouse: false`, the clickable Close control and
  mouse interactions are inert/hidden; keyboard search, tabs, paging, execution,
  and `Esc` dismissal are unchanged.

### Command palette (`:`)

Press `:` from a normal view to open a compact, keyboard-first command palette.

- Single query line (`: type to filter commands`) followed by a flat, compact
  list of high-level commands with their key hints. No tabs, sections, help
  footer, close button, or low-level navigation/focus/scroll/confirmation
  commands.
- Curated commands include task creation/editing/toggling/deleting, undo
  delete (only when trash has an entry), sort, search, closed-task visibility,
  reload tasks, Settings, config editor/reload, git commit/branch switching
  (only inside a git repo), help, quit, `Theme: <name>` switching for all
  available themes (applies and saves), and toggles for mouse support and the
  task watcher. Commands requiring a selected task are hidden when no task is
  selected.
- Type to filter by label, key hint, or action name; `Backspace`/`Delete`
  edit/clear, arrows and `PgUp`/`PgDn`/`Home`/`End` navigate, and `Esc` closes
  (`Esc` clears a filter first).
- `Enter` or double-click runs the selected command and closes the palette;
  task commands focus the Tasks view and run there, global commands run in the
  originating view. Disabled/unavailable commands are not listed.
- Mouse wheel scrolls, hover highlights, single click selects, double-click
  runs, and clicks outside dismiss. `ui.mouse: false` leaves it keyboard-only.
- The global key is configurable as `keys.global.command_palette` (default `:`).

### Keyboard equivalence

| Mouse action | Keyboard equivalent |
| --- | --- |
| Click status-bar action chip | Its bracketed key (`n`, `e`, `d`, `s`, `/`, `?`) |
| Left-click task row | Focus/select row (`j`/`k` + `Enter`/focus) |
| Double-click task row | `e` (Edit task) |
| Right-click task row | Context-menu actions matching Open/Edit/Toggle/Copy/Undo/Delete keys |
| Hover menu/autocomplete item | Arrow keys / `j`/`k` selection (no activation) |
| Click details field / right-click menu | `Enter`/`l` focus, `space` follow, `y` copy, `e` edit |
| Click editable field | Focus field and place caret (`tab`/`Ctrl` navigation + arrows) |
| Click settings row/header | `Enter` (activate/toggle/collapse) |
| Click settings footer chip | `Ctrl+S` Save, `Ctrl+R` Revert, `Ctrl+D` Defaults, `Ctrl+E` Editor, `Esc` Close |
| Click commit file row | `space` toggle file |
| Click branch row / double-click | `j`/`k` selection; `Enter` switch branch |
| Click delete dialog button | `Enter` Delete, `Esc` Cancel |
| Click help Close control / outside | `Esc` |
| Click help tab / hover or click help row | `Tab`/`Shift+Tab`, `Left`/`Right`; arrows/page keys; type to filter |
| Click help row | Selects/highlights row without running action |
| Double-click help row | `Enter` runs selected command |
| Type to filter command palette | `:` opens minimal palette; Enter/double-click runs selected command |
| Wheel over list/editor/dialog | `j`/`k`, arrows, or scrolling keys for that view |
| Click autocomplete item / hover | `Enter`/`Tab` accept; Up/Down select |

## Global

| Action | Default keys | Description |
| --- | --- | --- |
| `help` | `?`, `alt+?` | Show help / keybindings |
| `command_palette` | `:` | Open command palette |
| `quit` | `q`, `ctrl+c` | Quit the application |

## Tasks (`tasks`)

| Action | Default keys | Description |
| --- | --- | --- |
| `toggle_status` | `space` | Toggle the status of the selected task |
| `move_down` | `down`, `j` | Move down |
| `move_up` | `up`, `k` | Move up |
| `new_task` | `a`, `n` | Create a new task |
| `delete_task` | `d` | Move the selected task to trash |
| `undo_delete` | `u` | Restore the last deleted task from trash |
| `edit_task` | `e` | Edit the selected task |
| `show_blame` | `b` | Show blame summary |
| `sort` | `s` | Sort tasks |
| `first_task` | `g` | Move to the top |
| `last_task` | `G` | Move to the bottom |
| `copy_task` | `y` | Copy the selected task to the clipboard |
| `toggle_show_closed` | `H` | Toggle showing closed tasks |
| `reload_tasks` | `r` | Reload tasks from disk |
| `clear_search` | `esc` | Clear the search query |
| `commit` | `c` | Commit changes |
| `git_fetch` | `f` | Fetch from remote |
| `git_pull` | `p` | Pull commits from remote |
| `git_push` | `P` | Push commits to remote |
| `history_back` | `[` | Go back in task history |
| `history_forward` | `]` | Go forward in task history |
| `switch_branch` | `B` | Switch git branch |
| `search` | `/` | Search tasks |
| `settings` | `S` | Open settings |
| `open_task_dir` | `o` | Open the directory of the selected task |
| `open_task_file` | `O` | Open the selected task in the default editor |
| `show_tigo_dir` | `` ` `` | Show the current Tigo directory |
| `focus_logs` | `L` | Focus the logs view |
| `open_config` | `alt+c` | Open local config |
| `reload_config` | `alt+r` | Reload tigo config |
| `focus_details` | `tab`, `enter`, `l` | Focus the details view |

## Details (`details`)

| Action | Default keys | Description |
| --- | --- | --- |
| `follow_detail` | `space` | Follow the selected detail |
| `move_down` | `down`, `j` | Move down |
| `move_up` | `up`, `k` | Move up |
| `move_left` | `left`, `h` | Move left |
| `move_right` | `right`, `l` | Move right |
| `undo_delete` | `u` | Restore the last deleted task from trash |
| `edit_task` | `e` | Edit the selected task |
| `show_line_blame` | `b` | Show blame for the current line |
| `first_line` | `g` | Move to the top |
| `last_line` | `G` | Move to the bottom |
| `copy_detail` | `y` | Copy the selected detail to the clipboard |
| `copy_line` | `Y` | Copy the selected line to the clipboard |
| `commit` | `c` | Commit changes |
| `git_fetch` | `f` | Fetch from remote |
| `git_pull` | `p` | Pull commits from remote |
| `git_push` | `P` | Push commits to remote |
| `history_back` | `[` | Go back in task history |
| `history_forward` | `]` | Go forward in task history |
| `switch_branch` | `B` | Switch git branch |
| `search` | `/` | Search tasks |
| `settings` | `S` | Open settings |
| `open_task_dir` | `o` | Open the directory of the selected task |
| `open_task_file` | `O` | Open the selected task in the default editor |
| `show_tigo_dir` | `` ` `` | Show the current Tigo directory |
| `focus_logs` | `L` | Focus the logs view |
| `open_config` | `alt+c` | Open local config |
| `reload_config` | `alt+r` | Reload tigo config |
| `focus_tasks` | `tab`, `esc` | Focus the tasks view |

## Logs (`logs`)

| Action | Default keys | Description |
| --- | --- | --- |
| `focus_tasks` | `tab`, `esc` | Focus the tasks view |
| `focus_details` | `h`, `left` | Focus the details view |
| `scroll_down` | `down`, `j` | Scroll down |
| `scroll_up` | `up`, `k` | Scroll up |
| `scroll_top` | `g` | Scroll to the top |
| `scroll_bottom` | `G` | Scroll to the bottom |
| `clear_logs` | `ctrl+l` | Clear all log entries |
| `commit` | `c` | Commit changes |
| `git_fetch` | `f` | Fetch from remote |
| `git_pull` | `p` | Pull commits from remote |
| `git_push` | `P` | Push commits to remote |
| `switch_branch` | `B` | Switch git branch |
| `settings` | `S` | Open settings |
| `open_config` | `alt+c` | Open local config |
| `reload_config` | `alt+r` | Reload tigo config |

## Help (`help`)

| Action | Default keys | Description |
| --- | --- | --- |
| `scroll_down` | `down`, `j` | Scroll down |
| `scroll_up` | `up`, `k` | Scroll up |

While the help popup is open, its built-in browser controls take precedence:
type to filter the active tab, `Backspace`/`Delete` edit/clear the filter,
`Up`/`Down` and `PgUp`/`PgDn`/`Home`/`End` navigate, `Tab`/`Shift+Tab` and
`Left`/`Right` switch tabs, `Enter` runs the selected command, and `Esc`
clears the filter first then closes on a second press. Wheel scrolling works
over the popup body, header, and footer; wheel events over the background are
blocked.

## Delete confirmation (`deleteDialog`)

| Action | Default keys | Description |
| --- | --- | --- |
| `confirm_delete` | `enter` | Confirm deleting the selected task |
| `cancel_delete` | `esc` | Cancel deleting the selected task |

## Sort menu (`sort`)

| Action | Default keys | Description |
| --- | --- | --- |
| `sort_by_id` | `1` | Sort by task ID |
| `sort_by_priority` | `2` | Sort by priority |
| `sort_by_due` | `3` | Sort by due-date |
| `sort_by_title` | `4` | Sort by title |
| `move_down` | `j`, `down` | Select next sort option |
| `move_up` | `k`, `up` | Select previous sort option |
| `apply_sort` | `enter` | Apply the selected sort option |
| `close_sort` | `esc` | Close the sort menu |

## Search prompt (`search`)

| Action | Default keys | Description |
| --- | --- | --- |
| `close_search` | `esc` | Close the search prompt |
| `submit_search` | `enter` | Submit the search query |
| `previous_search` | `up` | Fill the search view with the previous search query |

## Commit dialog (`commitSubject`, `commitBody`, `commitFiles`)

| View | Action | Default keys | Description |
| --- | --- | --- | --- |
| `commitSubject` | `submit_commit` | `enter` | Submit the commit message |
| `commitSubject` | `focus_commit_body` | `tab` | Switch to the commit description field |
| `commitBody` | `submit_commit` | `shift+enter` | Submit the commit message |
| `commitBody` | `focus_files` | `tab` | Switch to the file list |
| `commitFiles` | `submit_commit` | `enter` | Submit the commit message |
| `commitFiles` | `toggle_file` | `space` | Toggle file selection |
| `commitFiles` | `focus_subject` | `tab` | Switch to the commit message field |
| `commitFiles` | `scroll_down` | `j`, `down` | Scroll down |
| `commitFiles` | `scroll_up` | `k`, `up` | Scroll up |
| `commitFiles` | `scroll_top` | `g` | Scroll to the top |
| `commitFiles` | `scroll_bottom` | `G` | Scroll to the bottom |
| all three | `close_commit` | `esc` | Close the commit dialog |

## Branch switcher (`branches`)

| Action | Default keys | Description |
| --- | --- | --- |
| `switch_branch` | `enter` | Switch to the selected branch |
| `close_branches` | `esc` | Close the branch switcher |
| `move_down` | `j`, `down` | Select next branch |
| `move_up` | `k`, `up` | Select previous branch |
| `first_branch` | `g` | Go to first branch |
| `last_branch` | `G` | Go to last branch |
