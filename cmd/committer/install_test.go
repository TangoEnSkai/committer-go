package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func git(t *testing.T, args ...string) {
	t.Helper()
	args = append([]string{"-c", "user.name=test", "-c", "user.email=test@example.com"}, args...)
	if out, err := exec.Command("git", args...).CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

// newRepo creates a repository, makes it the working directory and shields the
// test from the hooks configuration of the machine it runs on.
func newRepo(t *testing.T) string {
	t.Helper()
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	dir := t.TempDir()
	t.Chdir(dir)
	git(t, "init", "-q")
	return dir
}

func assertHook(t *testing.T, path, want string) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Errorf("%s = %q, want %q", path, got, want)
	}
	if info, _ := os.Stat(path); info.Mode()&0o111 == 0 {
		t.Errorf("%s is not executable", path)
	}
}

func TestInstall(t *testing.T) {
	dir := newRepo(t)
	for range 2 { // installing twice is fine
		if err := runInstall(false); err != nil {
			t.Fatal(err)
		}
	}
	assertHook(t, filepath.Join(dir, ".git", "hooks", "commit-msg"), hookContent)
}

func TestInstallKeepsForeignHook(t *testing.T) {
	dir := newRepo(t)
	const foreign = "#!/bin/sh\necho mine\n"
	path := filepath.Join(dir, ".git", "hooks", "commit-msg")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(foreign), 0o755); err != nil {
		t.Fatal(err)
	}

	if err := runInstall(false); err == nil {
		t.Error("runInstall() replaced a hook it did not write")
	}
	assertHook(t, path, foreign)

	if err := runInstall(true); err != nil {
		t.Fatal(err)
	}
	assertHook(t, path, hookContent)
}

func TestInstallInWorktree(t *testing.T) {
	dir := newRepo(t)
	git(t, "commit", "-q", "--allow-empty", "-m", "feat: first commit")
	worktree := filepath.Join(t.TempDir(), "wt")
	git(t, "worktree", "add", "-q", worktree)
	t.Chdir(worktree)

	if err := runInstall(false); err != nil {
		t.Fatal(err)
	}
	assertHook(t, filepath.Join(dir, ".git", "hooks", "commit-msg"), hookContent)
}

func TestInstallHonoursHooksPath(t *testing.T) {
	dir := newRepo(t)
	git(t, "config", "core.hooksPath", ".githooks")

	if err := runInstall(false); err != nil {
		t.Fatal(err)
	}
	assertHook(t, filepath.Join(dir, ".githooks", "commit-msg"), hookContent)
}

func TestInstallOutsideRepository(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := runInstall(false); err == nil {
		t.Error("runInstall() succeeded outside a repository")
	}
}
