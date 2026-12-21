# Prevent passive pointer motion from moving view cursors

- STATUS: CLOSED
- PRIORITY: 75
- TAGS: ui, mouse, ux

gocui enables mouse support with `screen.EnableMouse()` and no flags; tcell defaults that to MouseMotionEvents (`?1003h`), so passive pointer motion arrives continuously. The gocui tcell driver converts pure motion (no buttons/wheel) into an eventMouse with Key(0), and `Gui.onKey` unconditionally runs `v.SetCursor(mx-v.x0-1, my-v.y0-1)` for every mouse event before dispatching bindings. Therefore merely moving the pointer over a view changes that view's cursor even without a click: hover over a focused editable field can move its insertion caret; hover over sort/commit lists moves the row later acted on by Enter; hover over details can shift currentDetail/highlight on the next updateViews; context menu/autocomplete view cursors drift. This also makes hover implementation depend on mutated cursor state.

Change mouse event routing (driver integration/fork or equivalent guard) so passive motion never calls SetCursor and never mutates view cursor, selection, scroll origin, or edit caret. Button clicks must still set the cursor at click position before handlers run. Deliver pointer-motion events through a dedicated hover mechanism to only the popup/view handlers that need hover, without making motion execute actions or change command selection. Keep motion completely inert when ui.mouse is false.

Acceptance criteria:
- Moving the pointer over tasks, details, logs, settings, sort, commitFiles, branches, task editor fields, context menu, and autocomplete without clicking changes no cursor, caret, selection, highlight, or origin.
- Typing after moving the pointer edits at the previous real caret; keyboard Enter/activation still uses the keyboard-selected row.
- Left/right clicks still position the cursor and focus/activate as specified by their handlers.
- Hover-aware popups receive motion events only through the explicit hover path and never execute actions on motion.
- Tests cover passive motion over editable and list views, no state mutation, click cursor placement, hover delivery, and mouse-disabled mode.

Reference: internal/ui/mouse.go, gocui gui.go onKey, gocui tcell_driver.go, tcell tscreen.go EnableMouse.
