package theme

import (
	"slices"
	"strings"
	"testing"
)

func TestBuiltinRegistryAndLookup(t *testing.T) {
	t.Cleanup(ResetRegistry)
	ResetRegistry()

	names := Names()
	for _, want := range []string{
		"classic", "digo-dark", "digo-light", "catppuccin-mocha", "catppuccin-latte",
		"dracula", "nord", "gruvbox-dark", "gruvbox-light",
		"solarized-dark", "solarized-light", "tokyo-night", "one-dark", "monokai",
	} {
		if !slices.Contains(names, want) {
			t.Fatalf("built-in names missing %q: %v", want, names)
		}
	}

	if Default().Name != "classic" {
		t.Fatalf("Default().Name = %q, want classic", Default().Name)
	}
	for _, query := range []string{"default", "DEFAULT", "classic", "CLASSIC", "digo-dark", "DIGO-DARK", " nord "} {
		if _, ok := Get(query); !ok {
			t.Fatalf("Get(%q) failed, want found", query)
		}
	}
	palette, ok := Get("default")
	if !ok || palette.Name != "classic" {
		t.Fatalf("Get(default) = %q, %v; want classic, true", palette.Name, ok)
	}
	if !palette.Classic() {
		t.Fatal("default palette should use the classic ANSI variant")
	}
	if _, ok := Get("not-a-theme"); ok {
		t.Fatal("Get(not-a-theme) succeeded, want unknown")
	}

	for _, palette := range List() {
		if err := palette.Validate(); err != nil {
			t.Errorf("built-in %s failed validation: %v", palette.Name, err)
		}
	}
	if len(List()) != len(builtins) {
		t.Fatalf("List() returned %d palettes, want %d", len(List()), len(builtins))
	}
}

func TestResolveFallsBackToDefaultWithWarning(t *testing.T) {
	t.Cleanup(ResetRegistry)
	ResetRegistry()

	palette, warning := Resolve("does-not-exist")
	if palette.Name != Default().Name {
		t.Fatalf("fallback palette = %q, want %q", palette.Name, Default().Name)
	}
	if !strings.Contains(warning, `unknown theme "does-not-exist"`) || !strings.Contains(warning, Default().Name) {
		t.Fatalf("fallback warning = %q", warning)
	}
	if _, warning := Resolve("DRACULA"); warning != "" {
		t.Fatalf("known theme warning = %q, want empty", warning)
	}
}

func TestRegisterReplacesAndResetRegistryRestores(t *testing.T) {
	t.Cleanup(ResetRegistry)
	ResetRegistry()

	custom := Nord
	custom.Name = "Nord"
	custom.Background = "#010203"
	Register(custom)

	got, ok := Get("nord")
	if !ok || got.Background != "#010203" {
		t.Fatalf("registered override = %q, %v; want #010203", got.Background, ok)
	}
	if got.Name != "Nord" {
		t.Fatalf("registered name = %q, want Nord", got.Name)
	}

	extra := Nord
	extra.Name = "my-theme"
	Register(extra)
	if got, ok := Get("MY-THEME"); !ok || got.Name != "my-theme" {
		t.Fatalf("Get(MY-THEME) = %q, %v; want my-theme", got.Name, ok)
	}

	ResetRegistry()
	got, ok = Get("nord")
	if !ok || got.Background == "#010203" {
		t.Fatalf("ResetRegistry did not restore built-in nord: %+v, %v", got, ok)
	}
	if _, ok := Get("my-theme"); ok {
		t.Fatal("custom palette survived ResetRegistry")
	}
}

func TestPaletteValidate(t *testing.T) {
	valid := Default()
	if err := valid.Validate(); err != nil {
		t.Fatalf("default palette invalid: %v", err)
	}

	short := valid
	short.Background = "#abc"
	if err := short.Validate(); err != nil {
		t.Fatalf("#rgb color should validate: %v", err)
	}
	if r, g, b, err := short.Background.RGB(); err != nil || r != 0xaa || g != 0xbb || b != 0xcc {
		t.Fatalf("#abc = %d,%d,%d,%v; want 170,187,204", r, g, b, err)
	}

	cases := []struct {
		name   string
		mutate func(*Palette)
		want   string
	}{
		{"bad name", func(p *Palette) { p.Name = "-bad name" }, "must start with a letter or digit"},
		{"empty name", func(p *Palette) { p.Name = "" }, "must start with a letter or digit"},
		{"bad background", func(p *Palette) { p.Background = "red" }, "background color"},
		{"missing foreground", func(p *Palette) { p.Foreground = "" }, "foreground color"},
		{"bad accent", func(p *Palette) { p.Accent = "#12345" }, "accent color"},
		{"bad muted", func(p *Palette) { p.Muted = "#gggggg" }, "muted color"},
		{"bad border", func(p *Palette) { p.Border = "" }, "border color"},
		{"bad selection", func(p *Palette) { p.Selection = "abc" }, "selection color"},
		{"bad selected", func(p *Palette) { p.Selected = "#12" }, "selected color"},
		{"bad error", func(p *Palette) { p.Error = "#zzzzzz" }, "error color"},
		{"bad success", func(p *Palette) { p.Success = "" }, "success color"},
		{"bad warning", func(p *Palette) { p.Warning = "#1234567" }, "warning color"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := valid
			tc.mutate(&p)
			err := p.Validate()
			if err == nil {
				t.Fatal("Validate succeeded, want error")
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("Validate error = %q, want substring %q", err, tc.want)
			}
		})
	}
}
