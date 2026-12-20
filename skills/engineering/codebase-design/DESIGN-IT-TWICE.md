# Design it twice

How to design a new module or interface, or change an existing one, by comparing real alternatives. Uses the vocabulary in [SKILL.md](SKILL.md). Your first idea is rarely the best.

## When alternatives matter

Use explicit comparison for cross-module contracts, new data ownership, dependencies, deployment boundaries, public APIs, and costly refactors. Trivial fixes need neither three designs nor ceremony.

## 1. Discover

1. Name the caller and the task: who invokes the module, the most frequent use case, and the exceptional cases that cannot be dropped.
2. Read the surrounding code and existing domain abstractions. Find a suitable owner; prefer deepening an existing module when it can absorb the decision without mixing in unrelated knowledge.
3. State the interface-level facts: input/output semantics, invariants, side effects, lifecycle, persistence, concurrency, errors, cancellation, authorization, performance constraints.
4. Classify dependencies (in-process, local-substitutable, owned remote, external); see [DEEPENING.md](DEEPENING.md).

Done when every setting, caller, and constraint the design must honour is listed.

## 2. Generate alternatives

Pick competing **architectural hypotheses**, not naming variants. Always include the current design as a baseline:

- **Keep/clarify:** retain structure; improve interface docs or discoverability.
- **Consolidate:** move shared knowledge behind an existing owning module; remove redundant calls.
- **Extract:** introduce a dedicated module for one repeated decision with a simpler interface.
- **Rethink semantics:** remove unnecessary state, ordering, or error cases by changing what an operation means, if compatible.
- **Ports/adapters:** isolate an external dependency or genuine variability; check that the seam pays for itself.

For each, write the **caller's contract first**: a small pseudo-API or language-native sketch with one normal and one failure-path usage, stating what callers may assume rather than implementation steps. Try to state the core behaviour in one short, precise paragraph; difficulty doing so is design friction. Probe each contract:

- Does normal use need a sequence of calls that one cohesive operation could own?
- Must callers know a storage format, normalization rule, retry count, or internal state transition they do not control?
- Does it return a representation that exposes internal mutable state?
- Are defaults safe and unsurprising? Are important failures visible?
- Could a different implementation slot in without caller changes? If not, is that variability needed at all?

For a high-stakes decision, parallel sub-agents can each take the same constraints with a different goal (smallest interface, easiest common case, minimal deployment coupling, ports and adapters) and return independent designs. A single agent can sketch the same alternatives in sequence.

## 3. Compare

| Dimension | Question |
|---|---|
| Interface burden | How many concepts, sequencing rules, exceptions, configuration knobs do callers need? |
| Locality | How many owners must coordinate a plausible feature or fix? |
| Leakage | Where does implementation knowledge cross module interfaces? |
| Cohesion | Are responsibilities grouped by decision ownership or by arbitrary step order? |
| Correctness | Which invariants become easier to state and enforce? |
| Testability | Can observable contracts be verified without duplicating the implementation? |
| Deployment | Do distributed ownership, consistency, and backward compatibility constrain the design? |
| Performance | What is known, assumed, or measured about relevant hot paths? |
| Reversibility | Can the choice be changed cheaply when needs evolve? |
| Cost | How much churn, dependency change, migration, and operational risk? |

Compare in prose. If priorities are unclear, explain the trade-off and the evidence that would decide it, rather than a weighted score.

## 4. Falsify and recommend

For the leading option, ask:

1. What concrete change becomes easier afterward?
2. Could 80% of that benefit come without restructuring (documentation, a test, naming, tooling)?
3. Where could it make life worse (more indirection, larger blast radius, weaker failure visibility)?
4. What would change the recommendation (no new callers expected, a measured regression, a hidden security boundary, an external compatibility contract)?

Recommend one option, hybrid if parts combine well, and be opinionated. Output:

- **Problem / context**: one paragraph.
- **Constraints**: essential invariants and compatibility.
- **Options**: interface and example calls; what each hides; where each fails.
- **Choice**: why it lowers total complexity; strongest counterargument.
- **Validation**: contract tests, integration and failure-path checks.

Write code only when the user asked for implementation.

## Decision note

```
Context: [why this decision is needed]
Constraints: [must stay true]
Options: [A/B including keep]
Decision: [choice and rationale]
Consequences: [benefits and costs]
Verification: [tests or measurable observations]
Revisit when: [trigger that would make this decision stale]
```

Create or modify official ADRs only with the user's authorization. Link existing ADRs and flag conflicts with them.
