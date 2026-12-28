# Complete mouse wheel routing across views and dialogs

- STATUS: CLOSED
- PRIORITY: 55
- TAGS: ui, mouse, ux

`handleMouseWheel` only handles `tasks`, `details`, `logs`, `help`, and `contextMenu`. Every other wheelable view ignores the wheel. Missing coverage includes: settings rows when they overflow, commit file list, branch list, multi-line task description and commit body editors, autocomplete item list, and overflowing dialog/help content. Because the wheel bindings are global, a wheel event over a background list while a modal dialog or popup is open can also scroll/mutate the background view while leaving the modal open.

Implement consistent vertical wheel routing, prioritized to the topmost visible view under the pointer and respecting modal/popup focus containment. Existing tasks/details/logs/help/contextMenu behavior must remain. Add appropriate scroll behavior for the missing lists and multi-line editors: move selection/caret or scroll content without editing text; keep selected/active rows and cursor visible; skip read-only settings rows consistently with keyboard navigation; scroll autocomplete while keeping selection visible; handle overflowing message/help dialogs when they exceed view height. Wheel events outside the active modal/popup must not mutate background selection, text, or dialogs, and must be no-ops when ui.mouse is false.

Acceptance criteria:
- Wheel scrolling works in settings, branches, commitFiles, autoComplete, task description, and commit body, with selection/caret remaining visible and no unintended text edits.
- Existing wheel behavior in tasks/details/logs/help/contextMenu is preserved.
- With any modal dialog open, wheel over background views never changes background selection/content or closes/alters the modal.
- With context menu/autocomplete open, wheel affects only the topmost popup when pointed there and does not mutate underlying lists.
- ui.mouse false disables all wheel handling.
- Tests cover each newly supported view, short/long content, origin/cursor visibility, modal background blocking, popup priority, and disabled mouse.

Reference: internal/ui/mouse.go, internal/ui/ui.go, internal/ui/settings.go, internal/ui/git.go, internal/ui/autocomplete.go, internal/ui/prompts.go.
