# Task deletion and recovery

Deleting a task in Tigo is recoverable by default. The task directory is moved
to a project-local trash directory at `<tigo-root>/.trash/` together with a
metadata record containing the task ID, title, and deletion time. The
original directory layout is preserved, so restoring puts back every file,
including attachments and custom task metadata.

## CLI

- `tigo -c delete <id>` moves the task to trash and prints the trash entry
  name. Use `tigo -c undo` to restore the most recent deletion, or
  `tigo -c undo <id>` to restore a specific trashed task.
- Permanent deletion is explicit: `tigo -c delete <id> --permanent --yes`.
  Omitting `--yes` fails without touching the task.
- `--json` wraps delete and undo responses in the versioned `tigo.cli/v1`
  envelope. Recoverable deletes include `recoverable: true` and
  `trash_entry`.

## TUI

- `d` opens a danger-styled confirmation dialog, then moves the task to trash.
- After a deletion the footer shows `u: Undo delete <id>`, and the log reports
  the trash entry. Press `u` to restore it.
- The right-click context menu includes `Undo Delete` when trash has an entry.

## Git change tracking

Delete followed by undo in the same session cancels out, leaving no delete or
restore entry in the generated commit message. Restoring a task deleted in an
earlier session records a `Restore` action. Restore refuses to overwrite an
existing task directory and leaves the trash copy intact on conflict.
