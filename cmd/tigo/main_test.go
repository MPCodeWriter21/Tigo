package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// buildTestBinary builds the tigo binary once for process-level exit code tests.
func buildTestBinary(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "tigo-test")
	if os.PathSeparator == '\\' {
		bin += ".exe"
	}
	cmd := exec.Command("go", "build", "-o", bin, ".")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	return bin
}

func runTigo(t *testing.T, bin, dir string, args ...string) (string, string, int) {
	t.Helper()
	cmd := exec.Command(bin, args...)
	cmd.Dir = dir
	var stdout, stderr strings.Builder
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	code := 0
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			code = exitErr.ExitCode()
		} else {
			t.Fatalf("run tigo: %v", err)
		}
	}
	return stdout.String(), stderr.String(), code
}

func TestCLIExitCodes(t *testing.T) {
	bin := buildTestBinary(t)
	root := filepath.Join(t.TempDir(), ".tigo")

	// Successful help command exits 0.
	if _, _, code := runTigo(t, bin, t.TempDir(), root, "-c", "help"); code != 0 {
		t.Errorf("help exit code = %d, want 0", code)
	}

	// Successful create exits 0.
	if _, stderr, code := runTigo(t, bin, t.TempDir(), root, "-c", "create", "Task"); code != 0 {
		t.Errorf("create exit code = %d, want 0; stderr: %s", code, stderr)
	}

	tests := []struct {
		name string
		args []string
	}{
		{"missing task", []string{root, "-c", "show", "00000000-000000"}},
		{"unknown command", []string{root, "-c", "bogus"}},
		{"unknown flag", []string{root, "-c", "list", "--badflag"}},
		{"invalid value", []string{root, "-c", "list", "--limit", "abc"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, stderr, code := runTigo(t, bin, t.TempDir(), tt.args...)
			if code == 0 {
				t.Errorf("exit code = 0, want non-zero; stderr: %s", stderr)
			}
			if !strings.Contains(stderr, "Error:") {
				t.Errorf("stderr should contain error text, got: %q", stderr)
			}
		})
	}
}
