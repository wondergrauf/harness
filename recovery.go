package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
)

const pending = ".harness/pending.json"

type change struct {
	Name      string
	Before    snapshot
	After     string
	CheckMode bool `json:",omitempty"`
}

func fingerprint(file snapshot) string {
	if !file.Exists {
		return ""
	}
	return digest(file.Data)
}

// Older journals contain content digests only.
func (item change) fingerprint(file snapshot) string {
	if item.CheckMode && file.Exists {
		return fmt.Sprintf("%o:%s", file.Mode.Perm(), fingerprint(file))
	}
	return fingerprint(file)
}
func safeRead(home, name string) (snapshot, error) {
	full := filepath.Join(home, filepath.FromSlash(name))
	for dir := filepath.Dir(full); dir != home; dir = filepath.Dir(dir) {
		if dir == filepath.Dir(dir) {
			return snapshot{}, errors.New("invalid home path")
		}
		info, err := os.Lstat(dir)
		if err == nil && !info.IsDir() {
			return snapshot{}, fmt.Errorf("unsupported directory: %s", dir)
		}
		if err != nil && !os.IsNotExist(err) {
			return snapshot{}, err
		}
	}
	return read(full)
}

func transact(home string, names []string, before, next map[string]snapshot, commit func(string, snapshot) error) error {
	var changes []change
	for _, name := range names {
		item := change{Name: name, Before: before[name], CheckMode: name == exeName() && runtime.GOOS != "windows"}
		item.After = item.fingerprint(next[name])
		if item.fingerprint(item.Before) != item.After {
			changes = append(changes, item)
		}
	}
	if len(changes) == 0 {
		return nil
	}
	data, err := json.Marshal(changes)
	if err != nil {
		return err
	}
	journal := filepath.Join(home, pending)
	if err = write(journal, snapshot{data, 0600, true}); err != nil {
		return err
	}
	for _, item := range changes {
		full := filepath.Join(home, item.Name)
		current, err := safeRead(home, item.Name)
		if err == nil && item.fingerprint(current) != item.fingerprint(item.Before) {
			err = fmt.Errorf("concurrent change: %s", item.Name)
		}
		if err == nil {
			err = os.MkdirAll(filepath.Dir(full), 0700)
		}
		if err == nil {
			err = commit(full, next[item.Name])
		}
		if err != nil {
			return errors.Join(err, recoverChanges(home, false))
		}
	}
	return os.Remove(journal)
}

// A completed write set only needs cleanup. Otherwise restore in reverse
// order, retaining the journal until all affected files are accounted for.
func recoverChanges(home string, statusOnly bool) error {
	journal := filepath.Join(home, pending)
	file, err := read(journal)
	if err != nil || !file.Exists {
		return err
	}
	if statusOnly {
		return errors.New("unfinished operation; retry the interrupted command to recover")
	}
	var changes []change
	if json.Unmarshal(file.Data, &changes) != nil || len(changes) == 0 {
		return errors.New("invalid recovery file")
	}
	allowed, _ := targets(agents)
	allowed = append(allowed, state)
	var applied []change
	for _, item := range changes {
		if !slices.Contains(allowed, item.Name) && !skillPath(item.Name, agents) {
			return errors.New("unexpected recovery path")
		}
		current, err := safeRead(home, item.Name)
		if err != nil {
			return err
		}
		switch item.fingerprint(current) {
		case item.fingerprint(item.Before):
		case item.After:
			applied = append(applied, item)
		default:
			return fmt.Errorf("conflicting change during recovery: %s; preserve edits before retrying", item.Name)
		}
	}
	if len(applied) != len(changes) {
		slices.Reverse(applied)
		for _, item := range applied {
			current, err := safeRead(home, item.Name)
			if err != nil {
				return err
			}
			if item.fingerprint(current) != item.After {
				return fmt.Errorf("concurrent change: %s", item.Name)
			}
			if err := write(filepath.Join(home, item.Name), item.Before); err != nil {
				return err
			}
		}
	}
	return os.Remove(journal)
}
