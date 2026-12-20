---
name: improve-codebase-architecture
description: Audit a codebase's architecture and carry out structural refactors safely. Use for architecture reviews, finding refactoring opportunities, or planning or implementing an accepted structural change.
---

# Improve Codebase Architecture

Find where the design costs the most and fix it without breaking behaviour. Load the `codebase-design` skill first: its vocabulary, complexity symptoms, evidence rules, and design-it-twice process apply throughout.

## Operating contract

- Preserve behaviour, public compatibility, domain invariants, operational characteristics, and user constraints unless the user authorized a change. A review request is not permission to implement.
- Read architecture docs, `GLOSSARY.md`, ADRs, conventions, and tests first; respect their decisions unless new evidence justifies reopening one.
- Weigh correctness, security, observability, and performance risk alongside complexity reduction.
- Keep tests, public interfaces, ADRs, dependencies, and scope as they are unless the change is authorized; when it is, surface each consequence.

## Select the mode

Infer the mode from the request.

| Mode | Intent | Read next | Output |
|---|---|---|---|
| **Review** | Architecture health check, find refactors, codebase assessment | [references/review.md](references/review.md), [references/red-flags.md](references/red-flags.md) | Prioritized, cited findings; optional report |
| **Refactor** | Plan or implement an accepted structural change | [references/refactoring.md](references/refactoring.md) | Migration plan; verified edits if authorized |

Designing a new module or interface, with no audit or migration, belongs to `codebase-design`.

## Workflow

### 1. Scope

Identify the user's goal, the affected area, and **explicit non-goals**; if unspecified, choose the smallest useful scope and state it. Find entry points and representative callers; inspect the contract, call flow, state, data ownership, error paths, and tests. For broad audits, start with recently changed or frequently problematic areas.

Done when scope, non-goals, entry points, and the invariants and compatibility constraints in play are written down.

### 2. Diagnose

For each candidate, ask:

1. **Change amplification:** what must be edited for a plausible change? Is the same decision encoded elsewhere?
2. **Cognitive load:** what must a caller or maintainer remember to use or modify this safely?
3. **Unknown unknowns:** which dependencies, side effects, ordering rules, or invariants are invisible?
4. **Depth:** what does the interface make easy, and which decisions does it fail to hide?
5. **Ownership:** does one module own each nontrivial decision? Do layers add abstraction or only forward?

Use [references/red-flags.md](references/red-flags.md) for diagnostic tests and counterevidence. A red flag alone never justifies a refactor.

Done when every candidate carries a location, a cost mechanism, a change scenario, and a confidence level, or is dropped.

### 3. Compare alternatives

For each surviving candidate, compare keeping it as it is with at least one structurally different alternative, from the caller's side, using `codebase-design`'s design-it-twice process. Compare caller burden, decision locality, leakage, migration and testing risk, compatibility, and performance.

### 4. Rank

- **Strong**: observed friction, clear improvement, bounded risk and verification.
- **Worth exploring**: credible issue, but the trade-off, scale, or impact needs validation.
- **Speculative**: possible issue without adequate evidence; normally not recommended for implementation.
- **Keep**: the existing design is defensible, or change costs outweigh benefits.

Give each finding its strongest counterargument, the assumptions that could flip it, and how to verify success. Rank by expected benefit times likelihood of change, adjusted for risk and effort, in words rather than invented numbers.

### 5. Execute to the requested level

- **Review**: report findings, not rewrites. Default to Markdown; for an HTML report, read [references/reporting.md](references/reporting.md) and start from [templates/architecture-report.html](templates/architecture-report.html). Reports must be legible offline.
- **Refactor**: when implementation is authorized, follow [references/refactoring.md](references/refactoring.md): passing baseline first (or report why impossible), characterization tests, coherent incremental changes, checks run, diff inspected.

## Output

- **Review**: examined scope → prioritized findings with evidence and counterarguments → top next action, or no change → limitations. [examples/sample-review.md](examples/sample-review.md) shows appropriately qualified findings.
- **Refactor**: intended behaviour and invariants → chosen design and migration steps → changes and tests → verification results → remaining risks.

Keep responses concise; expand when complexity warrants. Separate observed facts from proposed changes.

## Provenance

Synthesized from Matt Pocock's `codebase-design` and `improve-codebase-architecture` skills and John Ousterhout's *A Philosophy of Software Design*, plus independently authored safety, evidence, and workflow guidance. See [SOURCES.md](SOURCES.md).
