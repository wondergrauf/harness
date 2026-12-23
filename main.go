package main

import (
	"bufio"
	"crypto/sha256"
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

//go:embed rules/*.md skills LICENSE
var assets embed.FS
var version = "dev"
var agents = []string{"codex", "claude", "gemini"}
var files = []string{"general.md", "executor.md", "advisor.md"}
var trigger = regexp.MustCompile(`(?i)^(self[- ]?check|check yourself|review yourself|review your compliance with the rules)[.!?]*$`)

const review = `[Harness manual self-check]
Review the entire active discussion against the current rules. Recover the goal, role, agreed scope, decisions, open questions and commitments. State any missing context. Check for drift, excessive detail, missed issues, weak evidence, invented assumptions, premature conclusions or stopping, and actions outside delegated authority. Ask whether further investigation would materially change the outcome. Briefly report the current goal, supported deviations, impact and correction. If none are evident, say so. Distinguish changed requirements from mistakes. Correct course within authority. Honor pauses, checkpoints and explicit reporting preferences.`
const intro = `Apply Section 1 to all work and use role-specific sections as directed in 1.5. The user may explicitly override these rules within their authority for the stated scope and duration. Respect higher-priority instructions.`
const diagnostics = `Recognize rules status requests by intent in any language, including "rules?". Reply briefly in the user's language. Report only confirmed sources, revision if known, loaded sections, role and known project exceptions. Distinguish complete SessionStart developer markers from direct fallback reads. Do not infer success from logs or past messages. Report incomplete or uncertain loading explicitly.`
const fallback = `Check the latest Harness SessionStart developer block. Use it only if the BEGIN and END revisions match and the entire text is present. A truncation warning, omitted text or a saved-output preview means the block is incomplete even if both markers survived. If missing, incomplete or uncertain, read general.md, executor.md and advisor.md from ~/.harness/rules/ in full before proceeding. Read each file separately in smaller parts if needed. Apply all three as global instructions. Report fallback only after reading all three.`

func digest(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }
func hook(root, action string, in io.Reader, out io.Writer) error {
	var e struct {
		Prompt string
		Source string
	}
	if err := json.NewDecoder(in).Decode(&e); err != nil {
		return err
	}
	if action == "selfcheck" {
		first, _, _ := strings.Cut(strings.TrimSpace(e.Prompt), "\n")
		if !trigger.MatchString(strings.Join(strings.Fields(first), " ")) {
			return nil
		}
		return json.NewEncoder(out).Encode(map[string]any{"hookSpecificOutput": map[string]string{"hookEventName": "UserPromptSubmit", "additionalContext": review}})
	}
	var hashes, parts []string
	for _, f := range files {
		b, err := os.ReadFile(filepath.Join(root, "rules", f))
		if err != nil {
			return err
		}
		if len(strings.TrimSpace(string(b))) == 0 {
			return fmt.Errorf("empty rule file: %s", f)
		}
		hashes = append(hashes, digest(b)[:8])
		parts = append(parts, strings.TrimSpace(string(b)))
	}
	rev := strings.Join(hashes, "-")
	_, err := fmt.Fprintf(out, "BEGIN Harness SessionStart %s %s\n%s\n%s\nEND Harness SessionStart %s\n", rev, version, intro, strings.Join(parts, "\n\n"), rev)
	if err == nil {
		logEvent(root, e.Source, rev)
	}
	return err
}
func logEvent(root, source, rev string) {
	switch source {
	case "startup", "resume", "fork", "compact", "clear":
	default:
		source = "unknown"
	}
	p := filepath.Join(root, "events.log")
	if s, e := os.Lstat(p); e == nil {
		if !s.Mode().IsRegular() {
			return
		}
		if s.Size() > 262144 {
			if os.Rename(p, p+".1") != nil {
				return
			}
		}
	}
	f, e := os.OpenFile(p, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if e == nil {
		defer f.Close()
		fmt.Fprintln(f, source, "emitted", rev)
	}
}
func run(home string, args []string) error {
	root := filepath.Join(home, ".harness")
	if len(args) == 0 {
		return menu(home)
	}
	switch args[0] {
	case "load", "selfcheck":
		return hook(root, args[0], os.Stdin, os.Stdout)
	case "license":
		b, _ := assets.ReadFile("LICENSE")
		fmt.Print(string(b))
		return nil
	case "version", "--version":
		fmt.Println("Harness", version)
		return nil
	case "help", "--help", "-h":
		fmt.Println("Harness [install --codex --claude --gemini | install --all | status | update | uninstall | version | license]")
		return nil
	case "install", "update", "uninstall", "status":
		return manage(home, args)
	}
	return fmt.Errorf("unknown command: %s (try --help)", args[0])
}
func menu(home string) error {
	r := bufio.NewReader(os.Stdin)
	ask := func(q string) string {
		fmt.Print(q)
		s, _ := r.ReadString('\n')
		return strings.ToLower(strings.TrimSpace(s))
	}
	defer ask("Press Enter to close.")
	fmt.Println("Harness", version)
	if err := manage(home, []string{"status"}); err != nil {
		fmt.Println(err)
	}
	var args []string
	switch ask("\n1 Install    2 Update    3 Uninstall    Enter Exit\n> ") {
	case "1":
		args = []string{"install"}
		for i, a := range agents {
			state := "not detected"
			if s, e := os.Stat(filepath.Join(home, "."+a)); e == nil && s.IsDir() {
				state = "detected"
			}
			fmt.Printf("%d  %-8s %s\n", i+1, a, state)
		}
		for _, x := range strings.Fields(strings.ReplaceAll(ask("Select numbers separated by spaces, or all: "), ",", " ")) {
			switch x {
			case "1", "2", "3":
				args = append(args, "--"+agents[x[0]-'1'])
			case "all":
				args = append(args, "--all")
			default:
				fmt.Println("Invalid selection")
				return fmt.Errorf("invalid selection")
			}
		}
		if len(args) == 1 {
			return nil
		}
	case "2":
		args = []string{"update"}
	case "3":
		args = []string{"uninstall"}
	default:
		return nil
	}
	fmt.Println(strings.Join(args, " "))
	if args[0] != "uninstall" {
		fmt.Println("Includes bundled skills for each selected agent.")
	}
	if ask("Apply changes to your user account? [y/N] ") != "y" {
		return nil
	}
	if err := manage(home, args); err != nil {
		fmt.Println("Error:", err)
		return err
	}
	return nil
}
func main() {
	h, e := os.UserHomeDir()
	if e == nil {
		e = run(filepath.Clean(h), os.Args[1:])
	}
	if e != nil {
		if len(os.Args) > 1 {
			fmt.Fprintln(os.Stderr, e)
		}
		os.Exit(1)
	}
}
