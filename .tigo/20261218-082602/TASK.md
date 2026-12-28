# Add mouse support to the Settings screen

- STATUS: CLOSED
- PRIORITY: 55
- TAGS: ui, mouse, settings

The Settings screen has no MouseLeft handlers. Clicking a settings row moves the settings view cursor, but renderSettings resets the cursor from `settingsState.Selected`, so no row becomes selected. Header rows cannot be clicked to collapse/expand, bool/enum rows cannot be clicked to toggle, editable rows cannot be clicked to open settingsInput, and the Save/Revert/Defaults/Open Editor/Close footer actions have no click targets.

Add mouse interaction for Settings while keeping keyboard behavior unchanged. Map clicked content cells through the view origin, visible rows, and row height to the correct settings row. Clicking a group header toggles collapse/expand using the same path as Enter. Clicking a bool/enum row activates/toggles it; clicking an editable row opens its input; read-only rows are no-ops; clicks on messages, footer, or empty space do not select unrelated rows. Focus the appropriate view and keep the selected row visible. Provide mouse-accessible footer actions (with visible affordances when mouse is enabled) that trigger the same save, revert, defaults, external editor, and close handlers as their keyboard shortcuts. Honor ui.mouse false.

Acceptance criteria:
- Clicking any visible settings row selects/activates the same row as keyboard navigation, including after scrolling, search filtering, and group collapse.
- Header clicks toggle groups; bool/enum edits apply and validate; editable rows open settingsInput; read-only rows do nothing.
- Footer Save/Revert/Defaults/Open Editor/Close controls trigger their keyboard-equivalent actions and report errors consistently.
- Clicks on empty/content outside rows or footer controls do nothing; disabled mouse leaves the screen keyboard-only.
- Tests cover row/origin mapping, header toggle, bool/enum/editable/read-only activation, footer actions, and mouse-disabled behavior.

Reference: internal/ui/settings.go, internal/ui/mouse.go, internal/config/settings.go.
