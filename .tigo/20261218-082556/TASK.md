# Add field-aware right-click context menu to details view

- STATUS: CLOSED
- PRIORITY: 75
- TAGS: ui, mouse, ux

Right-click currently opens a context menu only when the pointer is over the tasks list; mouseGlobalRight rejects every other view. The details view shows ID, title, status, priority, due date, tags, description, links, and file paths, but has no context menu. Left-clicking a link follows it instead of allowing a copy or an edit at the clicked location. Users need a details-tab menu whose actions target the field that was right-clicked.

Add a right-click context menu in the details view. Resolve the clicked screen cell to the correct task, detail field, and logical text offset, accounting for view scrolling and wrapped description lines. The menu should offer Copy for the clicked value (at minimum the clicked ID or title, and other copyable detail values where useful) and Edit for editable fields that opens the task editor focused on the clicked field with the caret at the exact clicked position (clamped to a valid position at line boundaries). For non-editable values such as the ID, provide Copy and any appropriate navigation action instead of an invalid caret position. Right-click must not follow links or trigger existing left-click behavior. Menu actions must use the explicit clicked target rather than stale currentDetail or selectedTask state.

Acceptance criteria:
- Right-clicking anywhere in the details content opens a menu anchored to the pointer for the clicked task and field; the menu clamps to screen edges and Esc/outside click closes it.
- Copy copies the exact clicked ID, title, or other clicked detail value to the clipboard.
- Edit opens the task editor focused on the clicked editable field with the caret at the exact clicked rune; wrapped description rows/columns map to the corresponding logical line and column, with boundary clamping.
- Right-clicking a link does not follow it, and the existing tasks-list menu behavior is unchanged.
- Menu actions still target the clicked task/field if underlying selection or detail state changes; tests cover click-to-field/cursor resolution, scrolled and wrapped details, copy targets, edit caret, and menu actions.

Reference: internal/ui/mouse.go, internal/ui/ui.go, internal/ui/prompts.go.
