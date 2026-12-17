# Tigo CLI JSON contract

Tigo emits machine-readable JSON when a command is invoked with `--json`,
`--format json`, or `--format=json`. Human-readable output is unchanged when
these flags are absent.

## Envelope

Every successful command writes exactly one JSON object to stdout with this
shape:

```json
{
  "schema": "tigo.cli/v1",
  "command": "list",
  "data": []
}
```

| Field     | Type   | Description                                      |
|-----------|--------|--------------------------------------------------|
| `schema`  | string | Always `"tigo.cli/v1"` for this contract.        |
| `command` | string | Name of the command that produced the payload.   |
| `data`    | any    | Command-specific payload described below.        |

Errors are written to stderr and the process exits non-zero. Errors never
write prose to stdout, and a failed command does not emit an envelope.

## Payloads

### Task object

Used by `create`, `show`, `edit`, and as array elements in `list`, `search`,
`top`, `next`, and `overdue`.

| Field         | Type     | Notes                                                  |
|---------------|----------|--------------------------------------------------------|
| `id`          | string   | Task ID formatted `YYYYMMDD-HHmmss`.                   |
| `title`       | string   | Task title.                                            |
| `status`      | string   | Task status such as `OPEN` or `CLOSED`.                |
| `priority`    | integer  | Non-negative priority.                                 |
| `tags`        | string[] | Tags in display order; empty array when there are none. |
| `due`         | string?  | Raw due date text; omitted when unset.                 |
| `due_rfc3339` | string?  | Parsed due instant in RFC3339; omitted when unset.     |
| `description` | string?  | Description; included by `create`, `show`, and `edit`. |

### Commands

| Command   | `data` type              | Notes                                             |
|-----------|--------------------------|---------------------------------------------------|
| `create`  | Task object              | Includes `description`.                           |
| `list`    | Task object array        | Includes all matching tasks.                      |
| `show`    | Task object              | Includes `description`.                           |
| `edit`    | Task object              | Includes `description`.                           |
| `delete`  | Result object            | `{ "id", "ok" }`, plus `recoverable` and `trash_entry` when moved to trash. |
| `undo`    | Result object            | Restores a trashed task; same recoverable fields. |
| `close`   | Result object            | `{ "id", "status", "ok" }`.                       |
| `open`    | Result object            | `{ "id", "status", "ok" }`.                       |
| `tags`    | Tag count array          | `{ "tag": string, "count": integer }`.            |
| `top`     | Task object array        | Up to the requested number of tasks.              |
| `next`    | Task object array        | Zero or one upcoming task.                        |
| `overdue` | Task object array        | Overdue tasks.                                    |
| `search`  | Task object array        | Matching tasks.                                   |
| `stats`   | Stats object             | Fields below.                                     |

The stats object has integer fields `total`, `open`, `closed`, `other`, and
`overdue`.

## Compatibility

The schema identifier changes only for breaking changes. Within
`tigo.cli/v1`, new optional fields and new commands may be added. Existing
field names, types, and meanings remain stable. Clients should ignore unknown
fields and tolerate optional fields being omitted.
