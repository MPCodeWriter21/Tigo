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
  With defaults, `q`, `ctrl+c`, `?`, and `alt+?` are reserved for global
  actions. Rebinding a global action frees its old keys.
- `ctrl+c` always quits. It may only be bound to `keys.global.quit`; binding
  it to any other action is rejected.

## Reloading

Press `Alt+R` in the tasks, details, or logs view to reload `config.yaml`.
Keybindings, mouse support, and task filters are applied live. If the new
config or keymap is invalid, the current config and keymap stay active and a
message box reports the error. `Alt+C` opens the local config in your editor
and reloads after the editor exits.

Press `?` to open help. The popup lists the effective bindings for the active
view plus global shortcuts, so overrides appear immediately.

## Global

| Action | Default keys | Description |
| --- | --- | --- |
| `help` | `?`, `alt+?` | Show help / keybindings |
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
