---
name: domain-model-review
description: Review a domain model and functional decomposition against intended behavior, even before code exists. Use to assess whether concepts and systems can express the requirements, where special cases are needed, or what a proposed rule changes. Skip implementation reviews and requests only to name, explain or plan an audit.
---

# Domain Model Review

Judge whether the model can express the intended behavior, which responsibilities make it work and which decisions matter before the next milestone. Keep the review read-only. Report in chat by default. A request to discuss how to review a model does not authorize an audit.

## Select the scope

Follow the user's intent in any language. An explicit scope takes precedence.

| Mode | Coverage |
|---|---|
| Full (default) | Derive the required behavior and responsibilities from the requirements independently of the proposed system list. Map them to the model, then check for systems with no clear purpose. Cover cross-system behavior. Group equivalent cases and examine high-risk combinations in depth. |
| Focused | Review one concept, system, scenario or question. Follow dependencies only as far as needed to explain its behavior and effects. |
| Change | Compare the established and proposed rules on the same scenarios. Check intended changes, newly possible behavior and previously valid outcomes that must survive. Separate existing gaps from regressions. |

## Choose the reviewer

Perform the review yourself by default. For a Full review, if you helped design or approve the model, delegate the audit to one independent reviewer when authorized and available. An assigned reviewer always performs the audit directly. Respect explicit user instructions about delegation.

Give the reviewer this method, the scope, original sources and relevant decisions, including agreements missing from the documents. Preserve their status and omit your preliminary conclusions. Use a fresh context. If independent review is unavailable, disclose the limitation and proceed yourself unless independence is required.

## Establish the evidence

Check the supplied brief and relevant project sources for requirements, accepted decisions and examples. No code, version control or particular document layout is required. Distinguish intended behavior, proposed solutions, prototype choices and verified constraints. Flag conflicting sources.

If only part of the model is defined, review that part and identify the decisions needed to assess the rest. Never fill gaps silently or treat missing detail as a defect by itself. Without a baseline, assess the proposal on its own and leave regression claims open.

## Test the model

1. Derive expected outcomes and forbidden states from the requirements before tracing the design. Include important questions the user may have overlooked. Treat speculative cases as probes. Ask only for missing decisions that materially affect the verdict and continue unaffected checks.
2. Read the [review checklist](references/checks.md). Apply the relevant checks to the selected scope. Start with a required end-to-end scenario, then vary a condition likely to expose a flaw. Include interactions, exceptions and failure paths where material.
3. Trace the initial state, trigger, applicable rules, responsible systems, state changes and observable outcome. Try to produce a forbidden outcome through allowed actions. For an apparent gap, first attempt a valid composition of existing mechanisms. Identify any extra assumption or rule needed.
4. Distinguish conflicting requirements, an unspecified decision, a limitation of the model and a missing implementation. Explain which evidence could settle unresolved cases. A model trace cannot establish runtime performance.

## Assess exceptions

For each material exception, identify the general rule, the case that differs and the reason. Distinguish natural specialization, deliberate product policy, inadequate abstraction, misplaced responsibility and verified technical constraints. Allow mixed or unknown causes. Require evidence before attributing intent.

Compare keeping the exception, a local change and a broader revision where credible. Prefer the least disruptive option that preserves required behavior. Recommend generalization only when a shared rule and its practical benefit justify the extra complexity.

## Report and stop

Lead with what the model supports and the most consequential gap, if any. For each material finding, give a source, a concrete scenario, expected and derived outcomes, the responsible rule or gap, impact and the smallest useful decision or check. Distinguish demonstrated failures from risks and open questions.

Prioritize by impact, cost of delay and reversibility. Explain what to resolve now, what can wait and what would trigger reconsideration. Preserve sound choices. Report coverage, grouping and material unknowns. Never claim complete support from sampled examples.

Stop when the requested scope is accounted for, significant findings have survived attempts to disprove them and further checks are unlikely to change the decision. State any remaining limits. A review may recommend no changes.
