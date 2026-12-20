# More design lenses

Lenses beyond the core principles in [SKILL.md](SKILL.md). Each one finds and evaluates possible improvements; none is a rule to enforce regardless of context.

## Interface shape

- Make the common case easy and safe by default. Choose defaults instead of exposing options only because the implementer did not want to decide.
- A moderately general interface can be simpler than a cluster of task-specific operations, but build only the generality current use supports.

## Distinct levels of abstraction

- Each layer earns its existence by translating or encapsulating important details.
- Pass-through functions, duplicate contracts, and chained wrappers warrant investigation before deletion; see the exceptions in the deletion test.
- Structure modules by knowledge ownership rather than execution chronology when several stages need the same knowledge.
- Pull unavoidable complexity down into one suitable module rather than making every caller handle it.

## Cohesion: together or apart

Combine when modules share nontrivial knowledge, must change together, or a merged interface is materially simpler. Separate when independent decisions, lifecycles, change rates, ownership, or general-versus-specific policies justify it. Fragmentation and god modules are both failures.

Extract for cohesion, not to hit file or function length limits. A longer cohesive method can be clearer than several mutually dependent microfunctions; a large method mixing independent responsibilities merits splitting.

## Error semantics

Prefer operations with well-defined behavior over exceptional paths (an idempotent "ensure absent" rather than "delete only if present", when appropriate). Consolidate error translation in the module that owns it.

Keep auth failures, partial commits, data corruption, lost messages, and safety-critical conditions visible even when masking them would simplify callers. Retries need limits, idempotence analysis, cancellation, backoff, and observability.

## Performance

Prefer naturally efficient algorithms and data layouts where they stay simple. Measure before optimizing a claimed bottleneck: keep a baseline and a representative workload, and keep a complex optimization only when its measured benefit outweighs its cost.

## Continual improvement

Improve designs incrementally during feature work; leave unrelated cleanups that jeopardize delivery for their own change.
