# Add hover selection to task context menu

- STATUS: CLOSED
- PRIORITY: 65
- TAGS: ui, mouse, ux

The task context menu changes selection with arrow keys, j/k, and the mouse wheel, but moving the pointer over menu items does nothing. The mouse audit request specifically calls out missing hover behavior. In gocui v1.1.0, pure mouse-motion events are delivered to dispatch as Key(0) rather than an existing mouse key, so hover cannot be implemented by binding only MouseLeft/MouseRight/MouseWheel.

Implement pointer hover for the context menu: moving the pointer over an enabled item should update the selected menu row and redraw the highlight without executing it. Disabled items must never become the selected item. Moving off the menu should leave the last valid selection or follow a clearly defined behavior. Handle the motion event through a reusable mechanism (for example a motion binding/key, or an updated/forked driver if needed) so the same facility can serve the details context menu added later. Do not fire any action on hover.

Acceptance criteria:
- Moving the pointer over an enabled context-menu item highlights that item and updates the menu selection; arrow keys and wheel still work.
- Hover never selects or executes disabled items, and hover never triggers an action.
- Hover hit-testing is correct for clamped edge anchors, empty space, and menus whose item count changes.
- Hover does nothing when ui.mouse is false.
- Tests cover motion-to-item hit-testing, selection updates, disabled items, and non-execution on hover.

Reference: internal/ui/mouse.go, internal/ui/ui.go, gocui tcell_driver.go mouse handling.
