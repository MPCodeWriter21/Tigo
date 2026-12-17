# Make task deletion recoverable with trash and undo

- STATUS: CLOSED
- PRIORITY: 50
- TAGS: cli, data-safety, ux

Tigo delete is permanent (db.DeleteTask calls os.RemoveAll) behind a confirmation dialog. Digo uses trash-backed deletion and undo journals so destructive actions are recoverable and explicit.

Add recoverable deletion for Tigo: move task directories into a trash area instead of deleting immediately (project-local .tigo/.trash or OS trash where practical), record enough metadata to restore, and expose undo in the TUI and CLI. Keep a permanent-delete path behind an explicit flag/confirmation. Update git change tracking so a delete/undo is handled cleanly and show clear danger styling in the confirm dialog.

Acceptance criteria:
- Deleting a task moves it to trash; undo restores the exact task directory and metadata.
- TUI shows an undo action after delete and reports where the task went.
- CLI supports delete (recoverable by default) and permanent delete only with explicit confirmation/flag.
- Concurrent delete/undo cannot corrupt the store; tests cover delete, undo, permanent delete, and restore conflicts.

Reference: digo internal/trash, internal/batch/journal.go, docs/DELETION.md.
