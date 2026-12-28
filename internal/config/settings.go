package config

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// SettingKind describes how a configuration value is edited.
type SettingKind int

const (
	SettingString SettingKind = iota
	SettingInt
	SettingBool
	SettingEnum
	SettingTheme
)

// SettingSpec describes one editable configuration option.
type SettingSpec struct {
	Key     string
	Label   string
	Group   string
	Kind    SettingKind
	Options []string
	Help    string
}

var settingSpecs = []SettingSpec{
	{Key: "default_priority", Label: "Default Priority", Group: "General", Kind: SettingInt, Help: "Priority assigned to new tasks"},
	{Key: "sort_by", Label: "Sort By", Group: "General", Kind: SettingEnum, Options: []string{"id", "priority", "due-date", "title"}},
	{Key: "show_closed", Label: "Show Closed", Group: "General", Kind: SettingBool},
	{Key: "tag_sort_order", Label: "Tag Sort Order", Group: "General", Kind: SettingEnum, Options: []string{"none", "alphabetical", "reverse-alphabetical", "length", "reverse-length"}},
	{Key: "frame_style", Label: "Frame Style", Group: "Appearance", Kind: SettingEnum, Options: []string{"round", "double", "single"}},
	{Key: "due_color_enabled", Label: "Due Colors", Group: "Appearance", Kind: SettingBool},
	{Key: "theme", Label: "Theme", Group: "Appearance", Kind: SettingTheme, Help: "Built-in or custom theme selected from the available themes"},
	{Key: "ui.theme_dir", Label: "Theme Directory", Group: "Appearance", Kind: SettingString, Help: "Directory of custom palette TOML files (empty uses the user themes directory)"},
	{Key: "ui.mouse", Label: "Mouse Support", Group: "Input", Kind: SettingBool},
	{Key: "ui.watch", Label: "Watch Task Files", Group: "Input", Kind: SettingBool, Help: "Automatically refresh the task list when task files change"},
	{Key: "ui.watch_interval", Label: "Watch Interval (ms)", Group: "Input", Kind: SettingInt, Help: "Polling interval in milliseconds for task file changes"},
}

// SettingSpecs returns the supported editable settings in display order.
func SettingSpecs() []SettingSpec {
	out := make([]SettingSpec, len(settingSpecs))
	copy(out, settingSpecs)
	return out
}

// SettingSpecByKey returns the specification for key.
func SettingSpecByKey(key string) (SettingSpec, bool) {
	for _, spec := range settingSpecs {
		if spec.Key == key {
			return spec, true
		}
	}
	return SettingSpec{}, false
}

// GetSetting returns the current value of key as a string.
func GetSetting(cfg *TigoConfig, key string) (string, error) {
	if cfg == nil {
		cfg = DefaultConfig()
	}
	switch key {
	case "default_priority":
		return strconv.Itoa(cfg.DefaultPriority), nil
	case "sort_by":
		return cfg.SortBy, nil
	case "show_closed":
		return strconv.FormatBool(cfg.ShowClosed), nil
	case "tag_sort_order":
		return cfg.TagSortOrder, nil
	case "frame_style":
		return cfg.FrameStyle, nil
	case "due_color_enabled":
		return strconv.FormatBool(cfg.DueColorEnabled), nil
	case "theme":
		return cfg.Theme, nil
	case "ui.theme_dir":
		return cfg.UI.ThemeDir, nil
	case "ui.mouse":
		return strconv.FormatBool(cfg.UI.Mouse), nil
	case "ui.watch":
		return strconv.FormatBool(cfg.UI.Watch), nil
	case "ui.watch_interval":
		return strconv.Itoa(cfg.UI.WatchInterval), nil
	default:
		return "", fmt.Errorf("unknown setting %q", key)
	}
}

// SetSetting validates and applies one setting to cfg. On error cfg is left
// unchanged.
func SetSetting(cfg *TigoConfig, key, value string) error {
	spec, ok := SettingSpecByKey(key)
	if !ok {
		return fmt.Errorf("unknown setting %q", key)
	}
	val := strings.TrimSpace(value)
	next := cfg.Clone()
	switch spec.Kind {
	case SettingInt:
		n, err := strconv.Atoi(val)
		if err != nil {
			return fmt.Errorf("%s must be an integer: %q", spec.Key, value)
		}
		if n < 0 {
			return fmt.Errorf("%s must be a non-negative integer", spec.Key)
		}
		switch spec.Key {
		case "default_priority":
			next.DefaultPriority = n
		case "ui.watch_interval":
			next.UI.WatchInterval = n
		}
	case SettingBool:
		switch strings.ToLower(val) {
		case "true", "yes", "1", "on":
			val = "true"
		case "false", "no", "0", "off":
			val = "false"
		default:
			return fmt.Errorf("%s must be true or false: %q", spec.Key, value)
		}
		b := val == "true"
		switch spec.Key {
		case "show_closed":
			next.ShowClosed = b
		case "due_color_enabled":
			next.DueColorEnabled = b
		case "ui.mouse":
			next.UI.Mouse = b
		case "ui.watch":
			next.UI.Watch = b
		}
	case SettingEnum:
		valid := false
		for _, opt := range spec.Options {
			if val == opt {
				valid = true
				break
			}
		}
		if !valid {
			return fmt.Errorf("%s must be one of: %s", spec.Key, strings.Join(spec.Options, ", "))
		}
		switch spec.Key {
		case "sort_by":
			next.SortBy = val
		case "tag_sort_order":
			next.TagSortOrder = val
		case "frame_style":
			next.FrameStyle = val
		}
	case SettingString, SettingTheme:
		if val == "" && spec.Key != "ui.theme_dir" {
			return fmt.Errorf("%s must not be empty", spec.Key)
		}
		switch spec.Key {
		case "theme":
			next.Theme = val
		case "ui.theme_dir":
			next.UI.ThemeDir = val
		}
	}
	if err := next.Validate(); err != nil {
		return err
	}
	*cfg = *next
	return nil
}

// NextSettingValue returns the next value for cycling bool and enum settings.
// For text and integer settings it returns the current value unchanged.
func NextSettingValue(cfg *TigoConfig, key string) (string, error) {
	spec, ok := SettingSpecByKey(key)
	if !ok {
		return "", fmt.Errorf("unknown setting %q", key)
	}
	current, err := GetSetting(cfg, key)
	if err != nil {
		return "", err
	}
	switch spec.Kind {
	case SettingBool:
		if current == "true" {
			return "false", nil
		}
		return "true", nil
	case SettingEnum:
		for i, opt := range spec.Options {
			if opt == current {
				return spec.Options[(i+1)%len(spec.Options)], nil
			}
		}
		if len(spec.Options) > 0 {
			return spec.Options[0], nil
		}
	}
	return current, nil
}

// MarshalConfig renders cfg as YAML.
func MarshalConfig(cfg *TigoConfig) ([]byte, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(cfg); err != nil {
		return nil, err
	}
	if err := enc.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// SaveLocalConfig atomically writes cfg to <tigoRoot>/config.yaml.
func SaveLocalConfig(tigoRoot string, cfg *TigoConfig) error {
	data, err := MarshalConfig(cfg)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(tigoRoot, 0755); err != nil {
		return err
	}
	path := filepath.Join(tigoRoot, "config.yaml")
	tmp, err := os.CreateTemp(tigoRoot, ".config.yaml-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Chmod(0644); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpName, path)
}
