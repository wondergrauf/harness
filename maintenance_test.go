package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestSelection(t *testing.T) {
	home := t.TempDir()
	must(t, run(home, []string{"install", "--codex", "--claude"}))
	must(t, run(home, []string{"install", "--claude", "--codex"}))
	if run(home, []string{"install", "--codex", "--gemini"}) == nil {
		t.Fatal("changed selection ignored")
	}
}

func TestSharedFiles(t *testing.T) {
	home := t.TempDir()
	must(t, run(home, []string{"install", "--all"}))
	hookFile := filepath.Join(home, config)
	extra := `{"hooks":[{"type":"command","command":"other"}]}`
	text := strings.Replace(get(t, hookFile), `"SessionStart": [`, `"SessionStart": [`+extra+",", 1)
	text = strings.Replace(text, "{", `{"large":9007199254740993,`, 1)
	must(t, os.WriteFile(hookFile, []byte(text), 0600))
	for _, name := range docs {
		file := filepath.Join(home, name)
		must(t, os.WriteFile(file, []byte("before"+get(t, file)+"after"), 0600))
	}
	for _, cmd := range []string{"status", "update", "update"} {
		must(t, run(home, []string{cmd}))
	}
	if get(t, hookFile) != text {
		t.Fatal("unrelated hook changes rewritten")
	}
	must(t, run(home, []string{"uninstall"}))
	for _, name := range docs {
		data := get(t, filepath.Join(home, name))
		if !strings.HasPrefix(data, "before") || !strings.HasSuffix(data, "after") || strings.Contains(data, begin) {
			t.Fatal(data)
		}
	}
	data := get(t, hookFile)
	if !json.Valid([]byte(data)) || !strings.Contains(data, "other") || !strings.Contains(data, "9007199254740993") || strings.Contains(data, "selfcheck") {
		t.Fatal(data)
	}
}

func TestModifiedHook(t *testing.T) {
	home := t.TempDir()
	must(t, run(home, []string{"install", "--codex"}))
	hookFile := filepath.Join(home, config)
	data := strings.Replace(get(t, hookFile), "selfcheck", "custom", 1)
	must(t, os.WriteFile(hookFile, []byte(data), 0600))
	for _, cmd := range []string{"status", "update", "uninstall"} {
		if run(home, []string{cmd}) == nil || get(t, hookFile) != data {
			t.Fatal(cmd)
		}
	}
}

func TestSkillInventory(t *testing.T) {
	home := t.TempDir()
	must(t, run(home, []string{"install", "--codex"}))
	statePath := filepath.Join(home, state)
	var m manifest
	must(t, json.Unmarshal([]byte(get(t, statePath)), &m))
	const added = ".codex/skills/codebase-review/references/quick.md"
	const retired = ".codex/skills/codebase-review/references/old.md"
	oldFile := filepath.Join(home, retired)
	must(t, os.Rename(filepath.Join(home, added), oldFile))
	m.Entries[retired] = m.Entries[added]
	delete(m.Entries, added)
	data, err := json.Marshal(m)
	must(t, err)
	must(t, os.WriteFile(statePath, data, 0600))
	must(t, run(home, []string{"status"}))
	must(t, run(home, []string{"update"}))
	if _, err := os.Stat(oldFile); !os.IsNotExist(err) {
		t.Fatal("retired file remains")
	}
	get(t, filepath.Join(home, added))
	must(t, run(home, []string{"uninstall"}))
}

func TestInterruptedInstall(t *testing.T) {
	if home := os.Getenv("HARNESS_TEST_CRASH_HOME"); home != "" {
		lock, err := acquireLock(filepath.Join(home, ".harness", "install.lock"))
		must(t, err)
		defer lock.Close()
		must(t, apply(home, "install", []string{"codex"}, []byte("partial"), func(name string, file snapshot) error {
			if name == filepath.Join(home, state) {
				os.Exit(42)
			}
			return write(name, file)
		}))
		t.Fatal("missing crash")
	}
	home := t.TempDir()
	must(t, os.MkdirAll(filepath.Join(home, ".harness"), 0700))
	cmd := exec.Command(os.Args[0], "-test.run=^TestInterruptedInstall$")
	cmd.Env = append(os.Environ(), "HARNESS_TEST_CRASH_HOME="+home)
	if err := cmd.Run(); err == nil || cmd.ProcessState.ExitCode() != 42 {
		t.Fatal(err)
	}
	if run(home, []string{"status"}) == nil {
		t.Fatal("partial installation hidden")
	}
	file := filepath.Join(home, config)
	saved := get(t, file)
	must(t, os.WriteFile(file, []byte("external edit"), 0600))
	if run(home, []string{"install", "--codex"}) == nil || get(t, file) != "external edit" {
		t.Fatal("lost external changes")
	}
	must(t, os.WriteFile(file, []byte(saved), 0600))
	must(t, run(home, []string{"install", "--codex"}))
	if _, err := os.Stat(filepath.Join(home, pending)); !os.IsNotExist(err) {
		t.Fatal("unfinished recovery")
	}
	must(t, run(home, []string{"uninstall"}))
}

func TestLock(t *testing.T) {
	home := t.TempDir()
	path := filepath.Join(home, "install.lock")
	first, err := acquireLock(path)
	must(t, err)
	if second, err := acquireLock(path); err == nil {
		second.Close()
		t.Fatal("concurrent lock")
	}
	must(t, first.Close())
}

func TestInstructionSpacing(t *testing.T) {
	for _, nl := range []string{"\n", "\r\n"} {
		home := t.TempDir()
		file := filepath.Join(home, docs["codex"])
		must(t, os.MkdirAll(filepath.Dir(file), 0700))
		want := "user notes" + nl + nl + nl
		must(t, os.WriteFile(file, []byte(want), 0600))
		for range 3 {
			must(t, run(home, []string{"install", "--codex"}))
			data := strings.ReplaceAll(strings.ReplaceAll(get(t, file), "\r\n", "\n"), "\n", nl)
			extra := nl + "more notes" + nl
			must(t, os.WriteFile(file, []byte(data+extra), 0600))
			must(t, run(home, []string{"update"}))
			must(t, run(home, []string{"uninstall"}))
			want += extra
			if got := get(t, file); got != want {
				t.Fatalf("expected %q, got %q", want, got)
			}
		}
	}
}

func TestJoiningUserInstructions(t *testing.T) {
	for _, nl := range []string{"\n", "\r\n"} {
		for _, tail := range []string{"", nl} {
			for _, head := range []string{"", nl} {
				before := "A" + tail
				after := head + "B"
				want := before + after
				if tail == "" && head == "" {
					want = before + nl + after
				}
				managed := instructionBlock(docs["codex"])
				block := strings.ReplaceAll(string(managed), "\n", nl)
				file := snapshot{[]byte(before + nl + nl + block + nl + after), 0600, true}
				result, _, err := planShared(docs["codex"], "", record{Installed: "modified", Managed: managed}, file, false, "uninstall")
				must(t, err)
				if string(result.Data) != want {
					t.Fatalf("got %q want %q", result.Data, want)
				}
			}
		}
	}
}

func TestMovedHome(t *testing.T) {
	parent := t.TempDir()
	from, to := filepath.Join(parent, "old"), filepath.Join(parent, "new")
	must(t, run(from, []string{"install", "--codex"}))
	must(t, os.Rename(from, to))
	if err := run(to, []string{"status"}); err == nil || !strings.Contains(err.Error(), "update") {
		t.Fatalf("expected migration advice, got %v", err)
	}
	must(t, run(to, []string{"update"}))
	must(t, run(to, []string{"status"}))
	expected, err := installHooks(nil, filepath.Join(to, exeName()), false)
	must(t, err)
	if get(t, filepath.Join(to, config)) != string(expected) {
		t.Fatal("stale hook command")
	}
}

func TestDuplicateKeys(t *testing.T) {
	for _, data := range []string{`{"hooks":{},"meta":"first","meta":"last"}`, `{"hooks":{"Stop":[{"key":1,"\u006bey":2}]}}`} {
		home := t.TempDir()
		path := filepath.Join(home, config)
		must(t, os.MkdirAll(filepath.Dir(path), 0700))
		must(t, os.WriteFile(path, []byte(data), 0600))
		if run(home, []string{"install", "--codex"}) == nil || get(t, path) != data {
			t.Fatal("accepted duplicate")
		}
	}
	home := t.TempDir()
	must(t, run(home, []string{"install", "--codex"}))
	path := filepath.Join(home, config)
	data := strings.Replace(get(t, path), "{", `{"x":1,"x":2,`, 1)
	must(t, os.WriteFile(path, []byte(data), 0600))
	for _, op := range []string{"update", "uninstall"} {
		if run(home, []string{op}) == nil || get(t, path) != data {
			t.Fatal(op)
		}
	}
}

func TestModeFingerprint(t *testing.T) {
	file := snapshot{[]byte("same"), 0700, true}
	other := file
	other.Mode = 0600
	legacy := change{}
	current := change{CheckMode: true}
	if legacy.fingerprint(file) != legacy.fingerprint(other) || current.fingerprint(file) == current.fingerprint(other) {
		t.Fatal("mode tracking")
	}
}
