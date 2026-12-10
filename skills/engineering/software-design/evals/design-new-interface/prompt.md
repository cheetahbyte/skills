---
tags: [skill-creator]
max_turns: 40
timeout_seconds: 900
allowed_tools: [Read, Glob, Grep, Skill, Write, Edit, Bash]
---

We keep sprinkling NOTES_* env vars all over the notes app. I want a proper config setup: a JSON config file, env vars, and command-line flags, where flags override env and env overrides the file. How should this be designed? Don't write the implementation yet.

Input files: notes/
