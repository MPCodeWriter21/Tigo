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

// runTigoWithHome runs tigo with an isolated home directory.
func runTigoWithHome(t *testing.T, bin, dir, home string, args ...string) (string, string, int) {
	t.Helper()
	cmd := exec.Command(bin, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		"HOME="+home,
		"USERPROFILE="+home,
		"XDG_CONFIG_HOME="+filepath.Join(home, ".config"),
		"APPDATA="+filepath.Join(home, "AppData", "Roaming"),
	)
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

func TestCLIReadOnlyDoesNotCreateStore(t *testing.T) {
	bin := buildTestBinary(t)
	home := t.TempDir()
	work := t.TempDir()

	stdout, stderr, code := runTigoWithHome(t, bin, work, home, "-c", "list")
	if code != 0 {
		t.Fatalf("list exit code = %d; stderr: %s", code, stderr)
	}
	if !strings.Contains(stdout, "No tasks found.") {
		t.Errorf("unexpected stdout: %q", stdout)
	}
	store := filepath.Join(home, ".local", "share", "tigo")
	if _, err := os.Stat(store); !os.IsNotExist(err) {
		t.Errorf("read-only list created global store at %s", store)
	}
}

func TestCLICreateFromSubdirectoryUsesRepoStore(t *testing.T) {
	bin := buildTestBinary(t)
	home := t.TempDir()
	repo := t.TempDir()
	repoStore := filepath.Join(repo, ".tigo")
	sub := filepath.Join(repo, "sub")
	if err := os.MkdirAll(repoStore, 0755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	if err := os.MkdirAll(sub, 0755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}

	_, stderr, code := runTigoWithHome(t, bin, sub, home, "-c", "create", "From subdir")
	if code != 0 {
		t.Fatalf("create exit code = %d; stderr: %s", code, stderr)
	}
	entries, err := os.ReadDir(repoStore)
	if err != nil {
		t.Fatalf("ReadDir repoStore: %v", err)
	}
	found := false
	for _, e := range entries {
		if e.IsDir() {
			if _, err := os.Stat(filepath.Join(repoStore, e.Name(), "TASK.md")); err == nil {
				found = true
			}
		}
	}
	if !found {
		t.Errorf("task was not created in repo .tigo store")
	}
	globalStore := filepath.Join(home, ".local", "share", "tigo")
	if _, err := os.Stat(globalStore); !os.IsNotExist(err) {
		t.Errorf("task creation used global store instead of repo store")
	}
}

func TestCLIMutatingCommandCreatesStore(t *testing.T) {
	bin := buildTestBinary(t)
	home := t.TempDir()
	work := t.TempDir()

	_, stderr, code := runTigoWithHome(t, bin, work, home, "-c", "create", "Global task")
	if code != 0 {
		t.Fatalf("create exit code = %d; stderr: %s", code, stderr)
	}
	store := filepath.Join(home, ".local", "share", "tigo")
	entries, err := os.ReadDir(store)
	if err != nil {
		t.Fatalf("global store was not created: %v", err)
	}
	found := false
	for _, e := range entries {
		if e.IsDir() {
			if _, err := os.Stat(filepath.Join(store, e.Name(), "TASK.md")); err == nil {
				found = true
			}
		}
	}
	if !found {
		t.Errorf("task was not created in global store")
	}
}

func TestCLIExplicitRepoRootResolvesStore(t *testing.T) {
	bin := buildTestBinary(t)
	home := t.TempDir()
	repo := t.TempDir()
	store := filepath.Join(repo, ".tigo")
	if err := os.MkdirAll(store, 0755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}

	_, stderr, code := runTigoWithHome(t, bin, t.TempDir(), home, repo, "-c", "create", "Root probe")
	if code != 0 {
		t.Fatalf("create via repo root failed: code=%d stderr=%s", code, stderr)
	}
	for _, rootArg := range []string{repo, store} {
		stdout, stderr, code := runTigoWithHome(t, bin, t.TempDir(), home, rootArg, "-c", "list")
		if code != 0 {
			t.Fatalf("list via %s failed: code=%d stderr=%s", rootArg, code, stderr)
		}
		if !strings.Contains(stdout, "Root probe") {
			t.Errorf("list via %s missing task: %q", rootArg, stdout)
		}
	}
}

func TestCLIExplicitRootMissingStore(t *testing.T) {
	bin := buildTestBinary(t)
	empty := t.TempDir()
	_, stderr, code := runTigoWithHome(t, bin, t.TempDir(), t.TempDir(), empty, "-c", "list")
	if code == 0 {
		t.Fatalf("list with non-store root should exit non-zero")
	}
	if !strings.Contains(stderr, "not a task store") {
		t.Errorf("unexpected stderr: %q", stderr)
	}
	entries, err := os.ReadDir(empty)
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	if len(entries) != 0 {
		t.Errorf("missing store root was modified: %v", entries)
	}
}

func TestCLIRootFlagAndEnv(t *testing.T) {
	bin := buildTestBinary(t)
	home := t.TempDir()
	repo := t.TempDir()
	if err := os.MkdirAll(filepath.Join(repo, ".tigo"), 0755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	sub := filepath.Join(repo, "sub")
	if err := os.MkdirAll(sub, 0755); err != nil {
		t.Fatalf("MkdirAll sub: %v", err)
	}

	// --root before -c.
	if _, stderr, code := runTigoWithHome(t, bin, sub, home, "--root", repo, "-c", "create", "Flag before"); code != 0 {
		t.Fatalf("--root before -c failed: code=%d stderr=%s", code, stderr)
	}
	// --root after -c subcommand arguments.
	if _, stderr, code := runTigoWithHome(t, bin, sub, home, "-c", "create", "Flag after", "--root", repo); code != 0 {
		t.Fatalf("--root after -c failed: code=%d stderr=%s", code, stderr)
	}
	// TIGO_ROOT environment variable.
	t.Setenv("TIGO_ROOT", repo)
	if _, stderr, code := runTigoWithHome(t, bin, sub, home, "-c", "create", "Env root"); code != 0 {
		t.Fatalf("TIGO_ROOT create failed: code=%d stderr=%s", code, stderr)
	}
	t.Setenv("TIGO_ROOT", "")

	stdout, stderr, code := runTigoWithHome(t, bin, sub, home, "-c", "list", "--root", repo)
	if code != 0 {
		t.Fatalf("list with --root failed: code=%d stderr=%s", code, stderr)
	}
	for _, title := range []string{"Flag before", "Flag after", "Env root"} {
		if !strings.Contains(stdout, title) {
			t.Errorf("task %q not found in repo store:\n%s", title, stdout)
		}
	}
	if _, err := os.Stat(filepath.Join(sub, ".tigo")); !os.IsNotExist(err) {
		t.Errorf("subdirectory store should not have been created")
	}
}

func TestCLINestedStoreAndParentOverride(t *testing.T) {
	bin := buildTestBinary(t)
	home := t.TempDir()
	parent := t.TempDir()
	sub := filepath.Join(parent, "sub")
	if err := os.MkdirAll(filepath.Join(parent, ".tigo"), 0755); err != nil {
		t.Fatalf("MkdirAll parent: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(sub, ".tigo"), 0755); err != nil {
		t.Fatalf("MkdirAll sub: %v", err)
	}
	if _, stderr, code := runTigoWithHome(t, bin, parent, home, "-c", "create", "Parent task"); code != 0 {
		t.Fatalf("create parent: %s", stderr)
	}
	if _, stderr, code := runTigoWithHome(t, bin, sub, home, "-c", "create", "Sub task"); code != 0 {
		t.Fatalf("create sub: %s", stderr)
	}

	stdout, _, code := runTigoWithHome(t, bin, sub, home, "-c", "list")
	if code != 0 || !strings.Contains(stdout, "Sub task") || strings.Contains(stdout, "Parent task") {
		t.Errorf("default in sub should show only sub store, got code=%d:\n%s", code, stdout)
	}
	stdout, _, code = runTigoWithHome(t, bin, sub, home, "--root", parent, "-c", "list")
	if code != 0 || !strings.Contains(stdout, "Parent task") || strings.Contains(stdout, "Sub task") {
		t.Errorf("--root parent should show only parent store, got code=%d:\n%s", code, stdout)
	}
}
