# Engineering review · internal quality

Use with the [review guide](../SKILL.md). Inspect system structure, then implementation details. Track structural risks separately from observed runtime failures.

## Boundaries and dependencies

- [ ] Map modules, packages, scenes or services to responsibilities. Look for unrelated reasons to change, excessive coordination and tiny wrappers that add no decision or isolation.
- [ ] Trace dependency direction and cycles, including callbacks, event buses, global registries and initialization order. Check whether a local change propagates unexpectedly.
- [ ] Identify dependencies hidden behind static state, implicit lookups, environment reads or service locators. Check replaceability where testing or multiple implementations actually require it.
- [ ] Review public surface area, mutable references escaping owners and clients relying on representation details. Check whether invalid states can be constructed or invariants bypassed.
- [ ] Compare interface promises with implementations and callers. Check absence, default values, units, ownership, error semantics, cancellation and ordering. Inspect inconsistent behavior across implementations.

## State, data and control

- [ ] Identify who creates, mutates, caches and invalidates each important value. Trace duplicated derived state and how divergent values are reconciled.
- [ ] Follow conversions through storage, transport and presentation. Check repeated mappings, lost meaning, implicit units, encoding assumptions and inconsistent validation.
- [ ] Trace branching, early returns, deferred execution, event cascades and reentrancy. Identify hidden side effects in getters, constructors and apparently pure helpers.
- [ ] Pair allocation with release, subscription with unsubscription, startup with shutdown and task creation with cancellation. Check whether ownership survives partial initialization and repeated use.
- [ ] Inspect synchronization boundaries and shared mutable state. Check whether a reader can determine required thread, task, lock or update phase from the contract.
- [ ] Review how errors cross boundaries. Look for swallowed errors, lost context, repeated logging and unclear ownership of retries or recovery.

## Complexity and change cost

- [ ] Compare similar logic across components. Identify duplicated business rules, configuration defaults, schemas and parallel mechanisms that can diverge. Keep coincidentally similar or intentionally local code separate.
- [ ] Examine inheritance, generic layers, factories, adapters and extension points. Identify concrete clients and failure or change costs before recommending consolidation or removal.
- [ ] Look for deeply nested branches, long boolean chains, repeated condition sets, flag combinations, mixed abstraction levels and functions that switch responsibilities midway.
- [ ] Trace one representative change through affected code and tests. Identify scattered edits, circular dependencies, fragile conventions and unrelated changes required to keep it working.
- [ ] Check that configuration has an identifiable owner, documented precedence, validated combinations and consistent defaults. Distinguish domain constants from unexplained literals.
- [ ] Review library use for overlapping capabilities, leaking vendor details, inappropriate coupling, conflicting versions and costly custom replacements.

## Readability pass

Inspect representative implementation files in each significant area, including less prominent helpers. Run existing, low-cost language-aware checks across all in-scope first-party code when safe and available. Verify tool matches against actual usage. Mention important blind spots.

- [ ] Inspect identifiers of variables, parameters, fields, functions, types, files and public APIs. Flag single letters, cryptic abbreviations and vague names when meaning must be reconstructed from distant context. A short loop index or conventional coordinate can be clear.
- [ ] Compare names with behavior. Check misleading predicates, inverted booleans, inconsistent domain vocabulary, names hiding mutation, and indistinguishable source and destination values.
- [ ] Inspect shadowing, visually similar names, ambiguous pronouns, reused variables with changing meaning and parameters whose order is easy to reverse.
- [ ] Check unexplained numbers and strings, unit conversions, sentinel values, positional booleans, nested ternaries, double negatives and reliance on subtle precedence.
- [ ] Check formatting and file organization against established conventions. Use existing formatter or linter diagnostics in check-only mode. Avoid reporting personal preferences as defects.
- [ ] Compare comments, API documentation and examples with code. Inspect stale TODOs, commented-out implementations and workarounds whose rationale or removal condition is unclear.
- [ ] When an unclear name recurs, check whether a shared convention, generator or copied implementation explains the pattern. Recommend a fix at its source.

## Testability and development workflow

- [ ] Check isolation of time, randomness, I/O, network, persistent state and external processes. Identify work that requires unrealistic setup or leaks across tests.
- [ ] Inspect fixtures, doubles and helper layers for hidden assumptions, excessive coupling to implementation and drift from real contracts.
- [ ] Trace how a clean copy of the project becomes a build and test run. Check version declarations, lockfiles, generation steps, environment assumptions and consistency between local and CI commands.
- [ ] Inspect quality gates for silently ignored errors, disabled checks, accidental exclusions and unmaintained suppressions. Check that fixes belong in source or generators.

## Exit

- [ ] Account for significant boundaries, representative change paths and the readability pass. Name automated coverage separately from manually inspected files.
- [ ] Verify representative examples, check for recurring patterns and explain maintenance consequences. Separate defensible local trade-offs from actionable issues. Reserve exhaustive reachability analysis for the unused-elements stage.
