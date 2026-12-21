# Quick review · changes only

Use with the [review guide](../SKILL.md). Keep this pass independent of the four stage checklists.

## Identify the changes

- [ ] Honor the requested scope. Use a reliable comparison from any VCS, two snapshots, a supplied patch or changes explicitly identified by the user. For changes since a review, verify the earlier state including relevant local edits. File timestamps alone cannot establish the change set.
- [ ] Distinguish the requested final state from intermediate or separately prepared changes. For all local edits in Git, inspect staged changes, unstaged changes and relevant untracked files separately. For a staged-only review, use the index as the target. A clean net diff can hide a staged change reversed in the working copy. For a final-state-only review, flag such differences without expanding scope.
- [ ] If evidence is partial, review identifiable changes and name the gaps. If no changes can be identified, ask for a comparison or a description of the edits and offer a focused review of the current files instead. Stop as empty only after verifying all requested states.
- [ ] Scan available evidence for additions, deletions, renames and edits. Identify shared contracts, schemas, configuration, defaults, dependencies and generated artifacts that may be affected.

## Follow the effects

- [ ] Group repeated mechanical edits by transformation and inspect exceptions. Check the intended effect of each meaningful change. Compare behavior before and after where evidence permits. Check one ordinary path and the most consequential plausible failure or boundary per changed behavior.
- [ ] Trace altered inputs, outputs, side effects and errors to immediate consumers and tests. For widely shared changes, sample the highest-risk consumers. Check old data and clients when formats change.
- [ ] Check deleted or renamed symbols and assets for broken consumers, including indirect references. Avoid a repository-wide unused-element audit.
- [ ] Inspect changed branches for missing cases, ordering mistakes, stale state, cleanup failures, repeated work and unintended changes to access or data exposure.
- [ ] Flag unclear names, unexplained single letters, hidden units, misleading comments, magic values, duplicated decisions and unnecessary layers in changed code. Respect local idioms.
- [ ] Check whether relevant tests would fail on a regression. Run the smallest useful safe checks. Explain remaining uncertainty.

## Exit

- [ ] Account for each changed area and its immediate effects. Label defects as introduced or pre-existing only when supported. Otherwise state that their origin is unknown. State uninspected areas.
- [ ] If a shared change has effects that cannot be bounded cheaply, describe the risk and propose a focused stage or a full review. Finish the remaining quick checks. Mark partial coverage explicitly.
- [ ] Report scope, change source, findings, checks and gaps briefly. No full inventory, routine long report or automatic escalation.
