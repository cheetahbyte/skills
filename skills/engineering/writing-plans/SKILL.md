---
name: writing-plans
description: Write an implementation plan that a fresh agent or a later session can execute without the current context. Use when the user explicitly asks for a plan, a handoff, or tasks for subagents and a spec or agreed design already exists. Not when the user says to skip planning.
metadata:
  category: engineering
---

# Writing Plans

The reader is a capable engineer with zero context: no chat history, no spec in their head, questionable taste. They write idiomatic code and tests once they know the behavior, the seam, and the contracts. What they cannot know is what was decided. A plan is the set of decisions the implementer cannot make alone, and nothing more. The `implement` skill executes it, one task at a time.

## 1. Draft first

Write the whole plan now, from what you already know, before any further research. Mark every fact you have not verified as `UNKNOWN: <question>` (a file path, a signature, a command, a library API). A draft with markers beats a perfect plan that never arrives.

Save it where the project keeps plans (look for an existing `docs/plans/` or similar); otherwise `docs/plans/YYYY-MM-DD-<feature>.md`. Get the date from `date +%F`. Tell the user the draft exists and how many markers it has.

Done when: the file exists with every section below filled or marked.

## 2. Resolve the markers

Take the markers one at a time. For each, run one targeted lookup (one `rg`, one file read, one `--help`), replace the marker with the verified fact and its source (`path:line`), and move on. Read a file whole when you need most of it; don't page through it in slices.

A marker that one lookup cannot settle is a question for the user, not a research project. Collect those and ask them together.

Done when: no `UNKNOWN` remains, and every name the plan uses either exists in the codebase (with its location) or is created by a task.

## 3. Self-review

Run this yourself, fix inline, and don't re-review:

1. **Coverage:** every requirement and every decision maps to a task, and every `test` or `shown` Acceptance line to the step that produces its proof.
2. **Slices:** each task delivers one behavior end to end and is verifiable on its own once its blockers are done. A task that builds one layer for a later task to use is a horizontal slice; merge it into the task whose behavior needs it.
3. **Graph:** every `Blocked by` entry names a task that produces something this task consumes, and only those. No cycles, and the tasks are listed in an order that respects the graph.
4. **Contracts:** names and signatures in each Consumes line match the Produces line of the task (or the existing code) they come from exactly.
5. **Step scan:** each step lets the implementer write exactly one reasonable thing. A line that decides nothing is a gap; test code, a function body, an internal helper, or a commit message the requirements don't fix is a transcript. Fix both.
6. **Proportion:** a plan longer than the code it describes has written the code instead. Replace code with behavior, test names, expected values, and contracts.

## 4. Hand off

Link the plan and ask the user to review it. Name the `manual` Acceptance lines: those stay with the user. Recommend how to run it with `implement`, reading the blocking graph: independent tasks with disjoint edits can go to separate fresh agents in parallel (one coordinator merges their progress into the plan); a chain goes to one implementer task by task, with a review between tasks. Give the reason in one sentence.

Name the review that follows implementation: `vet` in a fresh context (`@reviewer` in pi), against the spec this plan implements and the plan's Deviations section.

## Plan template

````markdown
# <Feature> implementation plan

> Execute with the `implement` skill: one task at a time, a task only once its blockers are done. Steps use `- [ ]`.

**Goal:** one sentence.
**Architecture:** two or three sentences.
**Source:** the spec, issue, or design doc this plan implements, if one exists.

## Decisions

Every choice settled in conversation, one line each, with the reason. The implementer never saw the conversation; this section is their only copy of it.

## Constraints

Project-wide rules every task inherits: version floors, dependency limits, naming and copy rules, the check command. Exact values, copied verbatim.

## Out of scope

What a reasonable implementer might add but must not.

## Acceptance

One line per scenario in the Source's Behavior section; without a spec, one per observable result the Goal implies. Each line: the scenario, its proof, and where the proof will be.

- `test`: the test name, its seam, and the task that writes it.
- `shown`: the artifact path under `docs/evidence/` and what it must show, for behavior no test reaches (rendered UI, a native window).
- `manual`: what the user looks at. It gets no step; the user checks it after implementation.

## Review focus

Up to five inputs or failure modes the requirements imply but no test exercises yet, most likely first, each with the behavior a user would expect. Add a test for each to the task that owns the code. Write "None found" when you checked and found none.

## Files

Every file created or modified, with its single responsibility. Follow the existing structure; don't restructure unasked.

## Tasks

Task 1 ← none · Task 2 ← 1 · Task 3 ← 1 · Task 4 ← 2, 3

### Task N: <deliverable>

**Delivers:** the behavior that works end to end once this task is done, and the Acceptance lines it proves.
**Blocked by:** Task M (what this task consumes from it), or "None".
**Files:** create `path`, modify `path`, test `path`.
**Interfaces:**
- Consumes: exact signatures from blocking tasks or existing code (`path:line`).
- Produces: exact signatures that later tasks or existing callers rely on.

- [ ] Test `<name>` at `<seam>`: the behavior it pins, with the exact values the requirements fix.
- [ ] Run `<command>`. Expected: fails on the new test.
- [ ] Make it pass: what must change, in behavior terms. One line on the approach only when a Decision fixes it; a code block only for exact copy, a schema, or an algorithm the requirements fix.
- [ ] Run `<command>`. Expected: passes.
- [ ] Capture <what> to `docs/evidence/<file>`. Expected: it shows <what the `shown` line requires>. One such step per `shown` line this task owns.

## Deviations

Filled in during implementation. The tasks above stay as written. One entry per change:

- Task N, step M · planned: … · did: … · why: …
- **needs decision** · Task N · conflicts with: <the Decisions, Constraints, or Out of scope line, or the Interfaces block> · proposed: … · alternative: … · why: …
````

## Tasks and steps

A task is a **vertical slice**: a narrow but complete path through every layer the behavior touches (schema, logic, API, UI, tests), with its own test cycle, small enough for one fresh context, and something a reviewer could reject on its own. Fold setup, configuration, migrations, and docs into the task whose behavior needs them. A prefactor that makes the later slices easy comes first, as its own task that blocks them and keeps behavior unchanged. If the project's instructions limit when tests are written, follow them and end the task on a verification command with its expected output instead.

The **blocking graph** is explicit: every task states its blockers, and the line under `## Tasks` summarizes the whole graph. A task is blocked only by tasks whose output it consumes; schedule overlapping edits serially even if the tasks are independent.

A **wide refactor** (one mechanical change, such as a rename or a retyped shared symbol, whose call sites fan across the codebase) cannot land as one green slice. Sequence it as **expand–contract**: an expand task adds the new form beside the old; migrate tasks move the call sites over in batches sized by blast radius, each blocked by the expand and each green because the old form still exists; a contract task, blocked by every migrate task, deletes the old form.

The plan fixes **shared contracts** exactly: every signature, schema, event, or type that crosses a task boundary or an existing caller appears in a Produces line and in each Consumes line that uses it. Everything behind a contract is the implementer's: internals, helper names, test code, and commit messages appear only when a Decision or Constraint fixes them.

A step is one action with a checkable result. A reference to another task points at its Interfaces block; never "similar to Task N". For `test` scenarios, repeat the test → red → implement → green steps per behavior at the agreed or existing seam. For work without an automated test, replace that cycle with the change and its applicable verification.

A `Run` step names one complete command line that works from the repository top as written, with any `cd dir &&` inside the code span, and that does not hide a failure: no `| tail`, no `; true`. The implementer runs it verbatim, so the harness can match the run to the step.

Lines that decide nothing don't belong in a plan: "TBD", "handle edge cases", "add appropriate validation", "write tests for the above", or a name no task defines and the codebase doesn't contain.
