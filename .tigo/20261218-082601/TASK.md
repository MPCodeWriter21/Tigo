# Fix action bar chip hit testing and action view context

- STATUS: CLOSED
- PRIORITY: 70
- TAGS: ui, mouse, ux

`buildActionBarText` calculates each chip's Start/End columns from the action-bar text starting at column 0. `updateViews` prepends `Showing X of Y | ` before that text when building `statusText` for the statusBar view. `mouseStatusBarLeft` hit-tests the raw status-bar cursor column against `activeActionChips` without subtracting the prefix, so chip hit zones are shifted left by the width of the search-count prefix (and change whenever the counts change width). Clicks on a chip can miss it or invoke a neighboring action.

The action bar also invokes handlers with the statusBar view instead of the active content view. In particular, Help calls promptHelpKeybindings(g, statusBar); help filters shortcuts for the statusBar view and closeHelp restores focus to statusBar rather than tasks/details/logs.

Fix chip geometry against the final rendered status text, accounting for the search-count prefix, separators, warning/status suffix, ANSI styling, and display-width mapping. Hit testing must match the actual visible cells of each chip. Route action bar actions with the active originating view context so Help lists the active view's shortcuts and restores focus to it; other actions must behave the same as their keyboard equivalents. Hide chips and make clicks no-ops when ui.mouse is false.

Acceptance criteria:
- Clicking anywhere in each chip's visible extent triggers exactly that action for all search count widths and terminal widths.
- Clicking between chips or on non-chip status text triggers nothing.
- Help launched from the action bar shows the active view's bindings and closes to the originating view and cursor state.
- Chips are hidden and no actions fire when ui.mouse is false.
- Tests cover prefix offsets with varying counts, each chip boundary, help context/return focus, and mouse-disabled behavior.

Reference: internal/ui/mouse.go, internal/ui/ui.go, internal/ui/keybinds.go, internal/ui/palette.go.
