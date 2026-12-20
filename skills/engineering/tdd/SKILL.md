---
name: tdd
description: Test-driven development in vertical red-green-refactor slices. Use when building features or fixing bugs test-first, or when the user mentions red-green-refactor or integration tests.
---

# Test-Driven Development

TDD here is a loop of vertical slices: one behavior goes **red**, then **green**, then gets refactored, before the next behavior starts. This skill carries the rules that make each slice produce a test worth keeping. Consult it before the first slice and on every slice after.

Read `GLOSSARY.md` and any ADRs in the area you touch, if they exist, so test names use the project's domain language.

## 1. Settle the seams

A **seam** is the boundary a test observes behavior through. Settle the seams before the first test, from the first source that has them:

1. **A spec or plan.** Its agreed seams, test names, and proofs bind: use them as written and ask nothing. When an agreed seam cannot reach the behavior, report that as a deviation from the plan or spec rather than quietly testing somewhere else.
2. **The obvious existing seam.** The module's public interface where behavior is observable. Prefer the level its neighboring tests already exercise. Follow that precedent without asking: same test file layout, same fixtures, same level (unit, integration, e2e).
3. **A question to the user** (or the agent that dispatched you). Only when the choice is meaningful: several plausible seams that differ in what they catch or cost, or the behavior needs a new interface to be testable at all. Propose the seams in one message, each with one line on what it catches and what it misses.

Prefer the highest seam that exercises the behavior, and as few seams as possible.

When the shape of the interface is itself in question (how deep the module is, where the seam belongs, what it should expose), consult `codebase-design` for the vocabulary and trade-offs.

Done when: every behavior in scope has a seam from one of the three sources, and for every inferred seam you can name the observable result it exposes.

## 2. Run the loop

One slice per behavior, in the order that teaches you most first. For a bug fix, the first slice is the bug reproduced at the seam.

1. **Red.** Write one test for the next behavior. Run it and watch it fail on its assertion, for the reason you expect. A failure from a missing import, a typo, or a broken fixture is not yet red: fix that and run again.
2. **Green.** Write the least code that makes the test pass, with nothing anticipating later tests. Run the test and the suite around it until all pass.
3. **Refactor.** With everything green, clean up the code and tests this slice touched: remove duplication it introduced, sharpen names, deepen the module if the slice exposed a shallow one. Run the tests after each change; they stay green throughout, and no test changes its assertions. Restructuring beyond what the slice touched is a finding to report, not part of the slice.

Each slice is a **tracer bullet**: let what it taught you choose and shape the next test.

Done when: every behavior in scope has a test you watched go red and then green, the refactor left the suite green, and the project's check command passes.

## What a good test is

A good test verifies behavior through a public interface and reads like a specification: "user can checkout with valid cart" names a capability and survives any refactor that keeps it. Public behavior is the default for every test.

A **focused internal test** is the exception worth keeping: it pins an invariant or an algorithm (a parser's edge cases, a scheduler's ordering, a data structure's balance) that the public seam reaches only slowly or reports too vaguely when it breaks. Assert the invariant's result, name the invariant in the test, and keep such tests few. A refactor may move or rewrite them; it should never need to change what they assert.

See [tests.md](tests.md) for examples and [mocking.md](mocking.md) for when to mock.

## Anti-patterns

- **Implementation-coupled**: mocks internal collaborators, asserts call counts or order, or verifies through a side channel (querying the database instead of using the interface). The tell: the test breaks on a refactor that kept behavior.
- **Tautological**: the expected value is computed the way the code computes it (`expect(add(a, b)).toBe(a + b)`), so the test passes by construction. Take expected values from an independent source: a known literal, a worked example, the spec.
- **Mock drift**: a boundary mock returns, raises, or writes what the real dependency never would. Take its behavior from a recorded response, the dependency's docs or types, or a contract test.
- **Horizontal slicing**: all tests first, then all implementation. Bulk tests verify _imagined_ behavior and commit to a test structure before the code has taught you anything. Work in vertical slices instead.
