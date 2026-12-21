package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReviewUpgrade(t *testing.T) {
	home := t.TempDir()
	must(t, run(home, []string{"install", "--all"}))
	file := func(n string) string { return filepath.Join(home, n) }
	var m manifest
	must(t, json.Unmarshal([]byte(get(t, file(state))), &m))
	count := 0
	for n := range m.Entries {
		if strings.Contains(n, "/skills/") {
			count++
			if strings.Contains(n, "/agents/") && !strings.HasPrefix(n, ".codex/") {
				t.Fatal(n)
			}
			must(t, os.Remove(file(n)))
			delete(m.Entries, n)
		}
	}
	if count != 19 {
		t.Fatal(count)
	}
	m.CodebaseReview = false
	m.Version = "v0.1.0"
	old, err := json.Marshal(m)
	must(t, err)
	must(t, os.WriteFile(file(state), old, 0600))
	must(t, run(home, []string{"status"}))
	entry := file(".codex/skills/codebase-review/SKILL.md")
	must(t, os.WriteFile(entry, []byte("custom"), 0600))
	if run(home, []string{"update"}) == nil || get(t, entry) != "custom" || get(t, file(state)) != string(old) {
		t.Fatal("conflicting skill")
	}
	original, err := assets.ReadFile("skills/codebase-review/SKILL.md")
	must(t, err)
	must(t, os.WriteFile(entry, original, 0600))
	must(t, run(home, []string{"update"}))
	for _, a := range agents {
		for _, stage := range []string{"quick", "strategy", "engineering", "practical", "unused"} {
			if !strings.Contains(get(t, file("."+a+"/skills/codebase-review/references/"+stage+".md")), "- [ ]") {
				t.Fatal(a, stage)
			}
		}
	}
	must(t, run(home, []string{"uninstall"}))
	if get(t, entry) != string(original) {
		t.Fatal("original lost")
	}
	if _, err := os.Stat(file(".gemini/skills/codebase-review/SKILL.md")); !os.IsNotExist(err) {
		t.Fatal(err)
	}
}
