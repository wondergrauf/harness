package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
)

const begin = "<!-- Harness:begin -->"
const end = "<!-- Harness:end -->"
const pre030Fallback = `If a complete Harness SessionStart developer block with matching BEGIN and END revisions is present, use the latest complete block. Otherwise read ~/.harness/rules/general.md, executor.md and advisor.md in that directory before proceeding. Use all three as global instructions. Report fallback only after reading all three.`

var conflict = errors.New("managed section missing, duplicated or changed; reconcile edits first")

func normalize(data []byte) []byte { return bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n")) }

func legacyInstall(m manifest) bool {
	return digest(m.Entries[config].Original.Data) == "ed7a3ae83a781662aa1353381d56eb7919e987d184d5f55498a20a7a5ad199e8" && digest(m.Entries[docs["codex"]].Original.Data) == "10a3f69333b270dfa92569e80c92f449692f81e1536ae0912277f704d3cebf24"
}

func instructionBlock(name string) []byte {
	return blockWithFallback(name, fallback)
}

func blockWithFallback(name, codexFallback string) []byte {
	body := intro + "\n" + diagnostics + "\n"
	if name == docs["codex"] {
		body += codexFallback
	} else {
		for _, file := range files {
			body += "\n@../.harness/rules/" + file + "\n"
		}
	}
	return []byte(begin + "\n" + body + "\n" + end)
}

func planShared(name, bin string, rec record, file snapshot, legacy bool, op string) (snapshot, record, error) {
	legacy = legacy && (name == config || name == docs["codex"])
	var desired []byte
	var err error
	if name == config {
		desired, err = installHooks(nil, bin, false)
		if err != nil {
			return snapshot{}, rec, err
		}
	} else {
		desired = instructionBlock(name)
	}
	if rec.Installed == "" {
		result := snapshot{Mode: 0600, Exists: true}
		if file.Exists {
			result.Mode = file.Mode
		}
		if name == config {
			result.Data, err = installHooks(file.Data, bin, legacy)
		} else {
			if bytes.Contains(file.Data, []byte(begin)) || bytes.Contains(file.Data, []byte(end)) {
				return snapshot{}, rec, conflict
			}
			prefix := string(file.Data)
			if legacy {
				prefix = ""
			}
			result.Data = []byte(prefix + "\n\n" + string(desired) + "\n")
		}
		rec.Managed = desired
		return result, rec, err
	}
	// Before v0.3 the manifest did not store the managed text. Reconstruct
	// those exact definitions so upgrades can still detect user edits.
	previous := rec.Managed
	if len(previous) == 0 {
		previous = desired
		if name == docs["codex"] {
			previous = blockWithFallback(name, pre030Fallback)
		}
	}
	if digest(file.Data) != rec.Installed {
		rec.External = true
	}
	if !rec.External && op == "uninstall" {
		return rec.Original, rec, nil
	}
	result := file
	if name == config {
		if op == "status" && !bytes.Equal(previous, desired) {
			return snapshot{}, rec, errors.New("hook commands do not match this home directory; run update")
		}
		result.Data, err = mergeHooks(file.Data, previous, desired, rec.Original.Data, legacy, op == "uninstall")
	} else {
		start := bytes.Index(file.Data, []byte(begin))
		stop := bytes.Index(file.Data, []byte(end)) + len(end)
		if start < 0 || stop < start || bytes.Count(file.Data, []byte(begin)) != 1 || bytes.Count(file.Data, []byte(end)) != 1 || !bytes.Equal(normalize(file.Data[start:stop]), previous) {
			return snapshot{}, rec, conflict
		}
		replacement := desired
		if op == "uninstall" {
			newlineStyle := []byte("\n")
			if bytes.HasPrefix(file.Data[stop:], []byte("\r\n")) {
				newlineStyle = []byte("\r\n")
			}
			// Remove only the two leading and one trailing line breaks
			// inserted with the block. Preserve surrounding user whitespace.
			for _, newline := range []string{"\r\n", "\n"} {
				if bytes.HasSuffix(file.Data[:start], []byte(newline+newline)) {
					start -= 2 * len(newline)
					break
				}
			}
			if bytes.HasPrefix(file.Data[stop:], []byte("\r\n")) {
				stop += 2
			} else if bytes.HasPrefix(file.Data[stop:], []byte("\n")) {
				stop++
			}
			replacement = nil
			if legacy {
				replacement = rec.Original.Data
			}
			result.Data = joinLines(joinLines(file.Data[:start], replacement, newlineStyle), file.Data[stop:], newlineStyle)
			return result, rec, nil
		} else if bytes.Contains(file.Data[start:stop], []byte("\r\n")) {
			replacement = bytes.ReplaceAll(desired, []byte("\n"), []byte("\r\n"))
		}
		result.Data = bytes.Join([][]byte{file.Data[:start], replacement, file.Data[stop:]}, nil)
	}
	rec.Managed = desired
	return result, rec, err
}

func joinLines(left, right, nl []byte) []byte {
	sep := nl
	if len(left) == 0 || len(right) == 0 || left[len(left)-1] == '\n' || right[0] == '\n' || right[0] == '\r' {
		sep = nil
	}
	return bytes.Join([][]byte{left, right}, sep)
}

// Validate keys before decoding into maps, which would discard duplicate values.
func checkKeys(dec *json.Decoder) error {
	token, err := dec.Token()
	if err != nil {
		return err
	}
	if token != json.Delim('{') && token != json.Delim('[') {
		return nil
	}
	seen := map[string]bool{}
	for dec.More() {
		if token == json.Delim('{') {
			key, err := dec.Token()
			if err != nil {
				return err
			}
			name := key.(string)
			if seen[name] {
				return fmt.Errorf("duplicate JSON key %q in hooks.json", name)
			}
			seen[name] = true
		}
		if err := checkKeys(dec); err != nil {
			return err
		}
	}
	_, err = dec.Token()
	return err
}
func decodeHooks(data []byte) (map[string]any, error) {
	if !json.Valid(data) {
		return nil, errors.New("invalid hooks.json")
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	if err := checkKeys(dec); err != nil {
		return nil, err
	}
	dec = json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	var root map[string]any
	if dec.Decode(&root) != nil || root == nil {
		return nil, errors.New("expected a JSON object in hooks.json")
	}
	return root, nil
}

func parseHooks(data []byte) (map[string]any, map[string]any, error) {
	root, err := decodeHooks(data)
	if err != nil {
		return nil, nil, err
	}
	hooks, ok := root["hooks"].(map[string]any)
	if !ok {
		return nil, nil, conflict
	}
	return root, hooks, nil
}

// Match complete groups by content, independently of order and whitespace.
func mergeHooks(data, previous, desired, original []byte, legacy, remove bool) ([]byte, error) {
	root, hooks, err := parseHooks(data)
	if err != nil {
		return nil, err
	}
	_, old, err := parseHooks(previous)
	if err != nil {
		return nil, err
	}
	_, updated, err := parseHooks(desired)
	if err != nil {
		return nil, err
	}
	var restore map[string]any
	if remove && legacy {
		_, restore, err = parseHooks(original)
		if err != nil {
			return nil, err
		}
	}
	for _, event := range []string{"SessionStart", "UserPromptSubmit"} {
		expected, _ := old[event].([]any)
		groups, _ := hooks[event].([]any)
		if len(expected) != 1 {
			return nil, conflict
		}
		match := -1
		for i, group := range groups {
			if reflect.DeepEqual(group, expected[0]) {
				if match >= 0 {
					return nil, conflict
				}
				match = i
			}
		}
		if match < 0 {
			return nil, conflict
		}
		if remove {
			prior, _ := restore[event].([]any)
			groups = append(append(groups[:match:match], prior...), groups[match+1:]...)
			if len(groups) == 0 {
				delete(hooks, event)
			} else {
				hooks[event] = groups
			}
		} else {
			groups[match] = updated[event].([]any)[0]
		}
	}
	if !remove && bytes.Equal(previous, desired) {
		return data, nil
	}
	return json.MarshalIndent(root, "", "  ")
}
