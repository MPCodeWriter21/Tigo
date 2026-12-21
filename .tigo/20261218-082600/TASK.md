# Target context menu actions to the right-clicked task

- STATUS: CLOSED
- PRIORITY: 80
- TAGS: ui, mouse, data-safety

The task context menu stores `taskMenu.TaskID` when opened, but no menu action uses it. Open, Edit, Toggle Status, Copy, and Delete operate through ambient `selectedTask` / `tasks` state. Wheel events over the task list behind an open menu are handled by handleMouseWheel and change selectedTask while the menu remains open, so subsequent Edit/Delete/Copy can act on a different task than the one right-clicked. Reloads or other programmatic selection changes create the same mismatch.

Copy is broken even without a selection change: contextMenuExecute closes the menu and then calls the action with the contextMenu view as `v`. The Copy action calls copyLine on that view, reading the clicked context-menu row and copying the menu label (and possibly ANSI-styled text) instead of the target task's content.

Make menu actions use an explicit captured target (task ID, plus field/caret for the details menu) rather than ambient selection. Capture the target when the menu opens; resolve it by ID when an action executes; close or disable the menu safely if the target disappears. Do not let wheel/list/background events mutate the target while the menu is open. Ensure Copy copies clean task content for the captured target, not a menu row, and pass the correct view/context to every action. Preserve right-click retargeting through a new right-click and Esc/outside-click cancellation.

Acceptance criteria:
- Context menu actions Edit, Delete, Toggle Status, Copy, and Open always target the task that was right-clicked, even if selection or task list changes before the action runs.
- Wheel or clicks over background views do not retarget an open context menu.
- Copy copies the captured task's clean text/content without ANSI escapes or menu labels.
- A deleted/removed target causes a safe no-op/close instead of acting on another task.
- Right-clicking another task opens a correctly retargeted menu; Esc and outside clicks close without action.
- Tests cover captured target resolution, wheel/background interference, stale target, copy payload, and all menu actions.

Reference: internal/ui/mouse.go, internal/ui/ui.go, internal/ui/prompts.go, internal/ui/utils.go.
