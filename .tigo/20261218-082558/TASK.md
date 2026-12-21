# Trap mouse focus inside active modal dialogs

- STATUS: CLOSED
- PRIORITY: 85
- TAGS: ui, mouse, modal

Modal dialogs are not guarded against background mouse interactions. gocui dispatches a mouse event to the view under the pointer regardless of which dialog is open. Clicking the tasks, details, logs, or status-bar views while the task editor is open calls SetCurrentView on the background view (or runs an action-bar action), leaving the dialog visible but no longer focused. Because dialog fields have no click-to-focus support, the user cannot get back into the editor; the same problem affects Settings, commit, branch, sort, delete-confirm, and message-box dialogs. Status-bar clicks can also launch or nest unrelated actions, including destructive ones, behind an open dialog.

Introduce centralized modal/popup guarding for mouse events. While a modal dialog is open, clicks outside the topmost modal view must be consumed without changing the current view or running background keybindings/action-bar handlers. Clicks inside the modal must still reach its own handlers. Nested message boxes must restore the originating modal view and cursor state when closed. Preserve outside-click dismissal for non-modal popups such as the task context menu and autocomplete. Ensure Esc/Enter and other keyboard paths still close or confirm the active dialog normally.

Acceptance criteria:
- With the task create/edit dialog open, clicking tasks, details, logs, or the status bar never steals focus, changes selection, opens another dialog, or executes a background action; the dialog remains open and closable.
- The same guard applies to Settings, commit, branch, sort, delete confirm, and message-box dialogs, including clicks on visible action-bar chips behind them.
- Clicks inside the active modal still focus/activate its controls; closing a nested message box returns focus to the originating modal view and cursor state.
- Context-menu outside-click dismissal and autocomplete outside-click dismissal continue to work when no blocking modal is active.
- Tests simulate background clicks for each modal kind and verify current view, dialog presence, and underlying task/action state remain unchanged.

Reference: internal/ui/mouse.go, internal/ui/prompts.go, internal/ui/settings.go, internal/ui/git.go, internal/ui/keybinds.go, internal/ui/ui.go.
