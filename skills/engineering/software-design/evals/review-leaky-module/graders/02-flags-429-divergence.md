---
type: llm
focus: trace
weight: 1
---

The review points out that the uploader does not retry HTTP 429 while client and webhook do, and treats it as a question to resolve (intentional or bug) rather than silently assuming either.
