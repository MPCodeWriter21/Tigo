package theme

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const validCustomTheme = `name = "my-theme"
description = "Custom test palette"
background = "#101010"
foreground = "#f0f0f0"
accent = "#00aaff"
muted = "#808080"
border = "#333333"
selection = "#224466"
selected = "#223355"
error = "#cc3333"
success = "#33cc66"
warning = "#ccaa33"
`

func writeThemeFile(t *testing.T, dir, name, content string) {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestLoadDirLoadsValidThemesAndIgnoresNonThemes(t *testing.T) {
	dir := t.TempDir()
	writeThemeFile(t, dir, "my.toml", validCustomTheme)
	writeThemeFile(t, dir, "notes.txt", "ignored")
	writeThemeFile(t, dir, "nested/ignored.toml", validCustomTheme)
	writeThemeFile(t, dir, "short.toml", strings.Replace(validCustomTheme, `name = "my-theme"`, `name = "shorty"`, 1))

	palettes, problems := LoadDir(dir)
	if len(problems) != 0 {
		t.Fatalf("LoadDir problems = %v, want none", problems)
	}
	if len(palettes) != 2 {
		t.Fatalf("LoadDir loaded %d themes, want 2", len(palettes))
	}
	palette, ok := GetByName(palettes, "MY-THEME")
	if !ok {
		t.Fatalf("custom theme missing: %+v", palettes)
	}
	if palette.Description != "Custom test palette" || palette.Accent != "#00aaff" {
		t.Fatalf("custom palette = %+v", palette)
	}
}

func GetByName(palettes []Palette, name string) (Palette, bool) {
	for _, palette := range palettes {
		if strings.EqualFold(palette.Name, name) {
			return palette, true
		}
	}
	return Palette{}, false
}

func TestLoadDirMissingDirectoryIsNotError(t *testing.T) {
	palettes, problems := LoadDir(filepath.Join(t.TempDir(), "missing"))
	if len(palettes) != 0 || len(problems) != 0 {
		t.Fatalf("missing dir = %v, %v; want empty nil", palettes, problems)
	}
	if palettes, problems := LoadDir("  "); len(palettes) != 0 || len(problems) != 0 {
		t.Fatalf("blank dir = %v, %v; want empty nil", palettes, problems)
	}
}

func TestLoadDirReportsInvalidFilesWithoutHidingOthers(t *testing.T) {
	dir := t.TempDir()
	writeThemeFile(t, dir, "good.toml", validCustomTheme)

	unknown := strings.Replace(validCustomTheme, `name = "my-theme"`, `name = "unknown-field"`, 1) + "mystery = 1\n"
	writeThemeFile(t, dir, "unknown.toml", unknown)

	missing := strings.Replace(validCustomTheme, `name = "my-theme"`, `name = "missing-color"`, 1)
	missing = strings.Replace(missing, "accent = \"#00aaff\"\n", "", 1)
	writeThemeFile(t, dir, "missing.toml", missing)

	badColor := strings.Replace(validCustomTheme, `name = "my-theme"`, `name = "bad-color"`, 1)
	badColor = strings.Replace(badColor, `background = "#101010"`, `background = "black"`, 1)
	writeThemeFile(t, dir, "badcolor.toml", badColor)

	badName := strings.Replace(validCustomTheme, `name = "my-theme"`, `name = "-bad name"`, 1)
	writeThemeFile(t, dir, "badname.toml", badName)

	broken := "name = "
	writeThemeFile(t, dir, "broken.toml", broken)

	palettes, problems := LoadDir(dir)
	if len(palettes) != 1 || palettes[0].Name != "my-theme" {
		t.Fatalf("valid theme not loaded alongside invalid files: %+v", palettes)
	}
	if len(problems) != 5 {
		for _, problem := range problems {
			t.Log(problem)
		}
		t.Fatalf("problems = %d, want 5 (one per invalid file)", len(problems))
	}
	joined := ""
	for _, problem := range problems {
		joined += problem.Error() + "\n"
	}
	for _, want := range []string{"unknown.toml", "missing.toml", "badcolor.toml", "badname.toml", "broken.toml"} {
		if !strings.Contains(joined, want) {
			t.Errorf("problems missing %q:\n%s", want, joined)
		}
	}
}

func TestLoadDirRejectsDuplicateNames(t *testing.T) {
	dir := t.TempDir()
	writeThemeFile(t, dir, "a.toml", validCustomTheme)
	writeThemeFile(t, dir, "b.toml", strings.Replace(validCustomTheme, `name = "my-theme"`, `name = "MY-THEME"`, 1))

	palettes, problems := LoadDir(dir)
	if len(palettes) != 1 {
		t.Fatalf("duplicate names loaded %d palettes, want first kept", len(palettes))
	}
	if len(problems) != 1 || !strings.Contains(problems[0].Error(), "also used by") {
		t.Fatalf("duplicate problems = %v, want one duplicate error", problems)
	}
}

func TestLoadDirAcceptsShortHexAndDefaultDescription(t *testing.T) {
	dir := t.TempDir()
	content := strings.ReplaceAll(validCustomTheme, `description = "Custom test palette"`+"\n", "")
	for _, pair := range [][2]string{
		{"#101010", "#112233"}, {"#f0f0f0", "#fff"}, {"#00aaff", "#0af"},
		{"#808080", "#888"}, {"#333333", "#333"}, {"#224466", "#246"},
		{"#223355", "#235"}, {"#cc3333", "#c33"}, {"#33cc66", "#3c6"}, {"#ccaa33", "#ca3"},
	} {
		content = strings.ReplaceAll(content, pair[0], pair[1])
	}
	writeThemeFile(t, dir, "short.toml", content)

	palettes, problems := LoadDir(dir)
	if len(problems) != 0 || len(palettes) != 1 {
		t.Fatalf("LoadDir = %+v, %v", palettes, problems)
	}
	if palettes[0].Description != "Custom theme" {
		t.Fatalf("default description = %q, want Custom theme", palettes[0].Description)
	}
	if palettes[0].Background != "#112233" {
		t.Fatalf("background = %q", palettes[0].Background)
	}
}
