# Unused elements · reachability and purpose

Use with the [review guide](../SKILL.md). Determine whether an element has a meaningful consumer in any supported context. Do not remove anything.

## Define the search boundary

- [ ] Inventory runtime targets, supported platforms, build variants, optional features, tooling, tests, distribution and documented external consumers. Record unavailable repositories, packages, content catalogs and generated data.
- [ ] Identify roots such as executables, exported APIs, framework callbacks, registered routes, startup scenes, scheduled jobs, editor tools, migrations, test discovery, build scripts and release pipelines.
- [ ] Distinguish authored inputs from generated outputs, vendored code and cached artifacts. Inspect manifests and generators before attributing an unused output to its source.
- [ ] Establish how references resolve by name, alias, ID, path, GUID, metadata, convention or runtime construction. Validate search methods against a known live example where possible.

## Inspect candidates by type

- [ ] **Code.** Check imports, modules, types, constructors, members, parameters, variables, assignments and return values. Distinguish an unread result from a call with required side effects.
- [ ] **Control flow.** Check unreachable branches, overwritten values, permanently fixed flags and obsolete fallbacks across supported configurations. Consider error paths and compatibility requirements.
- [ ] **Registrations.** Trace event publishers and subscribers, callbacks, interfaces, dependency injection, reflection, annotations, plugin discovery, native bindings and generated entry points.
- [ ] **Dependencies.** Compare manifests with direct, transitive, optional, development, build-time and runtime use. Inspect side-effect imports, tool plugins and platform selectors before flagging a package.
- [ ] **Configuration and data.** Trace defaults, environment mappings, remote overrides, schemas, serialized fields, migrations, templates and backward-compatible aliases. Check external readers and writers.
- [ ] **Localization.** Trace static keys, generated accessors, computed prefixes, plural and gender variants, fallback locales and content-defined references. Distinguish missing translations from unreachable keys.
- [ ] **Assets.** Check scenes, prefabs, textures, materials, shaders, audio, fonts, animations and resource bundles. Follow indirect metadata, serialized IDs, inherited references, naming conventions, runtime catalogs and mod content.
- [ ] **Development and delivery.** Inspect test fixtures, samples, debug utilities, one-off migrations, maintenance scripts, CI jobs, packaging rules, installers and shipped resources. Identify uses outside normal runtime.
- [ ] **Legacy mechanisms.** Check alternative implementations, transitional adapters, feature toggles and compatibility paths against current supported versions and documented retirement conditions.

## Validate reachability

- [ ] Traverse from actual roots. Look for isolated groups or cycles whose only references come from each other. Verify whether any reachable consumer enters the group, including through indirect references.
- [ ] Inspect dynamic patterns and the set of possible values. Search content and metadata as well as source. Name unresolved resolution mechanisms and unavailable evidence.
- [ ] Distinguish references from comments, documentation, tests, registration, packaging and actual invocation. Bundling proves distribution. A passing run without a hit proves only absence in that run.
- [ ] Cross-check high-impact candidates with a second applicable method such as compiler diagnostics, a dependency graph, engine tooling or existing usage traces. Investigate disagreements.
- [ ] Document current usage separately from intent to retain. Label test-only, editor-only, platform-specific and compatibility uses explicitly. Treat a supported public contract as an obligation even when local callers are absent.

## Classify and finish

| Status | Required evidence |
| --- | --- |
| Confirmed unused within scope | All applicable roots, variants and resolution mechanisms are accounted for. No reachable use remains. State the boundary. |
| Probably unused | Positive evidence supports disuse, such as a retired registration plus an empty reference search. Name residual uncertainty and the check that could resolve it. |
| Undetermined | Material evidence is missing or conflicting. A plausible dynamic or external consumer cannot be assessed. Avoid recommending deletion. |

- [ ] Exclude verified live elements from unused counts. Report unexpected use contexts separately when useful. Group related candidates and identify shared evidence.
- [ ] For each candidate or group give location, category, evidence, uncertainty, retention obligations, risk of removal and next verification step. Never equate unused with safe to remove.
- [ ] Account for applicable categories, supported variants and inaccessible areas. Report the limits of any sample. Avoid claiming a complete inventory of unused elements from a partial scan.
