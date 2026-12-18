package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/MPCodeWriter21/Tigo/internal/config"
	"github.com/MPCodeWriter21/Tigo/internal/ui/theme"
	"github.com/MPCodeWriter21/Tigo/pkg/logs"
	"github.com/MPCodeWriter21/Tigo/pkg/utils"
)

const testCustomTheme = `name = "fancy"
description = "Test custom palette"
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
`

func preserveThemeState(t *testing.T) {
	t.Helper()
	oldTheme, oldWarning := activeTheme, themeWarning
	t.Cleanup(func() {
		theme.ResetRegistry()
		activeTheme, themeWarning = oldTheme, oldWarning
	})
}

func writeTempTheme(t *testing.T, dir, name, content string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestApplyThemeConfigLoadsCustomThemeAndReportsUnknown(t *testing.T) {
	preserveThemeState(t)
	dir := t.TempDir()
	writeTempTheme(t, dir, "fancy.toml", testCustomTheme)
	logs.Clear()
	t.Cleanup(logs.Clear)

	conf := config.DefaultConfig()
	conf.Theme = "FANCY"
	conf.UI.ThemeDir = dir
	warnings := applyThemeConfig(conf, true)
	if len(warnings) != 0 || themeWarning != "" {
		t.Fatalf("valid custom theme warnings = %v, themeWarning=%q", warnings, themeWarning)
	}
	if activeTheme.Palette.Name != "fancy" {
		t.Fatalf("active theme = %q, want fancy", activeTheme.Palette.Name)
	}
	if activeTheme.Palette.Background != "#101820" {
		t.Fatalf("active background = %q, want #101820", activeTheme.Palette.Background)
	}
	if !strings.Contains(activeTheme.Screen.Code(), "48;2;16;24;32") {
		t.Fatalf("screen code = %q, want custom background RGB", activeTheme.Screen.Code())
	}

	// The custom theme can override a built-in palette by name.
	override := strings.Replace(testCustomTheme, `name = "fancy"`, `name = "digo-dark"`, 1)
	writeTempTheme(t, dir, "override.toml", override)
	conf.Theme = "default"
	applyThemeConfig(conf, true)
	if activeTheme.Palette.Background != "#101820" {
		t.Fatalf("built-in override background = %q, want #101820", activeTheme.Palette.Background)
	}

	// Unknown themes fall back to the default palette with footer and log warnings.
	logs.Clear()
	conf.Theme = "ghost-theme"
	warnings = applyThemeConfig(conf, true)
	if activeTheme.Palette.Background != theme.Default().Background {
		t.Fatalf("fallback background = %q, want default", activeTheme.Palette.Background)
	}
	if len(warnings) != 1 || !strings.Contains(warnings[0], `unknown theme "ghost-theme"`) {
		t.Fatalf("fallback warnings = %v", warnings)
	}
	if themeWarning != warnings[0] {
		t.Fatalf("themeWarning = %q, want %q", themeWarning, warnings[0])
	}
	var logged bool
	for _, entry := range logs.Entries() {
		if entry.Level == logs.LevelWarn && strings.Contains(entry.Message, `unknown theme "ghost-theme"`) {
			logged = true
		}
	}
	if !logged {
		t.Fatal("unknown theme warning was not logged")
	}
	stripped := utils.AllANSIRegex.ReplaceAllString(statusBarStyled("Showing 0 of 0", ""), "")
	if !strings.Contains(stripped, "! "+themeWarning) {
		t.Fatalf("status bar = %q, want theme warning", stripped)
	}
	if !strings.Contains(statusBarStyled("Showing 0 of 0", ""), activeTheme.Warning.Code()) {
		t.Fatal("status bar warning not rendered with palette warning style")
	}
}

func TestApplyThemeConfigReportsInvalidFilesAndReloadRemovesThemes(t *testing.T) {
	preserveThemeState(t)
	dir := t.TempDir()
	writeTempTheme(t, dir, "fancy.toml", testCustomTheme)
	badPath := writeTempTheme(t, dir, "bad.toml", "name = \"bad\"\nunknown_field = true\n")
	logs.Clear()
	t.Cleanup(logs.Clear)

	conf := config.DefaultConfig()
	conf.Theme = "fancy"
	conf.UI.ThemeDir = dir
	warnings := applyThemeConfig(conf, true)
	if len(warnings) != 1 || !strings.Contains(warnings[0], badPath) {
		t.Fatalf("invalid file warnings = %v, want bad.toml", warnings)
	}
	if activeTheme.Palette.Name != "fancy" {
		t.Fatalf("valid theme was blocked by invalid file: %q", activeTheme.Palette.Name)
	}

	// Removing the custom file and reloading resets the registry, so the theme
	// is now unknown and falls back to default with a warning.
	if err := os.Remove(filepath.Join(dir, "fancy.toml")); err != nil {
		t.Fatal(err)
	}
	warnings = applyThemeConfig(conf, true)
	joined := strings.Join(warnings, "\n")
	if !strings.Contains(joined, "bad.toml") || !strings.Contains(joined, `unknown theme "fancy"`) {
		t.Fatalf("reload warnings = %v, want bad.toml and unknown fancy", warnings)
	}
	if activeTheme.Palette.Name != theme.Default().Name {
		t.Fatalf("active theme after removal = %q, want default", activeTheme.Palette.Name)
	}
}

func TestExpandThemeDir(t *testing.T) {
	dir := t.TempDir()
	if got, err := expandThemeDir(dir); err != nil || got != filepath.Clean(dir) {
		t.Fatalf("absolute theme dir = %q, %v; want %q", got, err, filepath.Clean(dir))
	}
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if got, err := expandThemeDir("themes/custom"); err != nil || got != filepath.Join(cwd, "themes", "custom") {
		t.Fatalf("relative theme dir = %q, %v; want under cwd", got, err)
	}
	wantDefault, err := defaultThemeDir()
	if err != nil {
		t.Fatal(err)
	}
	if got, err := expandThemeDir(""); err != nil || got != wantDefault {
		t.Fatalf("empty theme dir = %q, %v; want %q", got, err, wantDefault)
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	if got, err := expandThemeDir("~/themes"); err != nil || got != filepath.Join(home, "themes") {
		t.Fatalf("tilde theme dir = %q, %v; want %q", got, err, filepath.Join(home, "themes"))
	}
}

func TestDueDateStyleUsesPaletteTokens(t *testing.T) {
	preserveThemeState(t)
	activeTheme = theme.NewStyles(theme.Light)
	now := time.Now()

	cases := []struct {
		name string
		at   *time.Time
		want theme.Style
	}{
		{"nil", nil, activeTheme.WarningBold},
		{"past", timePtr(now.Add(-time.Hour)), activeTheme.ErrorBold},
		{"soon", timePtr(now.Add(12 * time.Hour)), activeTheme.WarningBold},
		{"two days", timePtr(now.Add(36 * time.Hour)), activeTheme.Warning},
		{"this week", timePtr(now.Add(5 * 24 * time.Hour)), activeTheme.AccentBold},
		{"later", timePtr(now.Add(10 * 24 * time.Hour)), activeTheme.Accent},
	}
	for _, tc := range cases {
		if got := dueDateStyle(tc.at); got.Code() != tc.want.Code() {
			t.Errorf("%s dueDateStyle code = %q, want %q", tc.name, got.Code(), tc.want.Code())
		}
	}
}

func timePtr(t time.Time) *time.Time { return &t }

func TestLightPalettesPaintBackgroundAndForegroundEveryLine(t *testing.T) {
	for _, name := range []string{"digo-light", "catppuccin-latte", "gruvbox-light", "solarized-light"} {
		t.Run(name, func(t *testing.T) {
			palette, ok := theme.Get(name)
			if !ok {
				t.Fatalf("built-in light palette %q missing", name)
			}
			styles := theme.NewStyles(palette)
			br, bg, bb, _ := palette.Background.RGB()
			fr, fg, fb, _ := palette.Foreground.RGB()
			bgCode := fmt.Sprintf("48;2;%d;%d;%d", br, bg, bb)
			fgCode := fmt.Sprintf("38;2;%d;%d;%d", fr, fg, fb)

			for _, content := range []string{
				"plain",
				styles.Error.Render("error"),
				styles.Success.Render("success") + " " + styles.Link.Render("link"),
				styles.DetailHighlight.Render("selected"),
			} {
				line := styles.Line(content)
				if !strings.HasPrefix(line, styles.Screen.Prefix()) {
					t.Fatalf("line does not start with screen style: %q", line)
				}
				if !strings.Contains(line, bgCode) || !strings.Contains(line, fgCode) {
					t.Fatalf("line missing palette background/foreground %s/%s: %q", bgCode, fgCode, line)
				}
				rest := line[len(styles.Screen.Prefix()):]
				for {
					index := strings.Index(rest, theme.Reset())
					if index < 0 {
						break
					}
					after := rest[index+len(theme.Reset()):]
					if after != "" && !strings.HasPrefix(after, styles.Screen.Code()) {
						t.Fatalf("reset not followed by screen background/foreground: %q", line)
					}
					rest = after
				}
			}
		})
	}
}

func TestViewCodeHasNoStrayANSIColorLiterals(t *testing.T) {
	colorLiteral := regexp.MustCompile(`\\x1b\[[0-9;]*m`)
	gocuiColor := regexp.MustCompile(`gocui\.Color[A-Z]|Get256Color`)
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") || strings.HasSuffix(entry.Name(), "_test.go") {
			continue
		}
		data, err := os.ReadFile(entry.Name())
		if err != nil {
			t.Fatal(err)
		}
		if loc := colorLiteral.FindIndex(data); loc != nil {
			t.Errorf("%s contains hardcoded ANSI color literal at offset %d", entry.Name(), loc[0])
		}
		if loc := gocuiColor.FindIndex(data); loc != nil {
			t.Errorf("%s contains hardcoded gocui color attribute at offset %d", entry.Name(), loc[0])
		}
	}
}
