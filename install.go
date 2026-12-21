package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"sort"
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
	External  bool   `json:",omitempty"`
	Managed   []byte `json:",omitempty"`
}
type manifest struct {
	Version string
	Agents  []string
	Entries map[string]record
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
		var err error
		obj, err = decodeHooks(old)
		if err != nil {
			return nil, err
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
		entry := map[string]any{"type": "command", "command": line, "timeout": json.Number("10"), "additionalContextLimit": json.Number("5000")}
		group := map[string]any{"hooks": []any{entry}}
		if event == "SessionStart" {
			group["matcher"] = "^(startup|resume|compact|clear|fork)$"
		}
		for _, existing := range list {
			if reflect.DeepEqual(existing, group) {
				return nil, conflict
			}
		}
		hooks[event] = append(list, group)
	}
	return json.MarshalIndent(obj, "", "  ")
}
func targets(which []string) ([]string, error) {
	names := []string{exeName()}
	for _, rule := range files {
		names = append(names, ".harness/rules/"+rule)
	}
	for _, agent := range which {
		document, ok := docs[agent]
		if !ok || slices.Contains(names, document) {
			return nil, fmt.Errorf("invalid or duplicate agent %q", agent)
		}
		names = append(names, document)
		if agent == "codex" {
			names = append(names, config)
		}
	}
	return names, nil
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
		lock, err := acquireLock(filepath.Join(root, "install.lock"))
		if err != nil {
			return fmt.Errorf("cannot acquire install lock: %w", err)
		}
		defer lock.Close()
	}
	if err := recoverChanges(home, op == "status"); err != nil {
		return err
	}
	var binary []byte
	if op == "install" || op == "update" {
		self, err := os.Executable()
		if err != nil {
			return err
		}
		binary, err = os.ReadFile(self)
		if err != nil {
			return err
		}
	}
	return apply(home, op, selected, binary, write)
}

func sameAgents(installed, selected []string) bool {
	return len(installed) == len(selected) && !slices.ContainsFunc(installed, func(name string) bool { return !slices.Contains(selected, name) })
}

// Only entries recorded at install time belong to this installation.
func skillPath(name string, selected []string) bool {
	if !fs.ValidPath(name) || !filepath.IsLocal(filepath.FromSlash(name)) || strings.ContainsAny(name, "\\:") {
		return false
	}
	for _, agent := range selected {
		if strings.HasPrefix(name, "."+agent+"/skills/") {
			return true
		}
	}
	return false
}

func inventory(home string, installed manifest, changing bool) ([]string, map[string]string, error) {
	names, err := targets(installed.Agents)
	if err != nil {
		return nil, nil, err
	}
	sources := map[string]string{}
	if changing {
		err = fs.WalkDir(assets, "skills", func(src string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() {
				return err
			}
			for _, agent := range installed.Agents {
				if agent != "codex" && strings.Contains(src, "/agents/") {
					continue
				}
				sources["."+agent+"/"+src] = src
			}
			return nil
		})
		if err != nil {
			return nil, nil, err
		}
	}
	// A case-only rename can address the same file on one volume and
	// two different files on another. Keep the original backup with its owner.
	destinations := map[string]string{}
	var skills []string
	for name := range sources {
		key := strings.ToLower(name)
		if other, found := destinations[key]; found {
			return nil, nil, fmt.Errorf("ambiguous skill paths: %s and %s", other, name)
		}
		destinations[key] = name
		skills = append(skills, name)
	}
	for name, rec := range installed.Entries {
		if slices.Contains(names, name) || sources[name] != "" {
			continue
		}
		if !skillPath(name, installed.Agents) {
			return nil, nil, fmt.Errorf("unexpected managed path: %s", name)
		}
		if target, found := destinations[strings.ToLower(name)]; found {
			oldFile, oldErr := os.Lstat(filepath.Join(home, name))
			newFile, newErr := os.Lstat(filepath.Join(home, target))
			if oldErr == nil && newErr == nil && os.SameFile(oldFile, newFile) {
				if _, exists := installed.Entries[target]; exists {
					return nil, nil, fmt.Errorf("duplicate managed path: %s", target)
				}
				installed.Entries[target] = rec
				delete(installed.Entries, name)
				continue
			}
		}
		skills = append(skills, name)
	}
	sort.Strings(skills)
	return append(names, skills...), sources, nil
}

func shared(name string) bool {
	return name == config || name == docs["codex"] || name == docs["claude"] || name == docs["gemini"]
}

func apply(home, op string, selected []string, binary []byte, commit func(string, snapshot) error) error {
	current, err := read(filepath.Join(home, state))
	if err != nil {
		return err
	}
	installed := manifest{Entries: map[string]record{}}
	if current.Exists {
		if json.Unmarshal(current.Data, &installed) != nil || len(installed.Agents) == 0 || installed.Entries == nil {
			return errors.New("invalid state file")
		}
		if op == "install" && !sameAgents(installed.Agents, selected) {
			return errors.New("uninstall before changing the agent selection")
		}
	} else if op == "install" {
		installed.Agents = slices.Clone(selected)
	} else if op == "status" {
		fmt.Println("Harness is not installed.")
		return nil
	} else {
		return errors.New("no installation found")
	}
	changing := op == "install" || op == "update"
	names, sources, err := inventory(home, installed, changing)
	if err != nil {
		return err
	}
	before := map[string]snapshot{state: current}
	next := map[string]snapshot{}
	for _, name := range names {
		file, err := safeRead(home, name)
		if err != nil {
			return err
		}
		before[name] = file
		rec, known := installed.Entries[name]
		if known && rec.Installed == "" {
			return fmt.Errorf("invalid state entry: %s", name)
		}
		if !known {
			if current.Exists && sources[name] == "" {
				return fmt.Errorf("missing state entry: %s", name)
			}
			if file.Exists && strings.HasPrefix(name, ".harness/") {
				return fmt.Errorf("unmanaged file: %s", name)
			}
			installed.Entries[name] = record{Original: file}
		} else if !file.Exists || (!shared(name) && digest(file.Data) != rec.Installed) {
			return fmt.Errorf("missing or modified %s; back up and reconcile edits first", name)
		}
	}
	legacy := legacyInstall(installed)
	for _, name := range names {
		rec := installed.Entries[name]
		file := before[name]
		var result snapshot
		switch {
		case shared(name):
			result, rec, err = planShared(name, filepath.Join(home, exeName()), rec, file, legacy, op)
		case op == "status":
			if name == exeName() && runtime.GOOS != "windows" && file.Mode&0100 == 0 {
				return errors.New("installed Harness lacks owner execute permission; run update")
			}
			continue
		case !changing || skillPath(name, installed.Agents) && sources[name] == "":
			result = rec.Original
			delete(installed.Entries, name)
			next[name] = result
			continue
		case name == exeName():
			result = snapshot{binary, 0700, true}
			if file.Exists && runtime.GOOS != "windows" {
				result.Mode = file.Mode | 0100
			}
		default:
			src := sources[name]
			if src == "" {
				src = strings.TrimPrefix(name, ".harness/")
			}
			data, readErr := assets.ReadFile(src)
			if readErr != nil {
				return readErr
			}
			result = snapshot{data, 0600, true}
			if file.Exists {
				result.Mode = file.Mode
				if rec.Installed == "" && !bytes.Equal(normalize(file.Data), normalize(data)) {
					return fmt.Errorf("existing skill differs: %s; back up and reconcile it first", name)
				}
			}
		}
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		next[name] = result
		rec.Installed = digest(result.Data)
		installed.Entries[name] = rec
	}
	if op == "status" {
		fmt.Printf("Installed %s: %s. Managed content matches. Runtime loading and trust are not checked.\n", installed.Version, strings.Join(installed.Agents, ", "))
		return nil
	}
	if op == "uninstall" {
		slices.Reverse(names)
	} else {
		installed.Version = version
		data, err := json.MarshalIndent(installed, "", "  ")
		if err != nil {
			return err
		}
		next[state] = snapshot{data, 0600, true}
	}
	if err := transact(home, append(names, state), before, next, commit); err != nil {
		return err
	}
	fmt.Println("Completed:", op, strings.Join(installed.Agents, ", "))
	if op != "uninstall" && !bytes.Equal(before[config].Data, next[config].Data) {
		fmt.Println("Review changed Codex hooks in Settings > Hooks or /hooks before use.")
	}
	return nil
}
