---
name: codebase-design
description: Vocabulary and discipline for designing deep modules. Use when designing or changing a module's interface, deciding where a seam goes, weighing design alternatives, or when another skill needs the deep-module vocabulary.
---

# Codebase Design

Design for a **lower long-term cost of understanding and changing the system**: fewer facts a caller must know, fewer places a maintainer must edit. A larger implementation behind a smaller interface is often the simpler system. Applies at every scale, from a function to a distributed system.

## Vocabulary

Use these terms precisely in your analysis. For naming domain concepts, the project's own terms win: read `GLOSSARY.md`, ADRs, and the code, and keep their names rather than renaming anything to fit this vocabulary.

- **Module**: anything with an interface and an implementation, at any scale.
- **Interface**: everything a caller must know to use the module correctly: types, but also invariants, ordering, errors, ownership, configuration, and performance promises callers rely on. Wider than a language `interface` declaration.
- **Implementation**: the machinery hidden from callers.
- **Depth**: behaviour and decisions a caller can exercise per unit of interface they must learn. A module is **deep** when much sits behind a small interface, **shallow** when the interface is nearly as complex as the implementation. Not a ratio of lines.
- **Information hiding**: one design decision and its consequences kept in one well-chosen module.
- **Leakage**: several modules must know the same decision, including undocumented coordination.
- **Seam**: a place where behaviour can be altered without editing the code that consumes it; where an interface lives. Choosing the seam is its own decision.
- **Adapter**: a concrete implementation filling the slot at a seam.
- **Leverage**: what callers get from depth: one implementation pays back across every call site and test.
- **Locality**: what maintainers get from depth: change, bugs, knowledge, and verification concentrate in one place.

## Complexity

Judge a design by its effects, weighted by where people actually work:

- **Change amplification**: a simple change needs edits in many places because one decision is encoded in several.
- **Cognitive load**: a caller or maintainer must hold unrelated modules, implicit ordering, or hidden state in mind.
- **Unknown unknowns**: the relevant code or constraint is not discoverable from the obvious starting point. Usually the costliest of the three.

A rarely touched complex module with a stable small interface can cost less than a tiny orchestration function edited every week.

## Principles

- **Depth is a property of the interface.** A deep module may be built from small swappable parts internally; they stay out of its interface.
- **Hide what callers need not know** (storage formats, retry bookkeeping, normalization, policy mechanics), and **expose what they must know** (consistency, cancellation, security semantics, transaction boundaries, lifecycle ownership, actionable failures).
- **Deletion test**: imagine deleting the module. If its complexity vanishes, it was a pass-through; if it reappears across callers, it earns its keep. Pass-throughs that enforce security, auditing, caching, protocol translation, or dispatch earn their keep too.
- **Seams need something that varies.** A seam with one adapter is a warning sign, not a verdict: a vendor client, a clock, or a domain boundary can justify one. Production plus a realistic test adapter is evidence of a real seam.
- **Simplify semantics, keep failures.** Prefer operations with well-defined behaviour over needless error paths, but never discard failure information that a caller or operator must act on.
- **Keep is a valid outcome.** Build only the generality current use supports; leave interfaces, adapters, and frameworks for hypothetical demand unbuilt.

More lenses (levels of abstraction, cohesion, error semantics, performance) are in [PRINCIPLES.md](PRINCIPLES.md). When writing interface docs or naming, read [DOCUMENTATION.md](DOCUMENTATION.md).

## Evidence

Treat every pattern as a **hypothesis** until code, callers, tests, history, or repeated friction support it. A design claim needs:

- the location (paths, symbols),
- the cost mechanism (which decision leaks, which edit multiplies),
- a plausible change scenario grounded in real usage or requirements,
- the strongest counterargument for the current design.

Label observation, inference, and recommendation separately. Report measurements and statistics only when you ran or read them.

## Design it twice

For a decision that is costly to reverse (a cross-module contract, data ownership, a new dependency, a public API), compare the current design, or keeping things as they are, against at least one **structurally different** alternative, each sketched from the **caller's side** before its implementation. Trivial local code needs no ceremony. The process, comparison dimensions, and decision note are in [DESIGN-IT-TWICE.md](DESIGN-IT-TWICE.md).

## Tests

The interface is the primary test surface: contract tests assert observable outcomes and survive internal refactors. **Internal tests are welcome** where they protect an invariant, a hard algorithm, a failure mode, or performance that contract tests cannot pin down efficiently; remove one only after mapping what it covers. Choosing seams by dependency category, and testing while deepening a module, are in [DEEPENING.md](DEEPENING.md).

## Related

For an architecture audit, or to plan or carry out a structural refactor, use the `improve-codebase-architecture` skill, which builds on this one.
