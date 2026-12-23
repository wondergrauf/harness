# Harness

One small installer for shared AI coding agent instructions. Harness ships the rules inside a standalone Go executable. It runs on demand, with no background service or separate runtime.

## Get started

Download the file for your system from [Releases](https://github.com/wondergrauf/harness/releases). Choose `amd64` for Intel or AMD x64, or `arm64` for Apple Silicon and Windows or Linux on ARM.

| System | Download | Launch |
| --- | --- | --- |
| Windows | `harness-windows-<arch>.exe` | Double-click and follow the console prompts |
| macOS | `harness-darwin-<arch>` | Use Terminal |
| Linux | `harness-linux-<arch>` | Use a terminal |

On macOS or Linux, for example on Apple Silicon:

```sh
chmod +x harness-darwin-arm64
./harness-darwin-arm64
```

Check the download against `SHA256SUMS`. Builds are unsigned and OS security policies may restrict execution. Run as your normal user. Close active agent sessions before changing settings.

Select **Install**, enter agent numbers separated by spaces and confirm. Detection checks default configuration directories. You can also select agents before installing them. Harness does not change PATH.

## What gets installed

| Agent | User settings | Behavior |
| --- | --- | --- |
| Codex | `~/.codex/AGENTS.md` and `~/.codex/hooks.json` | SessionStart injects the rules. UserPromptSubmit recognizes explicit self-check commands. The instruction file provides a fallback. |
| Claude Code | `~/.claude/CLAUDE.md` | Native Markdown imports of the three rule files |
| Gemini CLI | `~/.gemini/GEMINI.md` | Native Markdown imports of the three rule files |

Only default configuration directories are supported. Claude Code and Gemini CLI integrations are experimental. External imports depend on client version, trust and workspace restrictions. Neither integration registers Codex hooks.

For Codex, review the two commands in **Settings → Hooks** or `/hooks` and approve trusted definitions yourself. Start a fresh chat and ask **Which rules are loaded?** Check for a complete SessionStart block and its revision. On startup, resume, fork, clear and compaction the loader reads the installed Markdown. A log entry in `~/.harness/events.log` records emission, not delivery. No prompt text is logged.

The [Codex hook output limit](https://developers.openai.com/codex/hooks/#large-hook-output) is set to 5,000 approximate tokens for SessionStart. The build tests reserve 20% of that limit for headroom, including the version and revision markers in the size check. A truncated preview can retain both revision markers while losing rules in the middle. If the latest block is missing or incomplete, the Codex instructions direct the agent to read all three local files in full.

Type `selfcheck`, `self-check`, `self check`, `check yourself`, `review yourself` or `review your compliance with the rules` on the first line. Optional details go below it. The Codex prompt hook returns additional instructions only on a match. Natural-language requests in any language rely on model interpretation.

## Command line

Substitute the downloaded filename for `harness`. The menu opens when no arguments are supplied.

```text
harness install --codex
harness install --claude --gemini
harness install --all
harness status
harness update
harness uninstall
harness version
harness license
```

**Update** by downloading a new binary and running its update command. It uses its own embedded files and does not fetch code. New skill files are added automatically. Retired files are restored to their pre-installation contents or removed if Harness created them. To change the agent selection, uninstall and reinstall. Downgrades are unsupported. On Windows run maintenance from the downloaded copy so the installed executable can be replaced.

**Status** checks managed files, marked instruction blocks and registered Harness hook groups. It cannot verify hook trust or model behavior. The installed executable and rules live under `~/.harness/`. Existing user instructions are retained. The installer merges standard JSON hook configurations, preserving unrelated entries. It recognizes the exact original pre-release PowerShell setup and replaces its two registrations instead of running duplicate hooks.

**Uninstall** restores the original managed files and removes files added by Harness. Empty directories, the inactive lock file and diagnostic logs may remain. Installation state includes local copies of original settings in `~/.harness/state.json`. Keep this file private. Changes to instructions outside the Harness markers and unrelated JSON hook groups are preserved. Formatting of JSON may change. Edits to managed blocks, hook groups or owned files stop maintenance. Back up your work and reconcile these edits before retrying.

If interrupted, rerun the same command from the downloaded binary. The system releases the installer lock on exit. Harness checks the private recovery file `~/.harness/pending.json` before making further changes. It restores incomplete writes, keeps completed operations and stops on conflicting edits. Do not delete the recovery file. Keep an independent backup. Automatic recovery requires a journal created by this version or later.

## Codebase Review

Install or update to add [codebase-review](skills/codebase-review/SKILL.md) to each selected agent's personal skills directory. The binary includes all five checklists. Codex also receives UI metadata. Start a fresh session after installation. Try `$codebase-review` in Codex or ask for a review in natural language. Automatic selection depends on the client and model.

| Request | Scope |
| --- | --- |
| Review this project | Engineering and practical checks |
| Quickly review these changes | Changes and their immediate effects |
| Run a full review | Strategy, engineering, practical checks and unused elements |
| Find unused assets | One requested stage |

Version control is optional. For a quick review supply identifiable changes, such as a patch or two snapshots. The skill instructs the agent to leave the project unchanged. Review generated commands before granting additional access.

Updating from v0.1.0 adds the skill. Matching pre-existing files are backed up and restored on uninstall. Conflicting files stop installation before managed files are changed. Use the latest installer for maintenance.

## Domain Model Review

[Domain Model Review](skills/domain-model-review/SKILL.md) checks whether the proposed concepts, rules and division of responsibilities can support the intended behavior. It works from a brief or project documentation before any code exists. Use `$domain-model-review` in Codex or ask in natural language.

| Request | Scope |
| --- | --- |
| Can our model express the whole product concept? | Full review of capabilities and interactions |
| Does cancellation need a special case here? | Focused review of a rule and its dependencies |
| What would break if we merged these two concepts? | Comparison against the current model |

The review identifies decisions needed now, viable exceptions and risks that can wait. It leaves the project unchanged. For full reviews, an agent that helped design or approve the model requests one independent reviewer when authorized and available. Otherwise the agent normally reviews directly. For implementation quality or runtime behavior, use Codebase Review.

## Agent Diagnostics

[Agent Diagnostics](skills/agent-diagnostics/SKILL.md) reviews past work, including decisions the user never challenged. Use `selfcheck` to correct work in progress. For a retrospective, try `$agent-diagnostics` in Codex or ask in natural language.

| Request | Scope |
| --- | --- |
| Diagnose how the agent handled this conversation | Full review of the conversation so far |
| Investigate why the agent stopped after the first test | Focused review of the incident and its consequences |
| Compare the agent's performance in these two transcripts | Comparison of similar decisions and outcomes |

The skill requests one independent reviewer when supported and authorized. If independence is unavailable, it discloses the limitation and reviews locally unless independence was required. Supply a transcript if the client cannot access the requested history. The review stays read-only and reports in chat by default. It requires no additional hook.

## Rules and development

- [General](rules/general.md) governs authority, uncertainty, context and self-review.
- [Executor](rules/executor.md) covers planning, execution, blockers and verification.
- [Advisor](rules/advisor.md) covers analysis, recommendations and handoff.

Review the rules before installing. They include project documentation conventions and separate advisory and execution roles. Instructions guide behavior without guaranteeing compliance.

Build from the repository root with Go 1.24 or later:

```sh
go test ./...
go vet ./...
go build -o harness .
```

[GitHub Actions](https://github.com/wondergrauf/harness/actions) tests on Windows, Linux and macOS and builds six binaries. Push a release tag in `vMAJOR.MINOR.PATCH` format to publish the binaries and checksums to GitHub Releases. Ordinary pushes to main produce CI artifacts only.

[MIT license](LICENSE)
