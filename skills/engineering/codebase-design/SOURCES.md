# Sources and attribution

This skill is an independently worded synthesis of:

1. Matt Pocock, [`codebase-design`](https://github.com/mattpocock/skills/tree/main/skills/engineering/codebase-design), including `SKILL.md`, `DEEPENING.md`, and `DESIGN-IT-TWICE.md`, accessed 2026-11-16.
2. John Ousterhout, *A Philosophy of Software Design*, first edition, Yaknyam Press (2018), especially chapters 2–11, 13–18, and 20. Ideas are paraphrased; the book is not reproduced.

## Adaptations

- "One adapter means a hypothetical seam" is a warning, not a law.
- Internal tests that protect invariants, algorithms, failures, or performance stay after interface tests are added.
- The project's own domain terms take precedence over this vocabulary when naming concepts.
- Parallel sub-agents are optional for design-it-twice; one agent can sketch alternatives in sequence.
- Claims need concrete evidence and a stated reason not to change the design.
