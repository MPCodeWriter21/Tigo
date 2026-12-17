package config

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestLoadConfigFromPathKeyOverrides(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	yaml := `keys:
  tasks:
    move_down: [x]
`
	if err := os.WriteFile(path, []byte(yaml), 0644); err != nil {
		t.Fatal(err)
	}
	cfg := DefaultConfig()
	if err := LoadConfigFromPath(path, cfg); err != nil {
		t.Fatalf("LoadConfigFromPath: %v", err)
	}
	got := cfg.Keys["tasks"]["move_down"]
	if !slices.Equal(got, []string{"x"}) {
		t.Fatalf("keys.tasks.move_down = %v, want [x]", got)
	}
}

func TestLoadConfigFromPathRejectsInvalidKeymap(t *testing.T) {
	cases := []struct {
		name string
		yaml string
		want string
	}{
		{
			name: "unknown view",
			yaml: "keys:\n  nope:\n    move_down: [x]\n",
			want: "keys.nope",
		},
		{
			name: "unknown action",
			yaml: "keys:\n  tasks:\n    bogus: [x]\n",
			want: "keys.tasks.bogus",
		},
		{
			name: "empty list",
			yaml: "keys:\n  tasks:\n    move_down: []\n",
			want: "keys.tasks.move_down",
		},
		{
			name: "duplicate key",
			yaml: "keys:\n  tasks:\n    move_down: [j, j]\n",
			want: "keys.tasks.move_down",
		},
		{
			name: "within-view conflict",
			yaml: "keys:\n  tasks:\n    move_down: [k]\n",
			want: "keys.tasks.move_down",
		},
		{
			name: "invalid key name",
			yaml: "keys:\n  tasks:\n    move_down: [ctrl+shift+k]\n",
			want: "keys.tasks.move_down",
		},
		{
			name: "reserved key",
			yaml: "keys:\n  tasks:\n    move_down: [q]\n",
			want: "keys.tasks.move_down",
		},
		{
			name: "ctrl+c reserved",
			yaml: "keys:\n  tasks:\n    move_down: [ctrl+c]\n",
			want: "keys.tasks.move_down",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "config.yaml")
			if err := os.WriteFile(path, []byte(tc.yaml), 0644); err != nil {
				t.Fatal(err)
			}
			cfg := DefaultConfig()
			err := LoadConfigFromPath(path, cfg)
			if err == nil {
				t.Fatalf("LoadConfigFromPath accepted invalid keymap:\n%s", tc.yaml)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %q, want substring %q", err, tc.want)
			}
		})
	}
}

func TestConfigCloneDeepCopiesKeys(t *testing.T) {
	original := DefaultConfig()
	original.Keys = map[string]map[string][]string{
		"tasks": {"move_down": {"x"}},
	}
	clone := original.Clone()
	clone.Keys["tasks"]["move_down"][0] = "y"
	clone.Keys["tasks"]["move_up"] = []string{"z"}
	if got := original.Keys["tasks"]["move_down"][0]; got != "x" {
		t.Fatalf("original Keys mutated through clone: %q", got)
	}
	if _, ok := original.Keys["tasks"]["move_up"]; ok {
		t.Fatal("original Keys gained action from clone")
	}
}
