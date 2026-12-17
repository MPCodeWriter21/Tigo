package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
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

func TestCLIConcurrentCreate(t *testing.T) {
	bin := buildTestBinary(t)
	root := filepath.Join(t.TempDir(), ".tigo")

	const n = 8
	var wg sync.WaitGroup
	errs := make(chan error, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			cmd := exec.Command(bin, root, "-c", "create", fmt.Sprintf("Concurrent %d", i))
			cmd.Dir = t.TempDir()
			if out, err := cmd.CombinedOutput(); err != nil {
				errs <- fmt.Errorf("create %d: %v: %s", i, err, out)
			}
		}(i)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}

	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	count := 0
	for _, e := range entries {
		if e.IsDir() {
			if _, err := os.Stat(filepath.Join(root, e.Name(), "TASK.md")); err == nil {
				count++
			}
		}
	}
	if count != n {
		t.Errorf("got %d task dirs, want %d", count, n)
	}
}
