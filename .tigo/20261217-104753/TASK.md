# Add named color themes with custom theme files

- STATUS: CLOSED
- PRIORITY: 40
- TAGS: config, theme, ui

Tigo currently hardcodes ANSI colors and only exposes frame_style. Digo centralizes colors in internal/ui/theme (Palette -> Styles) with built-in dark/light palettes and custom TOML palettes loaded from a theme directory.

Implement a palette registry for Tigo: background, foreground, accent, muted, border, selection, selected, error, success, warning. Ship built-in dark/light plus a few named themes (e.g. catppuccin-mocha/latte, dracula, nord, gruvbox, solarized, tokyo-night). Replace hardcoded colors in internal/ui with palette-derived styles. Add theme and ui.theme_dir config keys; unknown names fall back to default with a footer/log warning. Apply theme changes on config reload (Alt+R).

Acceptance criteria:
- All TUI views and dialogs use palette tokens; no stray ANSI color literals in view code.
- Built-in and custom TOML palettes validate required colors and reject unknown fields; invalid files are reported without blocking startup.
- Light palette remains readable on dark terminals because every line paints background and foreground.
- Unit tests cover registry lookup/fallback, custom theme loading, validation errors, and style generation.

Reference: digo internal/ui/theme/theme.go, styles.go, custom.go and docs/THEMES.md.
