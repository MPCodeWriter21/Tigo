# Add live search filtering with match counts

- STATUS: CLOSED
- PRIORITY: 70
- TAGS: search, ui, ux

Tigo applies task search only after Enter and shows a separator plus search query line. Digo's Explorer filter updates on every keystroke, shows a notice with the visible/total count, and keeps prompts open on invalid input.

Make Tigo search incremental: filter the task list as the query is typed, show a match count (e.g. 3 of 12 tasks) in the search/status area, support Esc to clear, Up to recall the previous query, and preserve regex behavior and tag-click filtering. Highlight matches in the task list and details. Avoid rebuilding expensive views unnecessarily while typing.

Acceptance criteria:
- Typing in the search prompt updates the visible tasks live without pressing Enter.
- Status shows visible/total counts; invalid patterns do not crash or clear the query unexpectedly.
- Esc clears the query and restores the full list; previous-query recall still works.
- Tests cover incremental filtering, regex/tag filters, clear, recall, and match counts.

Reference: digo internal/ui/screens/explorer_search.go.
