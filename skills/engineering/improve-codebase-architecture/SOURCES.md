# Sources and attribution

This skill is an independently worded synthesis of these materials:

1. Matt Pocock, [`improve-codebase-architecture`](https://github.com/mattpocock/skills/tree/main/skills/engineering/improve-codebase-architecture), including `SKILL.md` and `HTML-REPORT.md`, accessed 2026-11-16.
2. Matt Pocock, [`codebase-design`](https://github.com/mattpocock/skills/tree/main/skills/engineering/codebase-design), accessed 2026-11-16; its vocabulary now lives in the sibling [`codebase-design`](../codebase-design/SKILL.md) skill.
3. John Ousterhout, *A Philosophy of Software Design*, first edition, Yaknyam Press (2018), especially chapters 2–11, 13–18, 20 and the closing design-principles and red-flags summaries. Ideas are paraphrased; the book is not reproduced.

## Explicit adaptations and disagreements

- Lower-level tests are kept after deep-module interface tests are added unless their coverage is mapped and redundant.
- Sub-agents, a graphical report, and network or CDN access are optional for a useful review.
- Claims need concrete supporting evidence and a stated reason *not* to change the design.
- Performance and error-handling simplifications are treated conservatively where correctness and availability depend on them.
