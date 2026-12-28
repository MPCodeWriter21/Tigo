# Document mouse controls and opt-out behavior

- STATUS: CLOSED
- PRIORITY: 20
- TAGS: docs, mouse, keymap

`docs/KEYBINDINGS.md` has no Mouse section even though the prior mouse task `20261217-104756` referenced one. It only documents keyboard tables. `README.md` mentions the `ui.mouse` config flag but does not document mouse controls or opt-out behavior.

Add a complete Mouse section to `docs/KEYBINDINGS.md` covering: `ui.mouse: true/false` opt-out and live reload; action-bar chip actions; task-list click, double-click, right-click context menu, hover, and wheel; details left-click links and right-click Copy/Edit menu with exact caret placement; editable fields click-to-focus/caret; settings mouse controls; commit/branch dialog controls; search and autocomplete mouse behavior and outside-click dismissal; delete confirmation safe button semantics; help popup dismissal; modal blocking of background clicks/wheel; and keyboard equivalence. Update README mouse config docs or link to the keybindings mouse section. Keep all claims accurate to the implemented behavior and note any platform/terminal mouse limitations discovered.

Acceptance criteria:
- docs/KEYBINDINGS.md has a discoverable Mouse section listing controls by view/popup and the ui.mouse opt-out.
- README documents or links to mouse controls consistently.
- Delete confirmation, popup/modal focus behavior, context menu hover, details menu, autocomplete, git dialogs, settings, and wheel coverage are covered without stale claims.
- Documentation matches implemented behavior after mouse fixes land.

Reference: docs/KEYBINDINGS.md, README.md, internal/ui/mouse.go, internal/ui/settings.go, internal/ui/git.go, internal/ui/autocomplete.go.
