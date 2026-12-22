# Domain model and functional decomposition checks

Use these questions to challenge the model. Report consequential findings without reproducing the checklist.

## Concepts and behavior

- [ ] **Meaning.** Do terms, identities and units mean the same thing wherever they cross a boundary? If two systems use different meanings, is the translation explicit?
- [ ] **Completeness.** For each required outcome, identify the trigger, available information and responsible system. Where an outcome is mandatory, what ensures it happens on time, even without further input? Can the model distinguish cases that must behave differently?
- [ ] **Consistency.** When several rules apply, can all obligations be met? Check priority, simultaneous changes and equality at thresholds where outcomes differ.
- [ ] **Invariants.** What must always hold, and what must hold only after an operation completes? Try to reach a prohibited state, including through repetition, interruption or conflicting actions. Identify where enforcement belongs.
- [ ] **Lifecycle.** Trace creation, updates, transfer, expiry, cancellation and removal as applicable. What happens to pending actions and references when a participant changes or disappears? Can the process get stuck?

## Composition and ownership

- [ ] **Composition.** Can existing mechanisms produce complex required behavior together? Vary order and repetition. At each handoff, check that the required information survives and is still valid when the next decision is made.
- [ ] **Side effects.** Can individually valid rules combine into an unintended result, such as a feedback loop, double application or bypass? Check whether the result conflicts with an established goal before calling it a defect.
- [ ] **Responsibility.** Who owns each decision, state change and recovery action? If only part of an operation succeeds, who detects the mismatch and restores a valid state? Check shared ownership, conflicts, circular dependencies and hidden coordination. Before proposing a new system, check whether an existing one can own the missing responsibility.
- [ ] **Exceptions.** Which cases need a separate rule or manual override? Check whether similar cases receive consistent treatment and whether an exception leaks into unrelated systems.

## Boundaries and cost

- [ ] **Applicability.** Which properties actually hold for every member of an abstraction? Find the first case where the common contract stops working. Could a specialized rule preserve the contract?
- [ ] **Redundancy.** Try removing or merging a concept or responsibility. Which behavior, distinction or useful boundary would be lost? Similar names or identical data alone do not justify merging.
- [ ] **Extensibility.** Walk through an agreed future change. Which rules, producers and consumers must change together? If no future change is established, label any stress test hypothetical and avoid designing for it.
- [ ] **Cost.** Compare alternatives in terms of authoring, reasoning, testing, maintenance and relevant operational costs such as computation or synchronization. Identify what needs measurement before drawing a technical conclusion.

## Example of a decisive check

A booking can be cancelled by the customer or the venue. Only venue cancellations require a refund. At settlement, the only available input is the status `Cancelled`. The two histories require different outcomes but supply identical information. No rule over that input alone can decide correctly. Check whether an existing event preserves the initiator or whether the refund decision can happen earlier. If that information is already available, the example no longer proves a model gap.
