# Add click-to-focus and caret placement for editable views

- STATUS: CLOSED
- PRIORITY: 80
- TAGS: ui, mouse, editor

Editable views have no left-click bindings. In the task create/edit dialog, clicking Title, Description, Priority, Due Date, or Tags moves the view's internal cursor position but does not make that view current, so typing continues in the previously focused field. The description is multiline and wrapped, making visual-to-logical cursor placement especially important. The search prompt, settingsInput, commitSubject, and commitBody have the same problem: clicking them cannot reliably focus them or place the caret at the clicked location.

Add shared click-to-focus and caret-placement handling for all editable views, including every task-dialog field, the search prompt, settingsInput, commitSubject, and commitBody. Bind MouseLeft on each editable view so a click sets the current view and places its cursor at the clicked text position. For wrapped views, map the clicked visual row and column through line wrapping and ANSI-free display width to the logical buffer line and rune offset. Clamp clicks beyond the end of a line or outside the available text to the nearest valid position. Keep existing left-click handlers on non-editable views unchanged.

Acceptance criteria:
- Clicking any task-dialog field focuses that field and places the caret exactly where clicked; subsequent typing edits that field.
- Multiline/wrapped task description and commit body clicks map visual cells to the correct logical line and column, including blank/wrapped continuation positions.
- Single-line fields place the caret by rune/display column rather than byte offset; clicks past the end clamp to the line end.
- Search prompt, settingsInput, commitSubject, and commitBody focus and accept caret placement when clicked, and can be refocused by click after another view has focus.
- Existing sort/delete/context-menu click bindings remain intact, and tests cover single-line, wrapped, and out-of-range click mapping.

Reference: internal/ui/prompts.go, internal/ui/utils.go, internal/ui/settings.go, internal/ui/git.go, internal/ui/mouse.go.
