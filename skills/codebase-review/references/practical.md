# Practical review · observed behavior

Use with the [review guide](../SKILL.md). Determine what works, where failures occur and which claims still require observation.

## Select scenarios and evidence

- [ ] Map critical operations to expected outcomes and observable invariants. Derive expectations from confirmed requirements and contracts. Flag ambiguities where different outcomes would change the verdict.
- [ ] Identify high-impact paths with no useful tests. For critical scenarios, run relevant tests or direct checks whenever safe, available and proportionate. If skipped, explain why and what remains unverified. Use static tracing, logs and measurements to supplement the evidence.
- [ ] Record the state tested, relevant versions, platform, configuration, commands, inputs, expected outcome and observations. Keep private data out of reports. Separate executed checks from inferred behavior.

## Functional behavior and recovery

- [ ] Follow normal journeys end to end. Compare returned values, persisted state, visible effects and notifications. Check actions that succeed only on the first attempt.
- [ ] Exercise applicable boundaries such as absent, empty, zero, negative, maximum, duplicate, malformed and out-of-order values. Check rounding, overflow, Unicode, locale, time zones and clock changes where meaningful.
- [ ] Compare cold start, warm state, restart, pause, resume, cancellation and repeated initialization. Inspect behavior after partially completed work.
- [ ] Review handling of unavailable dependencies, denied permissions, missing resources, timeouts and interrupted writes using safe fixtures. Check fallback behavior and whether failure is visible to the caller.
- [ ] Trace retries, duplicate delivery, replay and rollback. Check for duplicate effects, retry storms, lost updates and irreversible side effects before a reported failure.
- [ ] Verify save and reload, schema evolution, old inputs, unsupported versions and recovery from incomplete data on disposable samples. Check data preservation across upgrades.
- [ ] Check compatibility between integration versions and behavior on partial, stale or unexpected responses. Verify assumptions about ordering and optional fields.

## Timing, resources and load

- [ ] Trace concurrent access, cancellation races, lock ordering, reentrancy, late callbacks and work surviving its owner. Use deterministic scheduling or existing diagnostics where feasible.
- [ ] Repeat representative lifecycles and inspect retained objects, handles, connections, subscriptions, temporary files and queues. Distinguish bounded caches from unbounded growth.
- [ ] Identify hot paths and expected workloads. Inspect repeated I/O, allocation churn, redundant queries, blocking work and accidental quadratic growth. Measure before claiming an actual performance regression.
- [ ] Compare representative and peak scenarios within safe limits. Record relevant build mode, hardware, sample variation and baseline. Check tail latency, memory peaks, backpressure and recovery where applicable.
- [ ] For interactive systems check responsiveness, input handling, long frames and loading transitions. For games consider frame-rate dependence, scene reloads, asset lifetimes and save compatibility. Select comparable domain-specific checks for other systems.

## Data protection and operations

- [ ] Review existing safeguards and tests for permission boundaries, validation of external data, separation of user data and safe defaults. Check whether logs, errors, caches and shipped files expose sensitive information. Do not copy secrets into findings.
- [ ] Confirm failures can be diagnosed from available signals. Check context, severity, correlation, misleading success signals, excessive logging and actionable recovery messages.
- [ ] Verify configuration precedence and behavior when required settings are absent. Compare supported environments, file-system assumptions, path case, encodings and platform-specific features.
- [ ] Where applicable and safe, build in isolation and run the deliverable in its intended form, including a consuming application for libraries. Check assets, localization, migrations, runtime dependencies, permissions and differences between development and release builds. Distinguish tested platforms from inferred compatibility.

## Test quality and regressions

- [ ] Map tests to critical behavior, failure cases and prior incidents. Look for false passes, weak assertions, skipped suites, unstable timing, order dependence and mocks that bypass the behavior under review.
- [ ] Check that the selected commands discover and run the intended tests. Record failures, skips and environment limitations. Call a failure a regression only when evidence shows the same scenario previously worked under comparable conditions.
- [ ] Where justified, compare the same scenario on a known working version or use a temporary isolated negative control to show that a test detects the defect.

## Exit

- [ ] Account for critical journeys and relevant failure modes. Identify what was reproduced, inferred, contradicted or left untested.
- [ ] Give minimal safe reproduction steps or a verification plan for significant risks. Distinguish missing coverage from evidence of incorrect behavior. State any platform, load or configuration gaps that limit the verdict.
