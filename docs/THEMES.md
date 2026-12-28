# Themes

Tigo renders its TUI with palette-derived RGB styles. Every rendered line
paints both the palette background and foreground, so light palettes stay
readable on dark terminals.

## Built-in themes

- `classic` (default; `default` is an alias) — original Tigo 1.0/1.1 ANSI
  terminal color scheme: white text, cyan accents, green titles/links, blue
  priority/detail links, yellow tags/due dates, red errors, and green active
  frames.
- `digo-dark`, `digo-light`
- `catppuccin-mocha`, `catppuccin-latte`
- `dracula`
- `nord`
- `gruvbox-dark`, `gruvbox-light`
- `solarized-dark`, `solarized-light`
- `tokyo-night`
- `one-dark`
- `monokai`

Set `theme` in `config.yaml`, or select it from the in-TUI Settings screen under
Appearance. The theme picker lists available options and previews the
highlighted theme live; `Enter` or click applies it and `Esc` restores the
previous theme. Press `Alt+R` to reload configuration and apply theme changes.

Unknown names fall back to the default palette and show a warning in the
status bar and logs.

## Custom themes

Custom palettes are TOML files loaded from `ui.theme_dir`:

- Empty `ui.theme_dir` uses `<user-config-dir>/tigo/themes`.
- Relative paths resolve against the directory where Tigo started.
- `~` expands to the home directory.
- A missing directory is not an error.

Example:

```toml
name = "my-theme"
description = "Optional description"
background = "#101820"
foreground = "#f0f4f8"
accent = "#22aaff"
muted = "#7f8fa6"
border = "#2b3a4a"
selection = "#1d3b5c"
selected = "#19324e"
error = "#ff5566"
success = "#55cc88"
warning = "#ffcc44"
```

Rules:

- `name` is required and must start with a letter or digit; it may contain
  letters, digits, dots, dashes, and underscores.
- `description` is optional (defaults to `Custom theme`).
- All ten color keys are required: `background`, `foreground`, `accent`,
  `muted`, `border`, `selection`, `selected`, `error`, `success`, `warning`.
- Colors must be `#rgb` or `#rrggbb`.
- Unknown fields are rejected.
- Duplicate names are rejected; the first file wins.
- Invalid files are skipped and reported without blocking startup.
- A custom palette can override a built-in palette by using the same name.
