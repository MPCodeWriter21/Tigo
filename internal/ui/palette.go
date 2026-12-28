package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/MPCodeWriter21/Tigo/internal/gocui"

	"github.com/MPCodeWriter21/Tigo/internal/config"
	"github.com/MPCodeWriter21/Tigo/internal/ui/theme"
	"github.com/MPCodeWriter21/Tigo/pkg/logs"
)

const (
	altScreenEnter = "\x1b[?1049h"
	altScreenLeave = "\x1b[?1049l"
	showCursor     = "\x1b[?25h"
)

var (
	activeTheme  = theme.NewStyles(theme.Default())
	themeWarning string
)

func paletteColor(color theme.Color) gocui.Attribute {
	r, g, b, err := color.RGB()
	if err != nil {
		r, g, b, _ = theme.Default().Background.RGB()
	}
	return gocui.NewRGBColor(int32(r), int32(g), int32(b))
}

// applyPaletteToView paints every view surface with the active palette.
func applyPaletteToView(v *gocui.View) {
	if v == nil {
		return
	}
	palette := activeTheme.Palette
	if fg, bg, selFg, selBg, frame, title, ok := palette.ClassicViewColors(); ok {
		v.FgColor = fg
		v.BgColor = bg
		v.SelFgColor = selFg
		v.SelBgColor = selBg
		v.FrameColor = frame
		v.TitleColor = title
		if v.Name() == "statusBar" {
			if statusFg, statusBg, ok := palette.ClassicStatusBarColors(); ok {
				v.FgColor = statusFg
				v.BgColor = statusBg
			}
		}
		return
	}
	v.FgColor = paletteColor(palette.Foreground)
	v.BgColor = paletteColor(palette.Background)
	v.SelFgColor = paletteColor(palette.Foreground)
	v.SelBgColor = paletteColor(palette.Selection)
	v.FrameColor = paletteColor(palette.Border)
	v.TitleColor = paletteColor(palette.Accent)
}

func applyPaletteToGui(g *gocui.Gui) {
	if g == nil {
		return
	}
	palette := activeTheme.Palette
	if fg, bg, selFg, selBg, frame, _, ok := palette.ClassicViewColors(); ok {
		g.FgColor = fg
		g.BgColor = bg
		g.FrameColor = frame
		g.SelFgColor = selFg
		g.SelBgColor = selBg
		if currentFrame, ok := palette.ClassicCurrentFrameColor(); ok {
			g.SelFrameColor = currentFrame
		}
		for _, view := range g.Views() {
			applyPaletteToView(view)
		}
		if current := g.CurrentView(); current != nil {
			if currentFrame, ok := palette.ClassicCurrentFrameColor(); ok {
				current.FrameColor = currentFrame
			}
		}
		return
	}
	g.FgColor = paletteColor(palette.Foreground)
	g.BgColor = paletteColor(palette.Background)
	g.FrameColor = paletteColor(palette.Border)
	g.SelFgColor = paletteColor(palette.Foreground)
	g.SelBgColor = paletteColor(palette.Selection)
	g.SelFrameColor = paletteColor(palette.Accent)
	for _, view := range g.Views() {
		applyPaletteToView(view)
	}
	if current := g.CurrentView(); current != nil {
		current.FrameColor = paletteColor(palette.Accent)
	}
}

func themedLine(line string) string {
	return activeTheme.Line(line)
}

func themedBlock(text string) string {
	if text == "" {
		return ""
	}
	parts := strings.Split(text, "\n")
	var builder strings.Builder
	for i, part := range parts {
		if i > 0 {
			builder.WriteString("\n")
		}
		if i == len(parts)-1 && part == "" && len(parts) > 1 {
			continue
		}
		builder.WriteString(activeTheme.Line(part))
	}
	return builder.String()
}

func writeThemed(v *gocui.View, text string) {
	fmt.Fprint(v, themedBlock(text))
}

func writelnThemed(v *gocui.View, text string) {
	fmt.Fprintln(v, themedBlock(text))
}

// statusBarStyled renders the footer status text with palette colors and the
// active theme warning when present.
func statusBarStyled(statusText, gitStatus string) string {
	styled := activeTheme.Footer.Render(statusText) + activeTheme.Footer.Render(" | ") + gitStatus
	if themeWarning != "" {
		styled += activeTheme.Footer.Render(" | ") + activeTheme.Warning.Render("! "+themeWarning)
	}
	return themedLine(styled)
}

func defaultThemeDir() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "tigo", "themes"), nil
}

func expandThemeDir(path string) (string, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return defaultThemeDir()
	}
	if path == "~" || strings.HasPrefix(path, "~/") || strings.HasPrefix(path, `~\`) {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		if path == "~" {
			path = home
		} else {
			path = filepath.Join(home, path[2:])
		}
	}
	if !filepath.IsAbs(path) {
		cwd, err := os.Getwd()
		if err != nil {
			return "", err
		}
		path = filepath.Join(cwd, path)
	}
	return filepath.Clean(path), nil
}

// applyThemeConfig reloads the custom theme registry from conf and installs
// the resolved palette. Invalid files and unknown names never block startup;
// they become warnings shown in the footer and, when requested, the log.
func applyThemeConfig(conf *config.TigoConfig, logWarnings bool) []string {
	if conf == nil {
		conf = config.DefaultConfig()
	}
	warnings := make([]string, 0, 2)
	theme.ResetRegistry()

	dir, err := expandThemeDir(conf.UI.ThemeDir)
	if err != nil {
		raw := strings.TrimSpace(conf.UI.ThemeDir)
		if raw == "" {
			warnings = append(warnings, fmt.Sprintf("default theme directory: %v", err))
		} else {
			warnings = append(warnings, fmt.Sprintf("custom theme directory %q: %v", raw, err))
		}
	} else if palettes, problems := theme.LoadDir(dir); len(palettes) > 0 || len(problems) > 0 {
		theme.Register(palettes...)
		for _, problem := range problems {
			warnings = append(warnings, problem.Error())
		}
	}

	palette, warning := theme.Resolve(conf.Theme)
	if warning != "" {
		warnings = append(warnings, warning)
	}
	activeTheme = theme.NewStyles(palette)
	themeWarning = strings.Join(warnings, "; ")
	if logWarnings {
		for _, warning := range warnings {
			logs.Append(logs.LevelWarn, "Theme: %s", warning)
		}
	}
	return warnings
}

// dueDateStyle picks a palette style for a due date without using hardcoded
// ANSI colors.
func dueDateStyle(dt *time.Time) theme.Style {
	if dt == nil {
		return activeTheme.WarningBold
	}
	now := time.Now()
	if dt.Before(now) {
		return activeTheme.ErrorBold
	}
	if dt.Sub(now) <= 24*time.Hour {
		return activeTheme.WarningBold
	}
	if dt.Sub(now) <= 48*time.Hour {
		return activeTheme.Warning
	}
	if dt.Sub(now) <= 7*24*time.Hour {
		return activeTheme.AccentBold
	}
	return activeTheme.Accent
}
