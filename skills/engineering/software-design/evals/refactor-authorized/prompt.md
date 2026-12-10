---
tags: [skill-creator]
max_turns: 40
timeout_seconds: 900
allowed_tools: [Read, Glob, Grep, Skill, Write, Edit, Bash]
---

The retry logic in syncer is copy-pasted across client, uploader and webhook. Please consolidate it. Go ahead and make the changes, and keep the tests passing.

Input files: syncer/
