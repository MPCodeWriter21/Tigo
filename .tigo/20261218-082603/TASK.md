# Add mouse support to commit file and branch lists

- STATUS: CLOSED
- PRIORITY: 55
- TAGS: ui, mouse, git

The git commit dialog and branch switcher have lists with no mouse bindings. In the commit dialog, clicking `commitFiles` only moves the view cursor; it does not focus the list or toggle the clicked file's checkbox. In the branch popup, clicking `branches` moves the view cursor but does not update `selectedBranch`, so a subsequent Enter switches whichever branch keyboard state had selected rather than the clicked branch. There is no mouse way to select/toggle/activate these dialog list items.

Add mouse interaction for these dialog lists. Clicking a commit file row must focus commitFiles and toggle that row's selected state, rendering the same checkbox state as the keyboard toggle; clicking empty space is a no-op; keyboard scrolling/toggling remains intact. Clicking a branch row must focus the popup and set selectedBranch plus highlight/cursor/origin to that row; double-clicking a branch must activate the branch switch (existing Enter behavior); clicking empty space is a no-op. Keep Esc/close behavior and save/restore focus and cursor correctly. Honor ui.mouse false.

Acceptance criteria:
- Clicking a commit file row focuses the list and toggles exactly that file; repeated clicks toggle back and submitCommit uses the clicked selections.
- Clicking a branch row selects/focuses that branch across scrolled lists; double-clicking switches to that branch; Enter after a single click switches the selected branch.
- Clicks on empty list space, frame/title, or out-of-range rows do nothing and never toggle/switch the wrong item.
- Keyboard navigation and close paths remain functional; mouse-disabled mode is unchanged.
- Tests cover hit mapping with origin/scroll, toggles, branch selection, double-click activation, stale/out-of-range rows, and mouse-disabled behavior.

Reference: internal/ui/git.go, internal/ui/keybinds.go, internal/ui/mouse.go.
