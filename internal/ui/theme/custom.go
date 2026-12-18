package theme

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/pelletier/go-toml/v2"
)

// customTheme is the TOML schema for one file in a custom theme directory.
type customTheme struct {
	Name        string `toml:"name"`
	Description string `toml:"description,omitempty"`
	Background  string `toml:"background"`
	Foreground  string `toml:"foreground"`
	Accent      string `toml:"accent"`
	Muted       string `toml:"muted"`
	Border      string `toml:"border"`
	Selection   string `toml:"selection"`
	Selected    string `toml:"selected"`
	Error       string `toml:"error"`
	Success     string `toml:"success"`
	Warning     string `toml:"warning"`
}

var themeName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

// LoadDir reads every *.toml palette in dir. A missing directory is not an
// error. Invalid files are skipped and reported: one problem per bad file, so
// one typo cannot hide the rest of the directory.
func LoadDir(dir string) ([]Palette, []error) {
	if strings.TrimSpace(dir) == "" {
		return nil, nil
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, nil
		}
		return nil, []error{fmt.Errorf("read theme directory %s: %w", dir, err)}
	}

	palettes := make([]Palette, 0, len(entries))
	problems := make([]error, 0)
	seen := make(map[string]string)
	for _, entry := range entries {
		if entry.IsDir() || !strings.EqualFold(filepath.Ext(entry.Name()), ".toml") {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		palette, err := loadFile(path)
		if err != nil {
			problems = append(problems, err)
			continue
		}
		lower := strings.ToLower(palette.Name)
		if previous, duplicate := seen[lower]; duplicate {
			problems = append(problems, fmt.Errorf("theme %s: name %q is also used by %s", path, palette.Name, previous))
			continue
		}
		seen[lower] = path
		palettes = append(palettes, palette)
	}
	return palettes, problems
}

func loadFile(path string) (Palette, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Palette{}, fmt.Errorf("theme %s: %w", path, err)
	}
	var raw customTheme
	decoder := toml.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&raw); err != nil {
		return Palette{}, fmt.Errorf("theme %s: %w", path, err)
	}

	name := strings.TrimSpace(raw.Name)
	if !themeName.MatchString(name) {
		return Palette{}, fmt.Errorf("theme %s: name %q must start with a letter or digit and use only letters, digits, dots, dashes, or underscores", path, raw.Name)
	}

	palette := Palette{
		Name:        name,
		Description: strings.TrimSpace(raw.Description),
		Background:  Color(strings.TrimSpace(raw.Background)),
		Foreground:  Color(strings.TrimSpace(raw.Foreground)),
		Accent:      Color(strings.TrimSpace(raw.Accent)),
		Muted:       Color(strings.TrimSpace(raw.Muted)),
		Border:      Color(strings.TrimSpace(raw.Border)),
		Selection:   Color(strings.TrimSpace(raw.Selection)),
		Selected:    Color(strings.TrimSpace(raw.Selected)),
		Error:       Color(strings.TrimSpace(raw.Error)),
		Success:     Color(strings.TrimSpace(raw.Success)),
		Warning:     Color(strings.TrimSpace(raw.Warning)),
	}
	if palette.Description == "" {
		palette.Description = "Custom theme"
	}
	if err := palette.Validate(); err != nil {
		return Palette{}, fmt.Errorf("theme %s: %w", path, err)
	}
	return palette, nil
}
