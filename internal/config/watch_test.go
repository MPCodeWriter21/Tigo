package config

import (
	"strings"
	"testing"
)

func TestWatcherConfigDefaultsRoundTripAndSettings(t *testing.T) {
	cfg := DefaultConfig()
	if !cfg.UI.Watch {
		t.Fatal("ui.watch default should be true")
	}
	if cfg.UI.WatchInterval != 1000 {
		t.Fatalf("ui.watch_interval default = %d, want 1000", cfg.UI.WatchInterval)
	}
	if err := SetSetting(cfg, "ui.watch", "false"); err != nil {
		t.Fatal(err)
	}
	if cfg.UI.Watch {
		t.Fatal("SetSetting ui.watch=false did not apply")
	}
	if err := SetSetting(cfg, "ui.watch_interval", "250"); err != nil {
		t.Fatal(err)
	}
	if cfg.UI.WatchInterval != 250 {
		t.Fatalf("ui.watch_interval = %d, want 250", cfg.UI.WatchInterval)
	}
	if got, err := GetSetting(cfg, "ui.watch"); err != nil || got != "false" {
		t.Fatalf("GetSetting ui.watch = %q, %v", got, err)
	}
	if got, err := GetSetting(cfg, "ui.watch_interval"); err != nil || got != "250" {
		t.Fatalf("GetSetting ui.watch_interval = %q, %v", got, err)
	}
	root := t.TempDir()
	if err := SaveLocalConfig(root, cfg); err != nil {
		t.Fatal(err)
	}
	loaded := DefaultConfig()
	if err := LoadConfigFromPath(root+"/config.yaml", loaded); err != nil {
		t.Fatal(err)
	}
	if loaded.UI.Watch != cfg.UI.Watch || loaded.UI.WatchInterval != cfg.UI.WatchInterval {
		t.Fatalf("watcher config round trip = %v/%d, want %v/%d",
			loaded.UI.Watch, loaded.UI.WatchInterval, cfg.UI.Watch, cfg.UI.WatchInterval)
	}
}

func TestWatcherConfigValidation(t *testing.T) {
	for _, value := range []string{"0", "9", "3600001", "-50", "abc"} {
		cfg := DefaultConfig()
		err := SetSetting(cfg, "ui.watch_interval", value)
		if err == nil {
			t.Fatalf("SetSetting ui.watch_interval=%q succeeded, want error", value)
		}
		if value == "0" || value == "9" || value == "3600001" {
			if !strings.Contains(err.Error(), "ui.watch_interval must be between") {
				t.Fatalf("validation error for %q = %q", value, err)
			}
		}
	}
	cfg := DefaultConfig()
	if err := SetSetting(cfg, "ui.watch", "maybe"); err == nil || !strings.Contains(err.Error(), "must be true or false") {
		t.Fatalf("ui.watch validation error = %v", err)
	}
}
