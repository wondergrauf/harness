---
name: codebase-review
description: Review a codebase, subsystem or set of changes and prioritize actionable findings. Use for code reviews, architecture assessments, engineering quality, runtime correctness or unused code and asset audits, with or without version control. Skip routine implementation and debugging unless a review is requested.
---

# Codebase review

Choose the mode by intent in the user's language. Use Basic for an unqualified review. Use Quick for an explicit quick pass over changes, Full for an explicit comprehensive review, or Focused when the user requests one specific stage. A path or file list alone narrows the target without changing the mode.

Read only the selected checklists, in order, as each stage begins. Report findings and meaningful gaps without transcribing the checklist.

| Mode | Read in order | Coverage |
| --- | --- | --- |
| Quick, explicit | [Changes](references/quick.md) | An identified set of changes and its immediate effects |
| Basic, default | [Engineering](references/engineering.md) → [Practical](references/practical.md) | Current structure and behavior |
| Full, explicit | [Strategy](references/strategy.md) → [Engineering](references/engineering.md) → [Practical](references/practical.md) → [Unused elements](references/unused.md) | All four stages |
| Focused, explicit | Any one of the four stages above | Selected stage only |

An explicit scope limits the review. Inspect outside callers and dependencies only as needed to assess the target. In Quick, apply this guide only to the changes and their immediate effects.

## Establish evidence

- Identify the review target independently of version control. It may be the current project, a saved version, selected files or specified changes. Only Quick requires evidence of what changed. For other modes, proceed without history and limit historical claims to available evidence.
- Establish relevant platforms, configurations, development stage and goals. Distinguish requirements, approved choices, prototype shortcuts and observed behavior. Resolve material gaps before dependent conclusions.
- For every mode except Quick, inventory the whole in-scope tree by subsystem, entry point, artifact type and ownership. Account for generated, vendored, binary and unavailable content. Inspect generators and integration boundaries where line review adds little.
- Choose manual review depth by risk, considering impact, churn, uncertainty and reversal costs. Cover significant areas through representative paths. An inventory does not imply line-by-line inspection.
- Add checks specific to the language, framework, engine and deployment model. Verify uncertain conventions against version-matched documentation. Reuse earlier evidence across stages when it answers the same question.
- When an earlier report is available, recheck relevant conclusions against current evidence and mention material changes. In Quick, revisit only findings affected by the changes.

## Conduct

- Before running checks, verify that the inputs match the target, including relevant local edits, dependencies, configuration and built artifacts. Use a snapshot, file comparison or other evidence appropriate to the risk. If the project changes during review, recheck affected conclusions. Attribute results only to the state actually tested. If a match cannot be established, leave the target behavior unverified.
- Keep the project unchanged. Run proportionate, safe checks. Use disposable isolated copies for builds, generated files and temporary tests. Inspect unfamiliar scripts before running them. Avoid production services, external side effects and sensitive data. Record blocked checks and use alternatives.
- Trace findings to root causes and affected paths. Test competing explanations. Include minor actionable issues. Group repetitions with the same cause and remedy, listing all verified locations compactly. For long lists, attach the locations separately. Distinguish observed counts from project-wide totals.
- If a material issue falls outside scope, explain its potential impact and propose the appropriate follow-up. Complete the selected review without silently expanding it.

## Report and stop

- Lead with the conclusion, then findings by impact and the recommended order of fixes. Briefly describe actual coverage, sampling, automated checks, manual inspection and material gaps. Explain how gaps affect confidence. For substantial reviews outside Quick, save a separate English report outside project documentation with the target description, scope and reproducible checks.
- For each finding give location, evidence, trigger or context, consequence, known cause, proportionate action and how to verify it. Label hypotheses and explain what would resolve them.
- Rank impact and likelihood in context. Critical threatens project viability, severe loss or essential operation. High materially impairs use or development. Medium has meaningful local or cumulative cost. Low is a small actionable improvement. State confidence separately and use the specific evidence labels in the unused-elements stage.
- Apply the relevant checks in each selected stage. If an applicable check cannot be completed, state why and mark the affected coverage partial. Leave dependent conclusions open. Reconcile contradictions, merge duplicates and stop when further inspection is unlikely to change the advice. A clean result is valid within stated coverage.
