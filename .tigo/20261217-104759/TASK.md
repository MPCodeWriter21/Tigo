# Wrap CLI JSON output in a versioned envelope

- STATUS: CLOSED
- PRIORITY: 55
- TAGS: cli, automation

Tigo can now emit JSON with --json/--format json, but each command returns a bare task/array/stats object with no schema marker. Digo uses a stable digo.cli/v1 envelope and documents additive compatibility rules in docs/CLI.md.

Define a tigo.cli/v1 JSON envelope (e.g. schema, command, data, or equivalent) for every JSON-producing command, keep field names/types stable, and document the contract. Preserve human output unchanged. Update tests to assert the envelope and representative payloads.

Acceptance criteria:
- Every --json command emits valid JSON containing a tigo.cli/v1 schema marker and the command name.
- Task fields (id, title, status, priority, tags, due/due_rfc3339) and stats/tag payloads have documented, tested types.
- Errors remain on stderr with non-zero exit and do not mix prose into stdout.

Reference: digo docs/CLI.md (JSON envelope), internal/cli/schema.
