//go:build linux || darwin

package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRestoreExecutePermission(t *testing.T) {
	home := t.TempDir()
	must(t, run(home, []string{"install", "--codex"}))
	path := filepath.Join(home, exeName())
	must(t, os.Chmod(path, 0600))
	if run(home, []string{"status"}) == nil {
		t.Fatal("missing owner execute permission ignored")
	}
	must(t, run(home, []string{"update"}))
	info, err := os.Stat(path)
	must(t, err)
	if info.Mode().Perm() != 0700 {
		t.Fatal(info.Mode())
	}
	must(t, run(home, []string{"status"}))
}
