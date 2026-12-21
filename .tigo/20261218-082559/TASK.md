# Make delete confirmation click-safe with explicit button hitboxes

- STATUS: CLOSED
- PRIORITY: 90
- TAGS: ui, mouse, data-safety

The delete confirmation dialog binds MouseLeft to deleteDialogMouseLeft. That handler only cancels when `strings.Index(v.Line(0), "[Esc]")` succeeds and `cx >= idx`; otherwise it calls submitDeleteTask. `v.Line(0)` returns the ANSI-decorated view line, so `idx` is a byte offset that includes escape sequences, not a visible column. In the normal themed UI this offset is larger than the cursor column even when clicking `[Esc]`, and if `v.Line(0)` errors the handler also confirms. Clicking the message text, the `[Enter]` label, or empty dialog content therefore moves the task to trash.

Replace the whole-line heuristic with explicit hitboxes for the visible Confirm and Cancel controls, calculated from ANSI-stripped text using rune/display columns. Only the Confirm hitbox may call submitDeleteTask. The Cancel hitbox must cancel. Clicks on the message, title, frame, empty content, or outside the controls must never confirm or delete anything. Keep Enter/Esc keyboard behavior unchanged.

Acceptance criteria:
- Clicking the visible Confirm button confirms deletion; clicking the visible Cancel button cancels.
- Clicking anywhere else inside or on the dialog title/frame does not confirm or delete a task.
- Hit testing is correct with themed ANSI styling, long prefixes, Unicode text, narrow dialogs, and scrolled/resized dialogs.
- A Line(0) lookup failure or out-of-range click never falls through to confirmation.
- With ui.mouse false, mouse clicks are no-ops.
- Tests cover confirm, cancel, content/title/empty clicks, ANSI and Unicode offsets, line errors, and mouse-disabled behavior.

Reference: internal/ui/mouse.go, internal/ui/prompts.go, internal/ui/ui.go.
