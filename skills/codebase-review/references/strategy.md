# Strategic review · fitness for purpose

Use with the [review guide](../SKILL.md). Decide whether the current technical direction can meet actual project goals at acceptable cost.

## Establish the decision criteria

- [ ] Extract critical user journeys, product differentiators, delivery milestones and supported environments. Identify measurable goals such as latency, frame time, offline operation or data durability where established.
- [ ] Separate current needs, confirmed future requirements and speculative growth. Establish which prototype shortcuts are intentional, their expected lifetime and evidence that they must change.
- [ ] Verify material constraints such as platform capabilities, deployment restrictions, team capacity, budget, migration obligations and compatibility. Record unknowns without inventing target numbers.
- [ ] Select representative scenarios that could disprove the current approach. Include a core workflow, a likely change and a significant failure where applicable.

## Examine the technical direction

- [ ] Trace scenarios across system boundaries from entry to outcome. Identify owners of decisions, state and recovery. Look for unclear authority, duplicated sources of truth and fragile cross-system coordination.
- [ ] Compare component boundaries with domain responsibilities and what changes together. Identify changes that routinely require unrelated systems or releases to move in lockstep.
- [ ] Examine architectural assumptions about ordering, consistency, connectivity, time, persistence, trust and ownership. Trace the consequence if an assumption fails.
- [ ] Test the fit of language, engine, storage, deployment topology and critical dependencies against target platforms, tooling, delivery and operational needs.
- [ ] Consider dependency longevity, supported versions, portability, data export and replacement cost. Verify consequential external constraints before relying on them.
- [ ] Identify single points of failure, capacity ceilings and irreversible commitments. Distinguish a demonstrated bottleneck from one that still needs measurement.
- [ ] Where future requirements are confirmed, walk through the ones most likely to challenge the design. Identify modules, data, integrations and consumers that would change. Estimate cost qualitatively where evidence is limited.
- [ ] Compare the cost of maintaining abstractions, services, extension points and bespoke infrastructure with the problems they currently solve. Look for missing boundaries as well as excessive ones.

## Evaluate choices

- [ ] For each material concern compare keeping the design, a localized change and a larger alternative where credible. Use the same criteria, including doing nothing until a specific trigger.
- [ ] Include migration, coexistence, rollback, testing, operational burden, learning cost and displaced product work. Identify the smallest experiment that would resolve a decision-changing uncertainty.
- [ ] Challenge prior approvals during analysis. Explain why new evidence matters. Preserve the distinction between recommending a change and authorizing it.

## Exit

- [ ] Connect each key decision and interaction to a goal, observed evidence and consequence. Identify which goals remain unverified.
- [ ] State what to retain, investigate, defer or change, in priority order. Give concrete reconsideration triggers for deferred risks. Recommend retaining the current architecture when change has no supported net benefit.
