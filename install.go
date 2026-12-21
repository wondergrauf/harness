package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
)

type snapshot struct {
	Data   []byte
	Mode   os.FileMode
	Exists bool
}
type record struct {
	Original  snapshot
	Installed string
}
type manifest struct {
	CodebaseReview bool
	Version        string
	Agents         []string
	Entries        map[string]record
}

var docs = map[string]string{"codex": ".codex/AGENTS.md", "claude": ".claude/CLAUDE.md", "gemini": ".gemini/GEMINI.md"}

const config = ".codex/hooks.json"
const state = ".harness/state.json"

func exeName() string {
	if runtime.GOOS == "windows" {
		return ".harness/harness.exe"
	}
	return ".harness/harness"
}
func read(p string) (snapshot, error) {
	s, e := os.Lstat(p)
	if os.IsNotExist(e) {
		return snapshot{}, nil
	}
	if e != nil {
		return snapshot{}, e
	}
	if !s.Mode().IsRegular() {
		return snapshot{}, fmt.Errorf("expected regular file: %s", p)
	}
	b, e := os.ReadFile(p)
	return snapshot{b, s.Mode().Perm(), true}, e
}
func write(p string, v snapshot) error {
	if !v.Exists {
		return os.Remove(p)
	}
	f, e := os.CreateTemp(filepath.Dir(p), ".harness-*")
	if e != nil {
		return e
	}
	name := f.Name()
	defer os.Remove(name)
	_, e = f.Write(v.Data)
	if e == nil {
		e = f.Chmod(v.Mode)
	}
	if err := f.Close(); e == nil {
		e = err
	}
	if e != nil {
		return e
	}
	return os.Rename(name, p)
}
func installHooks(old []byte, bin string, legacy bool) ([]byte, error) {
	obj := map[string]any{}
	if len(bytes.TrimSpace(old)) > 0 {
		dec := json.NewDecoder(bytes.NewReader(old))
		dec.UseNumber()
		if !json.Valid(old) || dec.Decode(&obj) != nil || obj == nil {
			return nil, errors.New("invalid hooks.json, leaving it untouched")
		}
	}
	if legacy {
		obj = map[string]any{}
	}
	if _, ok := obj["hooks"]; !ok {
		obj["hooks"] = map[string]any{}
	}
	hooks, ok := obj["hooks"].(map[string]any)
	if !ok {
		return nil, errors.New("invalid hooks object")
	}
	cmd := "'" + strings.ReplaceAll(bin, "'", "'\\''") + "'"
	if runtime.GOOS == "windows" {
		if strings.ContainsAny(bin, "\"%$`!\r\n") {
			return nil, errors.New("unsupported shell characters in Windows home path")
		}
		cmd = `cmd.exe /d /c ""` + bin + `"`
		if !strings.ContainsAny(bin, " &()^'") {
			cmd = bin
		}
	}
	for event, sub := range map[string]string{"SessionStart": "load", "UserPromptSubmit": "selfcheck"} {
		var list []any
		if x, found := hooks[event]; found {
			var ok bool
			list, ok = x.([]any)
			if !ok {
				return nil, fmt.Errorf("invalid %s hooks", event)
			}
		}
		line := cmd + " " + sub
		if strings.HasPrefix(cmd, "cmd.exe /d /c ") {
			line += string(rune(34))
		}
		entry := map[string]any{"type": "command", "command": line, "timeout": 10, "additionalContextLimit": 5000}
		group := map[string]any{"hooks": []any{entry}}
		if event == "SessionStart" {
			group["matcher"] = "^(startup|resume|compact|clear|fork)$"
		}
		hooks[event] = append(list, group)
	}
	return json.MarshalIndent(obj, "", "  ")
}
func targets(which []string) ([]string, error) {
	t := []string{exeName()}
	for _, n := range files {
		t = append(t, ".harness/rules/"+n)
	}
	for _, a := range which {
		p, ok := docs[a]
		if !ok || slices.Contains(t, p) {
			return nil, fmt.Errorf("invalid or duplicate agent %q", a)
		}
		t = append(t, p)
		if a == "codex" {
			t = append(t, config)
		}
	}
	return t, nil
}
func manage(home string, args []string) error {
	op := args[0]
	if op != "install" && len(args) != 1 {
		return errors.New("unexpected arguments")
	}
	var selected []string
	if op == "install" {
		for _, f := range args[1:] {
			if f == "--all" {
				selected = append(selected, agents...)
			} else {
				selected = append(selected, strings.TrimPrefix(f, "--"))
			}
		}
		if len(selected) == 0 {
			return errors.New("select --codex, --claude, --gemini or --all")
		}
		if _, err := targets(selected); err != nil {
			return err
		}
	}
	root := filepath.Join(home, ".harness")
	if s, e := os.Lstat(root); e == nil && (!s.IsDir() || s.Mode()&os.ModeSymlink != 0) {
		return errors.New("unsafe harness directory")
	}
	if op != "status" {
		if e := os.MkdirAll(root, 0700); e != nil {
			return e
		}
		lock := filepath.Join(root, "install.lock")
		if e := os.Mkdir(lock, 0700); e != nil {
			return fmt.Errorf("cannot acquire install lock: %w", e)
		}
		defer os.Remove(lock)
	}
	self, e := os.Executable()
	if e != nil {
		return e
	}
	binary, e := os.ReadFile(self)
	if e != nil {
		return e
	}
	return apply(home, op, selected, binary, write)
}
func apply(home, op string, selected []string, binary []byte, commit func(string, snapshot) error) error {
	path := func(n string) string { return filepath.Join(home, filepath.FromSlash(n)) }
	current, e := read(path(state))
	if e != nil {
		return e
	}
	m := manifest{Agents: selected, Entries: map[string]record{}}
	if current.Exists {
		if json.Unmarshal(current.Data, &m) != nil || len(m.Agents) == 0 || m.Entries == nil {
			return errors.New("invalid state file")
		}
		if op == "install" && !slices.Equal(m.Agents, selected) {
			return errors.New("uninstall before changing the agent selection")
		}
	} else if op != "install" {
		if op == "status" {
			fmt.Println("Harness is not installed.")
			return nil
		}
		return errors.New("no installation found")
	}
	names, e := targets(m.Agents)
	if e != nil {
		return e
	}
	// Older manifests have no skill entries. Only install/update adds them.
	adding := !m.CodebaseReview && (op == "install" || op == "update")
	skillFiles := map[string]string{}
	if m.CodebaseReview || adding {
		e = fs.WalkDir(assets, "skills/codebase-review", func(src string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			for _, a := range m.Agents {
				if a != "codex" && strings.Contains(src, "/agents/") {
					continue
				}
				dst := "." + a + "/" + src
				names = append(names, dst)
				skillFiles[dst] = src
			}
			return nil
		})
		if e != nil {
			return e
		}
		m.CodebaseReview = true
	}
	before := map[string]snapshot{state: current}
	for _, n := range names {
		for dir := filepath.Dir(path(n)); dir != home; dir = filepath.Dir(dir) {
			if dir == filepath.Dir(dir) {
				return errors.New("invalid home path")
			}
			if s, err := os.Lstat(dir); err == nil && !s.IsDir() {
				return fmt.Errorf("unsupported directory: %s", dir)
			}
		}
		v, err := read(path(n))
		if err != nil {
			return err
		}
		before[n] = v
		if src, skill := skillFiles[n]; skill && adding {
			if v.Exists {
				data, err := assets.ReadFile(src)
				if err != nil {
					return err
				}
				if !bytes.Equal(bytes.ReplaceAll(v.Data, []byte("\r\n"), []byte("\n")), bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n"))) {
					return fmt.Errorf("existing skill differs: %s; back up and reconcile it first", n)
				}
			}
			m.Entries[n] = record{Original: v}
		} else if current.Exists {
			rec, ok := m.Entries[n]
			if !ok || !v.Exists || digest(v.Data) != rec.Installed {
				return fmt.Errorf("missing or modified %s; back up and reconcile edits first", n)
			}
		} else {
			if strings.HasPrefix(n, ".harness/") && v.Exists {
				return fmt.Errorf("unmanaged file: %s", n)
			}
			m.Entries[n] = record{Original: v}
		}
	}
	if op == "status" {
		fmt.Printf("Installed %s: %s. Managed files match. Runtime loading and trust are not checked.\n", m.Version, strings.Join(m.Agents, ", "))
		return nil
	}
	original := func(n string) []byte { return m.Entries[n].Original.Data }
	// Recognize only the exact, unmodified pre-release PowerShell configuration.
	legacy := digest(original(config)) == "ed7a3ae83a781662aa1353381d56eb7919e987d184d5f55498a20a7a5ad199e8" && digest(original(docs["codex"])) == "10a3f69333b270dfa92569e80c92f449692f81e1536ae0912277f704d3cebf24"
	next := map[string]snapshot{}
	for _, n := range names {
		rec := m.Entries[n]
		if op == "uninstall" {
			next[n] = rec.Original
			continue
		}
		buf := rec.Original.Data
		mode := os.FileMode(0600)
		if rec.Original.Exists {
			mode = rec.Original.Mode
		}
		switch {
		case skillFiles[n] != "":
			buf, e = assets.ReadFile(skillFiles[n])
		case n == exeName():
			buf = binary
			mode = 0700
		case strings.HasPrefix(n, ".harness/rules/"):
			buf, e = assets.ReadFile(strings.TrimPrefix(n, ".harness/"))
		case n == config:
			buf, e = installHooks(buf, path(exeName()), legacy)
		default:
			if bytes.Contains(buf, []byte("<!-- Harness:begin -->")) {
				return fmt.Errorf("unmanaged Harness block in %s", n)
			}
			body := intro + "\n" + diagnostics + "\n"
			if n == docs["codex"] {
				if legacy {
					buf = nil
				}
				body += fallback
			} else {
				for _, f := range files {
					body += "\n@../.harness/rules/" + f + "\n"
				}
			}
			buf = []byte(string(buf) + "\n\n<!-- Harness:begin -->\n" + body + "\n<!-- Harness:end -->\n")
		}
		if e != nil {
			return e
		}
		next[n] = snapshot{buf, mode, true}
		rec.Installed = digest(buf)
		m.Entries[n] = rec
	}
	if op == "uninstall" {
		slices.Reverse(names)
	} else {
		m.Version = version
		data, err := json.MarshalIndent(m, "", "  ")
		if err != nil {
			return err
		}
		next[state] = snapshot{data, 0600, true}
	}
	names = append(names, state)
	var done []string
	for _, n := range names {
		v := next[n]
		prior := before[n]
		if v.Exists == prior.Exists && bytes.Equal(v.Data, prior.Data) {
			continue
		}
		p := path(n)
		if err := os.MkdirAll(filepath.Dir(p), 0700); err != nil {
			e = err
		} else {
			check, err := read(p)
			if err != nil {
				e = err
			} else if check.Exists != prior.Exists || !bytes.Equal(check.Data, prior.Data) {
				e = fmt.Errorf("concurrent change: %s", n)
			} else {
				e = commit(p, v)
			}
		}
		if e != nil {
			for i := len(done) - 1; i >= 0; i-- {
				k := done[i]
				e = errors.Join(e, write(path(k), before[k]))
			}
			return e
		}
		done = append(done, n)
	}
	fmt.Println("Completed:", op, strings.Join(m.Agents, ", "))
	if slices.Contains(m.Agents, "codex") {
		fmt.Println("Review changed Codex hooks in Settings > Hooks or /hooks before use.")
	}
	return nil
}
