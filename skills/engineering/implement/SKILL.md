---
name: implement
description: Execute a task from an implementation plan written by writing-plans. Use when the user points you at a plan file, or a task in one, to implement.
metadata:
  category: engineering
---

# Implement

Execute one task of a plan. The plan holds the decisions made in a conversation you never saw; you supply the code. Its Decisions, Constraints, Out of scope, and Interfaces bind you. Whatever they leave open (internals, helper names, test code) is yours to write in the codebase's idiom.

## 1. Pick the task

Read the whole plan, then the Decisions, Constraints, and Out of scope sections again before touching code.

Take the task you were given; otherwise the first unfinished task (resume at its first unchecked step) and whose `Blocked by` tasks are all done. If the requested task has an unfinished blocker, report it and stop. On resume, check that the outputs of completed steps still exist before relying on them.

Done when: you can name the task, its Files, the Acceptance lines it owns, and every blocker as done.

## 2. Build it

In parallel runs, send progress and deviations to the coordinator for a single plan update. Otherwise update the plan directly. Follow the task’s steps in order and tick each `- [ ]` as its result is checked. Run each `Run` step's command exactly as written, from the repository top. A step you cannot carry out stays unticked: append `Blocked: <reason>` to its line. Stop that task and report the blocker and any independent ready tasks. Do not skip ahead to green or switch tasks. On a successful retry, remove the blocker note.

For testable changes, use `tdd` one behavior at a time. Treat seams in the plan or spec as agreed. For `shown` and `manual` scenarios, follow the plan’s proof instead.

When the plan leaves the shape of a module open (where a seam belongs, how deep the module is, what its interface exposes), consult `codebase-design` for the vocabulary before choosing.

Match every Produces and Consumes signature exactly: other tasks and existing callers depend on them. Behind those contracts, choose freely.

## 3. Record deviations

Adapt within the agreed contracts. Record what changed and why in Deviations; preserve the original steps and spec. If a change would contradict a binding decision, constraint, scope limit, or shared contract, mark the step `Blocked`, record the alternatives under `needs decision`, and ask before proceeding with the affected work.

## 4. Verify and report

Run the task's verification command and the project's check command. Report what passed, what failed, and what was not run, and list every `needs decision` entry. For each Acceptance line the task owns, report its proof: the passing test, the artifact path, or `unverified` with the reason.

Leave every change unstaged and uncommitted unless the user has asked you to commit.

Name what comes next: the tasks this one unblocked, or, once every task is done, `vet` in a fresh context (`@reviewer` in pi) against the Source spec and the plan's Deviations section.

Only count a task as done when every step is checked, required verification passed, and all `test` and `shown` proofs are present. Otherwise report it as incomplete and keep dependent tasks blocked. Leave `manual` checks to the user.
