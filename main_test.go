package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
func get(t *testing.T, p string) string {
	t.Helper()
	b, e := os.ReadFile(p)
	must(t, e)
	return string(b)
}
func TestLifecycle(t *testing.T) {
	home := t.TempDir()
	original := map[string]string{config: `{ "hooks":{"SessionStart":[{"hooks":[]}],"Stop":[]},"custom":9007199254740993 }`, docs["codex"]: "user instructions", docs["claude"]: "keep me\n"}
	for p, v := range original {
		n := filepath.Join(home, p)
		must(t, os.MkdirAll(filepath.Dir(n), 0700))
		must(t, os.WriteFile(n, []byte(v), 0600))
	}
	for _, a := range [][]string{{"install", "--all"}, {"install", "--all"}, {"update"}, {"status"}} {
		must(t, run(home, a))
	}
	h := get(t, filepath.Join(home, config))
	if !json.Valid([]byte(h)) || strings.Count(h, "UserPromptSubmit") != 1 || strings.Count(h, "additionalContextLimit") != 2 || !strings.Contains(h, "9007199254740993") || !strings.Contains(h, "Stop") {
		t.Fatal(h)
	}
	for _, p := range docs {
		b := get(t, filepath.Join(home, p))
		if strings.Count(b, "Harness:begin") != 1 || !strings.HasPrefix(b, original[p]) {
			t.Fatal(b)
		}
	}
	var out bytes.Buffer
	must(t, hook(filepath.Join(home, ".harness"), "load", strings.NewReader(`{"source":"startup"}`), &out))
	for _, part := range []string{"BEGIN Harness", "1.9. Self-Review", "2.6. Completion", "3.5. Closing", "END Harness"} {
		if !strings.Contains(out.String(), part) {
			t.Error(part)
		}
	}
	must(t, run(home, []string{"uninstall"}))
	for p, v := range original {
		if get(t, filepath.Join(home, p)) != v {
			t.Fatal(p)
		}
	}
	for _, p := range []string{exeName(), state, docs["gemini"]} {
		if _, e := os.Stat(filepath.Join(home, p)); !os.IsNotExist(e) {
			t.Fatal(p)
		}
	}
}
func TestSessionStartBudget(t *testing.T) {
	home := t.TempDir()
	must(t, run(home, []string{"install", "--codex"}))
	var cfg struct {
		Hooks map[string][]struct {
			Hooks []struct{ AdditionalContextLimit int }
		}
	}
	must(t, json.Unmarshal([]byte(get(t, filepath.Join(home, config))), &cfg))
	limit := cfg.Hooks["SessionStart"][0].Hooks[0].AdditionalContextLimit
	if limit != 5000 {
		t.Fatalf("SessionStart limit changed from 5000 to %d", limit)
	}
	var out bytes.Buffer
	must(t, hook(filepath.Join(home, ".harness"), "load", strings.NewReader(`{"source":"startup"}`), &out))
	// Codex estimated 5,112 tokens for 20,445 bytes in v0.6.0. Include
	// framing and reserve headroom for client estimation and release labels.
	if tokens := (out.Len() + 3) / 4; tokens*5 > limit*4 {
		t.Fatalf("SessionStart uses ~%d tokens of %d, exceeding 80%% of the hook limit", tokens, limit)
	}
	for _, name := range files {
		rule, err := assets.ReadFile("rules/" + name)
		must(t, err)
		if !bytes.Contains(out.Bytes(), bytes.TrimSpace(rule)) {
			t.Errorf("incomplete %s in SessionStart", name)
		}
	}
}

func TestPreserveEdits(t *testing.T) {
	h := t.TempDir()
	must(t, run(h, []string{"install", "--codex"}))
	p := filepath.Join(h, docs["codex"])
	must(t, os.WriteFile(p, []byte("edited"), 0600))
	for _, cmd := range []string{"update", "uninstall", "status"} {
		if run(h, []string{cmd}) == nil || get(t, p) != "edited" {
			t.Fatal(cmd)
		}
	}
}
func TestInvalidConfig(t *testing.T) {
	h := t.TempDir()
	p := filepath.Join(h, config)
	must(t, os.MkdirAll(filepath.Dir(p), 0700))
	for _, v := range []string{"{", "null", `{"hooks":[] }`, `{"hooks":{"SessionStart":0}}`} {
		must(t, os.WriteFile(p, []byte(v), 0600))
		if run(h, []string{"install", "--codex"}) == nil || get(t, p) != v {
			t.Fatal(v)
		}
		if _, e := os.Stat(filepath.Join(h, exeName())); !os.IsNotExist(e) {
			t.Fatal("partial installation")
		}
	}
}
func TestManual(t *testing.T) {
	for q, ok := range map[string]bool{"selfcheck": true, "SELF CHECK?": true, "self-check\nReview the goal": true, "review yourself": true, "check yourself": true, "what is selfcheck?": false, "do not selfcheck": false, "check yourself and edit": false, "": false} {
		var out bytes.Buffer
		b, _ := json.Marshal(map[string]string{"prompt": q})
		must(t, hook(t.TempDir(), "selfcheck", bytes.NewReader(b), &out))
		if ok != (out.Len() > 0) || ok && !json.Valid(out.Bytes()) {
			t.Fatal(q)
		}
	}
}
func TestRollback(t *testing.T) {
	h := t.TempDir()
	must(t, os.MkdirAll(filepath.Join(h, ".harness"), 0700))
	count := 0
	fail := func(p string, v snapshot) error {
		count++
		if count == 5 {
			return os.ErrPermission
		}
		return write(p, v)
	}
	if apply(h, "install", []string{"codex"}, []byte("binary"), fail) == nil || count != 5 {
		t.Fatal("failure not exercised")
	}
	for _, p := range []string{exeName(), state, ".harness/rules/general.md", config} {
		if _, e := os.Stat(filepath.Join(h, p)); !os.IsNotExist(e) {
			t.Fatal(p)
		}
	}
}
