package config

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()

	if cfg.DefaultPriority != 50 {
		t.Errorf("DefaultPriority = %d; want 50", cfg.DefaultPriority)
	}
	if cfg.SortBy != "id" {
		t.Errorf("SortBy = %q; want %q", cfg.SortBy, "id")
	}
	if cfg.ShowClosed != false {
		t.Errorf("ShowClosed = %t; want false", cfg.ShowClosed)
	}
	if cfg.FrameStyle != "round" {
		t.Errorf("FrameStyle = %q; want %q", cfg.FrameStyle, "round")
	}
	if cfg.DueColorEnabled != true {
		t.Errorf("DueColorEnabled = %t; want true", cfg.DueColorEnabled)
	}
	if cfg.TagSortOrder != "none" {
		t.Errorf("TagSortOrder = %q; want %q", cfg.TagSortOrder, "none")
	}
}

func TestLoadConfigFromPath(t *testing.T) {
	tests := []struct {
		name    string
		yaml    string
		want    *TigoConfig
		wantErr bool
	}{
		{
			name: "all fields valid",
			yaml: `default_priority: 70
sort_by: priority
show_closed: true
frame_style: single`,
			want: &TigoConfig{
				DefaultPriority: 70,
				SortBy:          "priority",
				ShowClosed:      true,
				FrameStyle:      "single",
				DueColorEnabled: true,
				TagSortOrder:    "none",
			},
		},
		{
			name: "partial override – keep defaults",
			yaml: `sort_by: due-date`,
			want: &TigoConfig{
				DefaultPriority: 50,
				SortBy:          "due-date",
				ShowClosed:      false,
				FrameStyle:      "round",
				DueColorEnabled: true,
				TagSortOrder:    "none",
			},
		},
		{
			name: "empty file – use all defaults",
			yaml: ``,
			want: DefaultConfig(),
		},
		{
			name:    "invalid YAML",
			yaml:    `{{{`,
			wantErr: true,
		},
		{
			name:    "negative priority",
			yaml:    `default_priority: -5`,
			wantErr: true,
		},
		{
			name:    "invalid sort_by",
			yaml:    `sort_by: invalid`,
			wantErr: true,
		},
		{
			name:    "invalid frame_style",
			yaml:    `frame_style: fancy`,
			wantErr: true,
		},
		{
			name:    "invalid tag_sort_order",
			yaml:    `tag_sort_order: invalid`,
			wantErr: true,
		},
		{
			name: "valid tag_sort_order alphabetical",
			yaml: `tag_sort_order: alphabetical`,
			want: &TigoConfig{
				DefaultPriority: 50,
				SortBy:          "id",
				ShowClosed:      false,
				FrameStyle:      "round",
				DueColorEnabled: true,
				TagSortOrder:    "alphabetical",
			},
		},
		{
			name: "valid tag_sort_order reverse-length",
			yaml: `tag_sort_order: reverse-length`,
			want: &TigoConfig{
				DefaultPriority: 50,
				SortBy:          "id",
				ShowClosed:      false,
				FrameStyle:      "round",
				DueColorEnabled: true,
				TagSortOrder:    "reverse-length",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "test.yaml")
			os.WriteFile(path, []byte(tt.yaml), 0644)

			cfg := DefaultConfig()
			err := LoadConfigFromPath(path, cfg)
			if tt.wantErr {
				if err == nil {
					t.Errorf("expected error, got nil(%s)", tt.name)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error(%s): %v", tt.name, err)
			}

			if cfg.DefaultPriority != tt.want.DefaultPriority {
				t.Errorf("(%s): DefaultPriority = %d; want %d", tt.name, cfg.DefaultPriority, tt.want.DefaultPriority)
			}
			if cfg.SortBy != tt.want.SortBy {
				t.Errorf("(%s): SortBy = %q; want %q", tt.name, cfg.SortBy, tt.want.SortBy)
			}
			if cfg.ShowClosed != tt.want.ShowClosed {
				t.Errorf("(%s): ShowClosed = %t; want %t", tt.name, cfg.ShowClosed, tt.want.ShowClosed)
			}
			if cfg.FrameStyle != tt.want.FrameStyle {
				t.Errorf("(%s): FrameStyle = %q; want %q", tt.name, cfg.FrameStyle, tt.want.FrameStyle)
			}
			if cfg.DueColorEnabled != tt.want.DueColorEnabled {
				t.Errorf("(%s): DueColorEnabled = %t; want %t", tt.name, cfg.DueColorEnabled, tt.want.DueColorEnabled)
			}
			if cfg.TagSortOrder != tt.want.TagSortOrder {
				t.Errorf("(%s): TagSortOrder = %q; want %q", tt.name, cfg.TagSortOrder, tt.want.TagSortOrder)
			}
		})
	}
}

func TestLoadConfigFromPath_FileNotFound(t *testing.T) {
	err := LoadConfigFromPath("/nonexistent/path.yaml", nil)
	if err == nil {
		t.Fatal("expected error for missing file, got nil")
	}
}

func TestLoadConfig_InvalidUserConfig(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("APPDATA", filepath.Join(home, ".config"))
	t.Setenv("USERPROFILE", home)

	userConfigDir := filepath.Join(home, ".config", "tigo")
	os.MkdirAll(userConfigDir, 0755)
	os.WriteFile(filepath.Join(userConfigDir, "config.yaml"),
		[]byte(`sort_by: invalid`), 0644)

	cfgDir := t.TempDir()
	os.MkdirAll(filepath.Join(cfgDir, ".tigo"), 0755)

	_, err := LoadConfig(filepath.Join(cfgDir, ".tigo"))
	if err == nil {
		t.Fatal("expected error for invalid user config, got nil")
	}
}

func TestLoadConfig_InvalidLocalConfig(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("APPDATA", filepath.Join(home, ".config"))
	t.Setenv("USERPROFILE", home)

	cfgDir := t.TempDir()
	localCfgDir := filepath.Join(cfgDir, ".tigo")
	os.MkdirAll(localCfgDir, 0755)
	os.WriteFile(filepath.Join(localCfgDir, "config.yaml"),
		[]byte(`frame_style: bogus`), 0644)

	_, err := LoadConfig(localCfgDir)
	if err == nil {
		t.Fatal("expected error for invalid local config, got nil")
	}
}

func TestLoadConfig_InvalidDefaultConfig(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("APPDATA", filepath.Join(home, ".config"))
	t.Setenv("USERPROFILE", home)

	defaultCfgDir := filepath.Join(home, ".local", "share", "tigo")
	os.MkdirAll(defaultCfgDir, 0755)
	os.WriteFile(filepath.Join(defaultCfgDir, "config.yaml"),
		[]byte(`default_priority: -1`), 0644)

	cfgDir := t.TempDir()
	_, err := LoadConfig(filepath.Join(cfgDir, ".tigo"))
	if err == nil {
		t.Fatal("expected error for invalid default config, got nil")
	}
}

func TestLoadConfig_OnlyDefaultConfig(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("APPDATA", filepath.Join(home, ".config"))
	t.Setenv("USERPROFILE", home)

	defaultCfgDir := filepath.Join(home, ".local", "share", "tigo")
	os.MkdirAll(defaultCfgDir, 0755)
	os.WriteFile(filepath.Join(defaultCfgDir, "config.yaml"),
		[]byte(`default_priority: 90`), 0644)

	cfgDir := t.TempDir()
	os.MkdirAll(filepath.Join(cfgDir, ".tigo"), 0755)

	origCwd, _ := os.Getwd()
	defer os.Chdir(origCwd)
	os.Chdir(cfgDir)

	cfg, err := LoadConfig(filepath.Join(cfgDir, ".tigo"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.DefaultPriority != 90 {
		t.Errorf("DefaultPriority = %d; want 90", cfg.DefaultPriority)
	}
}

func TestLoadConfig(t *testing.T) {
	// Create a temporary home‑like structure
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("APPDATA", filepath.Join(home, ".config"))
	t.Setenv("USERPROFILE", home)

	// Populate user config directory (~/.config/tigo/config.yaml)
	userConfigDir := filepath.Join(home, ".config", "tigo")
	os.MkdirAll(userConfigDir, 0755)
	os.WriteFile(filepath.Join(userConfigDir, "config.yaml"),
		[]byte(`sort_by: title
frame_style: double`), 0644)

	// Populate local .tigo/config.yaml in the current directory
	cwd := t.TempDir()
	os.MkdirAll(filepath.Join(cwd, ".tigo"), 0755)
	os.WriteFile(filepath.Join(cwd, ".tigo", "config.yaml"),
		[]byte(`sort_by: priority
show_closed: true`), 0644)

	// Populate the “default” fallback directory (~/.local/share/tigo/config.yaml)
	os.MkdirAll(filepath.Join(home, ".local", "share", "tigo"), 0755)
	os.WriteFile(filepath.Join(home, ".local", "share", "tigo", "config.yaml"),
		[]byte(`default_priority: 70`), 0644)

	// Save original working directory and restore after test
	origCwd, _ := os.Getwd()
	defer os.Chdir(origCwd)
	os.Chdir(cwd)

	cfg, err := LoadConfig(filepath.Join(cwd, ".tigo"))
	if err != nil {
		t.Fatalf("LoadConfig() unexpected error: %v", err)
	}

	// Expected precedence: local .tigo/config.yaml overrides the user one.
	// Default fallback directory is ignored because we already have a local config.
	want := &TigoConfig{
		DefaultPriority: 50,         // not overridden locally
		SortBy:          "priority", // from local
		ShowClosed:      true,       // from local
		FrameStyle:      "double",   // from user (still inherited because local doesn't set it)
		DueColorEnabled: true,       // default
		TagSortOrder:    "none",     // default
	}

	if cfg.DefaultPriority != want.DefaultPriority {
		t.Errorf("DefaultPriority = %d; want %d", cfg.DefaultPriority, want.DefaultPriority)
	}
	if cfg.SortBy != want.SortBy {
		t.Errorf("SortBy = %q; want %q", cfg.SortBy, want.SortBy)
	}
	if cfg.ShowClosed != want.ShowClosed {
		t.Errorf("ShowClosed = %t; want %t", cfg.ShowClosed, want.ShowClosed)
	}
	if cfg.FrameStyle != want.FrameStyle {
		t.Errorf("FrameStyle = %q; want %q", cfg.FrameStyle, want.FrameStyle)
	}

	// Test that without any config files, defaults are returned.
	t.Run("no configs", func(t *testing.T) {
		origCwd, _ := os.Getwd()
		defer os.Chdir(origCwd)
		emptyHome := t.TempDir()
		t.Setenv("HOME", emptyHome)
		t.Setenv("XDG_CONFIG_HOME", filepath.Join(emptyHome, ".config"))
		t.Setenv("APPDATA", filepath.Join(emptyHome, ".config"))
		t.Setenv("USERPROFILE", emptyHome)
		emptyCwd := t.TempDir()
		os.Chdir(emptyCwd)
		cfg, err := LoadConfig(filepath.Join(emptyCwd, ".tigo"))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		def := DefaultConfig()
		if !reflect.DeepEqual(cfg, def) {
			t.Errorf("got %+v, want default %+v", cfg, def)
		}
	})
}

func TestLoadConfig_UIMouseSetting(t *testing.T) {
	if !DefaultConfig().UI.Mouse {
		t.Fatal("default UI.Mouse = false, want true")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(path, []byte("ui:\n  mouse: false\n"), 0644); err != nil {
		t.Fatal(err)
	}
	cfg := DefaultConfig()
	if err := LoadConfigFromPath(path, cfg); err != nil {
		t.Fatalf("LoadConfigFromPath: %v", err)
	}
	if cfg.UI.Mouse {
		t.Fatal("UI.Mouse = true, want false")
	}
}
