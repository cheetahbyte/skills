# cheetahbyte's skills

## Contained skills

### Collaboration

- [`ship`](skills/collaboration/ship/SKILL.md): commit, push, and open or update a PR. Conventional Commits messages and titles, plus PR bodies with concise summaries, visual explanations, concrete evidence, and risk and rollback assessments. The PR body is inspired by Matt Pocock's [`engineering/pr`](https://github.com/mattpocock/skills/blob/main/skills/engineering/pr/SKILL.md) skill.
- [`issue`](skills/collaboration/issue/SKILL.md): draft and file bug reports, feature requests, and proposals. Uses the repository's issue templates when they exist and falls back to its own, checks for duplicates first, and files only when asked.

### Design

- [`tonal-surface-ui`](skills/design/tonal-surface-ui/SKILL.md): design philosophy and visual grammar for Tonal Surface Minimalism — paper-soft light and warm obsidian dark surfaces, ink-contrast hierarchy, hairline elevation, tactile controls, and fluid interruptible motion across websites, apps, and dashboards.

### Engineering

For planned features: `writing-specs` → fresh review → `writing-plans` → `implement` → `vet`. For a small fix, use `tdd` directly. No tracker setup is required.

- [`domain-modeling`](skills/engineering/domain-modeling/SKILL.md): resolve ambiguous terminology with concrete scenarios and maintain the glossary and ADRs.
- [`codebase-design`](skills/engineering/codebase-design/SKILL.md): design deep modules, place test seams, and compare interfaces from the caller’s perspective.
- [`improve-codebase-architecture`](skills/engineering/improve-codebase-architecture/SKILL.md): review an existing architecture, report evidence and trade-offs, or carry out an approved refactor. Together with `codebase-design`, replaces `software-design`.
- [`tdd`](skills/engineering/tdd/SKILL.md): build one behavior at a time through red, green, and refactor. Reuse agreed test seams.
- [`implement`](skills/engineering/implement/SKILL.md): execute a ready plan task, verify its acceptance criteria, record deviations, and hand off to the next task or review.

- [`audit-test-effectiveness`](skills/engineering/test-effectiveness/SKILL.md): audit test suites for false confidence, verify findings with controlled mutations, and strengthen ineffective tests. Reports evidence, unaudited scope, production defects, and flaky tests; requires approval before deleting tests or changing production behavior.
- [`vet`](skills/engineering/vet/SKILL.md): read-only review of a change through three lenses: defects, spec conformance, and structure. Reports one line per finding with severity and proof, and hands behavior-preserving cleanup to `pare`. Combines ideas from [mattpocock/skills](https://github.com/mattpocock/skills), [juliusbrussee/caveman](https://github.com/juliusbrussee/caveman), [coderabbitai/skills](https://github.com/coderabbitai/skills), [cursor/plugins](https://github.com/cursor/plugins), and [google-gemini/gemini-cli](https://github.com/google-gemini/gemini-cli).
- [`pare`](skills/engineering/pare/SKILL.md): inspect and simplify code before making changes. Overlaps Claude Code's built-in `/simplify`, but proposes findings and waits for approval before editing, and refuses to change observable behavior. Manual invocation only. Largely inspired by Noah Dunnagan's [cafe/distill](https://github.com/noahdunnagan/cafe/tree/main/plugins/distill) plugin.
- [`writing-plans`](skills/engineering/writing-plans/SKILL.md): turn an agreed design into independently verifiable slices with explicit blockers, shared contracts, and acceptance evidence for a fresh agent. Inspired by [obra/superpowers](https://github.com/obra/superpowers).
- [`writing-specs`](skills/engineering/writing-specs/SKILL.md): turn the feature discussed in the conversation into a design spec saved in the repo, with every decision and its reason, rejected alternatives, prior art in the codebase, agreed testing seams, and open questions. Written for a fresh-context reviewer and for `writing-plans`. Manual invocation only. Inspired by Matt Pocock's [`engineering/to-spec`](https://github.com/mattpocock/skills/blob/main/skills/engineering/to-spec/SKILL.md) skill (MIT).
- [`diagnosing-bugs`](skills/engineering/diagnosing-bugs/SKILL.md): a diagnosis loop for hard bugs, failing CI, and performance regressions: build a tight feedback loop first, then reproduce, hypothesize, instrument, and fix. From [mattpocock/skills](https://github.com/mattpocock/skills) (MIT).
- [`research`](skills/engineering/research/SKILL.md): investigate a question against primary sources in a background agent and save the cited findings as Markdown. From [mattpocock/skills](https://github.com/mattpocock/skills) (MIT).
- [`techstack`](skills/engineering/techstack/SKILL.md): apply the canonical technology stack when starting a project or choosing frameworks, UI, data, authentication, hosting, testing, or other dependencies.

`domain-modeling` is copied from [mattpocock/skills](https://github.com/mattpocock/skills/tree/6634aff3416b6cd9cc6ac825ab68349096ff35eb/skills/engineering); `tdd` is adapted from that revision. The design and planning skills also draw on Matt’s architecture and ticket workflows. See the [upstream MIT license](LICENSE-mattpocock).

### Other

- [`writing-for-agents`](skills/other/writing-for-agents/SKILL.md): reference for writing skills, `AGENTS.md`, and `CLAUDE.md`. From [mattpocock/skills](https://github.com/mattpocock/skills) (MIT).
- [`terse`](skills/other/terse/SKILL.md): direct, concise user-facing replies: answer first, and remove filler, flattery, repetition, and unnecessary formatting without losing needed detail. Not invocable by the user or the model; load it with a session-start hook.
