package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestReviewUpgrade(t *testing.T) {
	home := t.TempDir()
	must(t, run(home, []string{"install", "--all"}))
	file := func(n string) string { return filepath.Join(home, n) }
	// Captured from a clean v0.1.0 install --all. Adapt only paths and
	// digests for the test executable, temporary home and checkout.
	var fixture struct {
		Version string
		Agents  []string
		Entries map[string]map[string]any
	}
	must(t, json.Unmarshal([]byte(get(t, "testdata/state-v010.json")), &fixture))
	// Reproduce the original Codex instructions as well as the old manifest format.
	agentFile := []byte("\n\n" + string(blockWithFallback(docs["codex"], pre030Fallback)) + "\n")
	if digest(agentFile) != fixture.Entries[docs["codex"]]["Installed"] {
		t.Fatal("incorrect v0.1.0 Codex fixture")
	}
	must(t, os.WriteFile(file(docs["codex"]), agentFile, 0600))
	if exeName() != ".harness/harness.exe" {
		fixture.Entries[exeName()] = fixture.Entries[".harness/harness.exe"]
		delete(fixture.Entries, ".harness/harness.exe")
	}
	for name, entry := range fixture.Entries {
		if _, found := entry["Managed"]; found {
			t.Fatal("unexpected modern record")
		}
		entry["Installed"] = digest([]byte(get(t, file(name))))
	}
	for _, agent := range agents {
		dir := file("." + agent + "/skills")
		must(t, filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			return os.Remove(path)
		}))
	}
	old, err := json.Marshal(fixture)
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

func TestBundledSkills(t *testing.T) {
	home := t.TempDir()
	must(t, run(home, []string{"install", "--all"}))
	bundles, err := assets.ReadDir("skills")
	must(t, err)
	for _, bundle := range bundles {
		if !bundle.IsDir() {
			continue
		}
		for _, agent := range agents {
			root := filepath.Join(home, "."+agent, "skills", bundle.Name())
			entry := strings.ReplaceAll(get(t, filepath.Join(root, "SKILL.md")), "\r\n", "\n")
			if !strings.Contains(entry, "name: "+bundle.Name()+"\n") {
				t.Errorf("missing skill name in %s", root)
			}
			if agent == "codex" {
				ui := get(t, filepath.Join(root, "agents", "openai.yaml"))
				if !strings.Contains(ui, "display_name:") {
					t.Errorf("missing display name in %s", root)
				}
			}
			for _, link := range regexp.MustCompile(`\]\((references/[^)]+)\)`).FindAllStringSubmatch(entry, -1) {
				if strings.TrimSpace(get(t, filepath.Join(root, link[1]))) == "" {
					t.Errorf("empty reference %s", link[1])
				}
			}
		}
	}
}

func TestCaseOnlySkillRename(t *testing.T) {
	home := t.TempDir()
	must(t, run(home, []string{"install", "--codex"}))
	const current = ".codex/skills/codebase-review/references/quick.md"
	const former = ".codex/skills/codebase-review/references/Quick.md"
	stateFile := filepath.Join(home, state)
	var m manifest
	must(t, json.Unmarshal([]byte(get(t, stateFile)), &m))
	actual := filepath.Join(home, current)
	expected := get(t, actual)
	must(t, os.Rename(actual, filepath.Join(home, "temp")))
	must(t, os.Rename(filepath.Join(home, "temp"), filepath.Join(home, former)))
	m.Entries[former] = m.Entries[current]
	delete(m.Entries, current)
	data, err := json.Marshal(m)
	must(t, err)
	must(t, os.WriteFile(stateFile, data, 0600))
	must(t, run(home, []string{"update"}))
	must(t, run(home, []string{"status"}))
	if get(t, actual) != expected {
		t.Fatal("renamed file changed")
	}
	must(t, run(home, []string{"uninstall"}))
	for _, name := range []string{current, former} {
		if _, err := os.Stat(filepath.Join(home, name)); !os.IsNotExist(err) {
			t.Fatal(name)
		}
	}
}
