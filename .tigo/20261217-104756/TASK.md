# Add mouse support with action bar and context menu

- STATUS: CLOSED
- PRIORITY: 65
- TAGS: ui, mouse, ux

Tigo is keyboard-only. Digo has full mouse routing (internal/ui/mouse.go, screens/actions.go, screens/context_menu.go): hover tints, row/tab clicks, double-click primary action, clickable bracketed action chips, popup button hits, and a right-click context menu with shortcuts, disabled items, and danger styling.

Add an opt-out ui.mouse config setting and basic mouse support for Tigo: click to select/focus task rows, click details links, click help/dialog buttons, wheel scroll in task/details/logs views, and right-click a task for a context menu (open, edit, toggle status, copy, delete with danger styling). Add a compact action bar/footer hints for common actions (create, edit, delete, sort, search, help). Keep mouse coordinates correct on resize and popup centering.

Acceptance criteria:
- ui.mouse: false restores keyboard-only behavior and hides mouse-only affordances.
- Clicking rows/tabs/chips/buttons triggers the same actions as keys; right-click menu clamps to screen edges and closes on Esc/outside click.
- Tests cover hit-testing, overflow/edge clamping, double-click window, and disabled/danger menu items.

Reference: digo internal/ui/mouse.go, internal/ui/screens/actions.go, context_menu.go and docs/KEYBINDINGS.md (Mouse section).
