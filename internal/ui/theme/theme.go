// Package theme defines Tigo's color palettes and derived terminal styles.
package theme

import (
	"fmt"
	"strconv"
	"strings"
)

// Color is a validated terminal color in #rgb or #rrggbb form.
type Color string

// RGB parses the color into 8-bit red, green, and blue components.
func (c Color) RGB() (uint8, uint8, uint8, error) {
	value := strings.TrimSpace(string(c))
	if len(value) == 4 && value[0] == '#' {
		value = "#" + string([]byte{value[1], value[1], value[2], value[2], value[3], value[3]})
	}
	if len(value) != 7 || value[0] != '#' {
		return 0, 0, 0, fmt.Errorf("color %q must be #rgb or #rrggbb", string(c))
	}
	parsed, err := strconv.ParseUint(value[1:], 16, 32)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("color %q must be #rgb or #rrggbb", string(c))
	}
	return uint8(parsed >> 16), uint8(parsed >> 8), uint8(parsed), nil
}

// String returns the color's source form.
func (c Color) String() string { return string(c) }

// Palette is a named set of colors. Adding a theme means appending a Palette
// to the registry; rendering code reads only the ten token fields.
type Palette struct {
	Name        string
	Description string

	Background Color
	Foreground Color
	Accent     Color
	Muted      Color
	Border     Color
	Selection  Color
	Selected   Color
	Error      Color
	Success    Color
	Warning    Color

	variant string
}

// Classic reports whether this palette uses the classic ANSI style preset
// restored from Tigo 1.0/1.1.
func (p Palette) Classic() bool { return p.variant == "classic" }

// Classic is the original Tigo ANSI terminal color scheme.
var Classic = Palette{
	Name:        "classic",
	Description: "Classic ANSI colors (Tigo 1.0/1.1 default)",
	Background:  "#000000",
	Foreground:  "#ffffff",
	Accent:      "#00ffff",
	Muted:       "#c0c0c0",
	Border:      "#ffffff",
	Selection:   "#00ffff",
	Selected:    "#00ffff",
	Error:       "#ff0000",
	Success:     "#00ff00",
	Warning:     "#ffff00",
	variant:     "classic",
}

// Dark is the digo-dark palette.
var Dark = Palette{
	Name:        "digo-dark",
	Description: "Digo dark palette",
	Background:  "#0b1017",
	Foreground:  "#d8e2ee",
	Accent:      "#5cc8ff",
	Muted:       "#7b8ca1",
	Border:      "#2a3a4d",
	Selection:   "#17324a",
	Selected:    "#122535",
	Error:       "#ff6b6b",
	Success:     "#5fd38d",
	Warning:     "#f2c14e",
}

// Light is the digo-light palette.
var Light = Palette{
	Name:        "digo-light",
	Description: "Digo light palette",
	Background:  "#f7f9fc",
	Foreground:  "#1d2836",
	Accent:      "#0b6bcb",
	Muted:       "#5b6b80",
	Border:      "#cfd9e6",
	Selection:   "#dcebff",
	Selected:    "#cfe3ff",
	Error:       "#c0362c",
	Success:     "#1f7a4d",
	Warning:     "#9a6700",
}

// CatppuccinMocha is the Catppuccin dark flavor.
var CatppuccinMocha = Palette{
	Name:        "catppuccin-mocha",
	Description: "Catppuccin Mocha (dark)",
	Background:  "#1e1e2e",
	Foreground:  "#cdd6f4",
	Accent:      "#89b4fa",
	Muted:       "#7f849c",
	Border:      "#45475a",
	Selection:   "#313244",
	Selected:    "#292a3d",
	Error:       "#f38ba8",
	Success:     "#a6e3a1",
	Warning:     "#f9e2af",
}

// CatppuccinLatte is the Catppuccin light flavor.
var CatppuccinLatte = Palette{
	Name:        "catppuccin-latte",
	Description: "Catppuccin Latte (light)",
	Background:  "#eff1f5",
	Foreground:  "#4c4f69",
	Accent:      "#1e66f5",
	Muted:       "#8c8fa1",
	Border:      "#ccd0da",
	Selection:   "#dce0e8",
	Selected:    "#e6e9ef",
	Error:       "#d20f39",
	Success:     "#40a02b",
	Warning:     "#df8e1d",
}

// Dracula is the Dracula palette.
var Dracula = Palette{
	Name:        "dracula",
	Description: "Dracula (dark)",
	Background:  "#282a36",
	Foreground:  "#f8f8f2",
	Accent:      "#bd93f9",
	Muted:       "#6272a4",
	Border:      "#44475a",
	Selection:   "#44475a",
	Selected:    "#383a4a",
	Error:       "#ff5555",
	Success:     "#50fa7b",
	Warning:     "#f1fa8c",
}

// Nord is the Nord palette.
var Nord = Palette{
	Name:        "nord",
	Description: "Nord (dark)",
	Background:  "#2e3440",
	Foreground:  "#d8dee9",
	Accent:      "#88c0d0",
	Muted:       "#616e88",
	Border:      "#434c5e",
	Selection:   "#3b4252",
	Selected:    "#434c5e",
	Error:       "#bf616a",
	Success:     "#a3be8c",
	Warning:     "#ebcb8b",
}

// GruvboxDark is the Gruvbox dark palette.
var GruvboxDark = Palette{
	Name:        "gruvbox-dark",
	Description: "Gruvbox (dark)",
	Background:  "#282828",
	Foreground:  "#ebdbb2",
	Accent:      "#83a598",
	Muted:       "#928374",
	Border:      "#3c3836",
	Selection:   "#3c3836",
	Selected:    "#504945",
	Error:       "#fb4934",
	Success:     "#b8bb26",
	Warning:     "#fabd2f",
}

// GruvboxLight is the Gruvbox light palette.
var GruvboxLight = Palette{
	Name:        "gruvbox-light",
	Description: "Gruvbox (light)",
	Background:  "#fbf1c7",
	Foreground:  "#3c3836",
	Accent:      "#076678",
	Muted:       "#928374",
	Border:      "#d5c4a1",
	Selection:   "#ebdbb2",
	Selected:    "#e0d5b0",
	Error:       "#9d0006",
	Success:     "#79740e",
	Warning:     "#b57614",
}

// SolarizedDark is the Solarized dark palette.
var SolarizedDark = Palette{
	Name:        "solarized-dark",
	Description: "Solarized (dark)",
	Background:  "#002b36",
	Foreground:  "#839496",
	Accent:      "#268bd2",
	Muted:       "#586e75",
	Border:      "#073642",
	Selection:   "#073642",
	Selected:    "#0a3f4d",
	Error:       "#dc322f",
	Success:     "#859900",
	Warning:     "#b58900",
}

// SolarizedLight is the Solarized light palette.
var SolarizedLight = Palette{
	Name:        "solarized-light",
	Description: "Solarized (light)",
	Background:  "#fdf6e3",
	Foreground:  "#657b83",
	Accent:      "#268bd2",
	Muted:       "#93a1a1",
	Border:      "#eee8d5",
	Selection:   "#eee8d5",
	Selected:    "#e6dfc8",
	Error:       "#dc322f",
	Success:     "#859900",
	Warning:     "#b58900",
}

// TokyoNight is the Tokyo Night palette.
var TokyoNight = Palette{
	Name:        "tokyo-night",
	Description: "Tokyo Night (dark)",
	Background:  "#1a1b26",
	Foreground:  "#c0caf5",
	Accent:      "#7aa2f7",
	Muted:       "#565f89",
	Border:      "#292e42",
	Selection:   "#292e42",
	Selected:    "#33467c",
	Error:       "#f7768e",
	Success:     "#9ece6a",
	Warning:     "#e0af68",
}

// OneDark is the Atom One Dark palette.
var OneDark = Palette{
	Name:        "one-dark",
	Description: "Atom One Dark",
	Background:  "#282c34",
	Foreground:  "#abb2bf",
	Accent:      "#61afef",
	Muted:       "#5c6370",
	Border:      "#3e4451",
	Selection:   "#3e4451",
	Selected:    "#474e5d",
	Error:       "#e06c75",
	Success:     "#98c379",
	Warning:     "#e5c07b",
}

// Monokai is the Monokai palette.
var Monokai = Palette{
	Name:        "monokai",
	Description: "Monokai (dark)",
	Background:  "#272822",
	Foreground:  "#f8f8f2",
	Accent:      "#66d9ef",
	Muted:       "#75715e",
	Border:      "#49483e",
	Selection:   "#49483e",
	Selected:    "#57574a",
	Error:       "#f92672",
	Success:     "#a6e22e",
	Warning:     "#e6db74",
}

var registry = []Palette{
	Classic,
	Dark,
	Light,
	CatppuccinMocha,
	CatppuccinLatte,
	Dracula,
	Nord,
	GruvboxDark,
	GruvboxLight,
	SolarizedDark,
	SolarizedLight,
	TokyoNight,
	OneDark,
	Monokai,
}

var builtins = append([]Palette(nil), registry...)

// ResetRegistry restores the registry to its built-in palettes, discarding
// registered custom palettes. The UI calls it before loading a theme directory
// so edits or removals in custom theme files take effect on config reload.
func ResetRegistry() {
	registry = append([]Palette(nil), builtins...)
}

// Register adds custom palettes. A palette whose name matches a registered one
// replaces it, so a user file can tune a built-in theme.
func Register(palettes ...Palette) {
	for _, palette := range palettes {
		replaced := false
		for index := range registry {
			if strings.EqualFold(registry[index].Name, palette.Name) {
				registry[index] = palette
				replaced = true
				break
			}
		}
		if !replaced {
			registry = append(registry, palette)
		}
	}
}

// List returns a copy of the registered palettes in display order.
func List() []Palette {
	out := make([]Palette, len(registry))
	copy(out, registry)
	return out
}

// Default returns the default palette.
func Default() Palette {
	return registry[0]
}

// Get looks up a palette by name, case-insensitively. "default" is an alias
// for the default palette unless a registry entry uses that name.
func Get(name string) (Palette, bool) {
	trimmed := strings.TrimSpace(name)
	for _, palette := range registry {
		if strings.EqualFold(palette.Name, trimmed) {
			return palette, true
		}
	}
	if strings.EqualFold(trimmed, "default") {
		return Default(), true
	}
	return Palette{}, false
}

// Resolve returns the palette for name, falling back to the default palette.
// The warning is empty when the name is known.
func Resolve(name string) (Palette, string) {
	if palette, ok := Get(name); ok {
		return palette, ""
	}
	palette := Default()
	return palette, fmt.Sprintf("unknown theme %q; using %q", name, palette.Name)
}

// Names returns the registered palette names in display order.
func Names() []string {
	names := make([]string, len(registry))
	for i, palette := range registry {
		names[i] = palette.Name
	}
	return names
}

// Validate checks that every required palette field is a valid color.
func (p Palette) Validate() error {
	if !themeName.MatchString(p.Name) {
		return fmt.Errorf("name %q must start with a letter or digit and use only letters, digits, dots, dashes, or underscores", p.Name)
	}
	fields := []struct {
		name  string
		value Color
	}{
		{"background", p.Background},
		{"foreground", p.Foreground},
		{"accent", p.Accent},
		{"muted", p.Muted},
		{"border", p.Border},
		{"selection", p.Selection},
		{"selected", p.Selected},
		{"error", p.Error},
		{"success", p.Success},
		{"warning", p.Warning},
	}
	for _, field := range fields {
		if _, _, _, err := field.value.RGB(); err != nil {
			return fmt.Errorf("%s %s", field.name, err.Error())
		}
	}
	return nil
}
