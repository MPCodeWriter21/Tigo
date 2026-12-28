# Add mouse support to autocomplete popup

- STATUS: CLOSED
- PRIORITY: 50
- TAGS: ui, mouse, ux

The `autoComplete` popup has no mouse bindings. Clicking an item only moves the popup cursor; nothing is accepted into the parent editor. Hovering items has no effect, and clicking outside the popup does not dismiss it unless some editor edit happens to call checkTrigger, so the popup can remain open and stale while focus/selection changes elsewhere.

Add mouse support for the autocomplete popup. Clicking an item row must select and accept that item exactly like Enter/Tab (`acAccept`) into the parent view recorded in `ac.viewName`, inserting the correct completion for task and file-path modes and updating the editor cursor. Properly resolve clicked rows through the popup origin and visible item list, clamping only to valid items; empty space is a no-op. Pointer hover over an item should update the highlighted selection without accepting it, using the same hover/motion facility as other popups. Clicking outside the popup must dismiss it without inserting/completing text or triggering a stale popup action. Preserve keyboard Up/Down/Enter/Tab/Esc behavior, and honor ui.mouse false.

Acceptance criteria:
- Clicking a visible autocomplete item inserts that completion into the correct parent editor and hides the popup.
- Task and file-path completions both work, including items reached after scrolling; clicking empty/out-of-range space does nothing.
- Hovering moves the selected highlight but never inserts text; keyboard selection still works.
- Outside clicks dismiss the popup without completing or modifying editor text; stale popup state cannot be accepted later.
- Mouse-disabled mode leaves autocomplete keyboard-only.
- Tests cover row/origin hit mapping, task/file acceptance, hover non-acceptance, outside dismissal, and disabled mouse.

Reference: internal/ui/autocomplete.go, internal/ui/mouse.go, internal/ui/prompts.go.
