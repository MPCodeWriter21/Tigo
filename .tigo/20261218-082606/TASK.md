# Fix help popup click dismissal semantics

- STATUS: CLOSED
- PRIORITY: 30
- TAGS: ui, mouse, ux

The help popup binds `MouseLeft` on the entire help view to closeHelp in promptHelpKeybindings. Any left click inside the help content dismisses it immediately, so there is no usable click-to-interact behavior and accidental clicks while reading or scrolling close the popup. There is no explicit clickable Close control.

Change help click handling so clicks on help content do not dismiss the popup. Provide a clear mouse dismissal path, such as a visible clickable Close control/footer chip and click outside the popup; clicking inside content must not close. Keep keyboard Enter/Esc and wheel scrolling working. Closing must restore the originating view and cursor state (including when opened from a view other than tasks). Honor ui.mouse false.

Acceptance criteria:
- Clicking text/content inside the help popup does not close it; keyboard scrolling and wheel still work.
- Clicking an explicit Close control or outside the popup closes it; Enter/Esc still close it.
- Closing returns to the correct originating view and restores cursor state.
- Mouse-disabled mode changes no keyboard behavior.
- Tests cover inside content click retention, Close/outside dismissal, originating view/cursor restoration, and disabled mouse.

Reference: internal/ui/keybinds.go, internal/ui/mouse.go, internal/ui/utils.go.
