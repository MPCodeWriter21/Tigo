package config

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestSetSettingValidValues(t *testing.T) {
	cfg := DefaultConfig()
	cases := []struct {
		key, value string
		check      func(*TigoConfig) bool
	}{
		{"default_priority", "80", func(c *TigoConfig) bool { return c.DefaultPriority == 80 }},
		{"sort_by", "priority", func(c *TigoConfig) bool { return c.SortBy == "priority" }},
		{"show_closed", "true", func(c *TigoConfig) bool { return c.ShowClosed }},
		{"tag_sort_order", "length", func(c *TigoConfig) bool { return c.TagSortOrder == "length" }},
		{"frame_style", "double", func(c *TigoConfig) bool { return c.FrameStyle == "double" }},
		{"due_color_enabled", "false", func(c *TigoConfig) bool { return !c.DueColorEnabled }},
		{"theme", "nord", func(c *TigoConfig) bool { return c.Theme == "nord" }},
		{"ui.theme_dir", "custom/themes", func(c *TigoConfig) bool { return c.UI.ThemeDir == "custom/themes" }},
		{"ui.mouse", "false", func(c *TigoConfig) bool { return !c.UI.Mouse }},
	}
	for _, tc := range cases {
		if err := SetSetting(cfg, tc.key, tc.value); err != nil {
			t.Fatalf("SetSetting(%q, %q): %v", tc.key, tc.value, err)
		}
		if !tc.check(cfg) {
			t.Fatalf("SetSetting(%q, %q) did not apply to config", tc.key, tc.value)
		}
	}
	if err := SetSetting(cfg, "ui.theme_dir", ""); err != nil {
		t.Fatalf("empty ui.theme_dir should be allowed: %v", err)
	}
	if cfg.UI.ThemeDir != "" {
		t.Fatalf("empty ui.theme_dir = %q, want empty", cfg.UI.ThemeDir)
	}
	value, err := GetSetting(cfg, "ui.theme_dir")
	if err != nil || value != "" {
		t.Fatalf("GetSetting(ui.theme_dir) = %q, %v; want empty", value, err)
	}
}

func TestSetSettingValidationErrors(t *testing.T) {
	base := DefaultConfig()
	cases := []struct {
		key, value string
		want       string
	}{
		{"default_priority", "-1", "non-negative"},
		{"default_priority", "abc", "must be an integer"},
		{"sort_by", "bogus", "sort_by must be one of"},
		{"show_closed", "maybe", "must be true or false"},
		{"tag_sort_order", "bogus", "tag_sort_order must be one of"},
		{"frame_style", "bogus", "frame_style must be one of"},
		{"due_color_enabled", "maybe", "must be true or false"},
		{"theme", "", "must not be empty"},
		{"ui.mouse", "maybe", "must be true or false"},
		{"unknown.key", "x", "unknown setting"},
	}
	for _, tc := range cases {
		cfg := base.Clone()
		err := SetSetting(cfg, tc.key, tc.value)
		if err == nil {
			t.Fatalf("SetSetting(%q, %q) succeeded, want error", tc.key, tc.value)
		}
		if !strings.Contains(err.Error(), tc.want) {
			t.Fatalf("SetSetting(%q, %q) error = %q, want substring %q", tc.key, tc.value, err, tc.want)
		}
		if cfg.SortBy != base.SortBy || cfg.DefaultPriority != base.DefaultPriority ||
			cfg.ShowClosed != base.ShowClosed || cfg.FrameStyle != base.FrameStyle ||
			cfg.TagSortOrder != base.TagSortOrder || cfg.Theme != base.Theme ||
			cfg.UI != base.UI {
			t.Fatalf("cfg mutated after failed SetSetting(%q, %q)", tc.key, tc.value)
		}
	}
}

func TestNextSettingValueCycles(t *testing.T) {
	cfg := DefaultConfig()
	next, err := NextSettingValue(cfg, "show_closed")
	if err != nil || next != "true" {
		t.Fatalf("show_closed next = %q, %v; want true", next, err)
	}
	next, err = NextSettingValue(cfg, "sort_by")
	if err != nil || next != "priority" {
		t.Fatalf("sort_by next = %q, %v; want priority", next, err)
	}
	cfg.TagSortOrder = "reverse-length"
	next, err = NextSettingValue(cfg, "tag_sort_order")
	if err != nil || next != "none" {
		t.Fatalf("tag_sort_order wrap = %q, %v; want none", next, err)
	}
}

func TestSaveLocalConfigRoundTrip(t *testing.T) {
	root := t.TempDir()
	cfg := DefaultConfig()
	cfg.DefaultPriority = 77
	cfg.SortBy = "due-date"
	cfg.ShowClosed = true
	cfg.FrameStyle = "double"
	cfg.DueColorEnabled = false
	cfg.TagSortOrder = "alphabetical"
	cfg.Theme = "dracula"
	cfg.UI.Mouse = false
	cfg.UI.ThemeDir = "custom/themes"
	cfg.Keys = map[string]map[string][]string{
		"tasks": {"move_down": {"x"}},
	}

	if err := SaveLocalConfig(root, cfg); err != nil {
		t.Fatalf("SaveLocalConfig: %v", err)
	}
	path := filepath.Join(root, "config.yaml")
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("saved config missing: %v", err)
	}
	loaded := DefaultConfig()
	if err := LoadConfigFromPath(path, loaded); err != nil {
		t.Fatalf("LoadConfigFromPath: %v", err)
	}
	if !reflect.DeepEqual(loaded, cfg) {
		t.Fatalf("round-trip mismatch:\n got %+v\nwant %+v", *loaded, *cfg)
	}
}

func TestSettingsRevertAndDefaults(t *testing.T) {
	saved := DefaultConfig()
	saved.Theme = "nord"
	working := saved.Clone()
	if err := SetSetting(working, "theme", "dracula"); err != nil {
		t.Fatal(err)
	}
	if working.Theme != "dracula" || saved.Theme != "nord" {
		t.Fatalf("clone isolation failed: working=%q saved=%q", working.Theme, saved.Theme)
	}
	// Revert restores the saved clone.
	reverted := saved.Clone()
	if reverted.Theme != "nord" {
		t.Fatalf("revert theme = %q, want nord", reverted.Theme)
	}
	// Defaults reset without mutating saved config.
	defaults := DefaultConfig()
	if defaults.Theme != "default" || saved.Theme != "nord" {
		t.Fatalf("defaults reset affected saved config: defaults=%q saved=%q", defaults.Theme, saved.Theme)
	}
}

func TestMarshalConfigRejectsInvalid(t *testing.T) {
	cfg := DefaultConfig()
	cfg.SortBy = "bogus"
	if _, err := MarshalConfig(cfg); err == nil {
		t.Fatal("MarshalConfig accepted invalid config")
	}
}

func TestThemeConfigYAMLRoundTrip(t *testing.T) {
	cfg := DefaultConfig()
	if cfg.Theme != "default" || cfg.UI.ThemeDir != "" {
		t.Fatalf("theme defaults = %q, %q", cfg.Theme, cfg.UI.ThemeDir)
	}
	cfg.Theme = "nord"
	cfg.UI.ThemeDir = "~/.config/tigo/themes"
	for _, file := range []struct {
		key   string
		value string
	}{{"theme", "nord"}, {"ui.theme_dir", "~/.config/tigo/themes"}} {
		ok, err := GetSetting(cfg, file.key)
		if err != nil || ok != file.value {
			t.Fatalf("GetSetting(%q) = %q, %v; want %q", file.key, ok, err, file.value)
		}
	}
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := SaveLocalConfig(filepath.Dir(path), cfg); err != nil {
		t.Fatal(err)
	}
	loaded := DefaultConfig()
	if err := LoadConfigFromPath(path, loaded); err != nil {
		t.Fatalf("LoadConfigFromPath: %v", err)
	}
	if loaded.Theme != cfg.Theme || loaded.UI.ThemeDir != cfg.UI.ThemeDir {
		t.Fatalf("theme config round trip = %q/%q, want %q/%q", loaded.Theme, loaded.UI.ThemeDir, cfg.Theme, cfg.UI.ThemeDir)
	}
}
