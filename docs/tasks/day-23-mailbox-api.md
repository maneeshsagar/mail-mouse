# Day 23 — Mailbox REST API

## Goal
Serve authorized mailbox views.

## Prerequisites
Day 22 accepted or its unresolved prerequisites explicitly documented.

## Study and manual experiment
Read the relevant standards before coding: 5322; 9051. Explain the mechanism out loud and sketch one success path and one failure path. Use only local fixtures unless a live test is separately approved.
- [RFC 5322](https://www.rfc-editor.org/rfc/rfc5322)
- [RFC 9051](https://www.rfc-editor.org/rfc/rfc9051)

## Implementation requirements
Implement sessions or tokens, message list/detail, flags, search, drafts and trash endpoints; restrict attachments and raw access; use safe pagination and response errors.

## Acceptance criteria
- [ ] Owner-only access across all paths.
- [ ] CSRF controls for cookie auth.
- [ ] pagination stable.
- [ ] errors avoid raw data leakage.

## Verification
httptest for cross-user access, invalid tokens, oversized queries, CSRF.
Run applicable checks from ../TESTING.md; record actual evidence in ../EXPERIMENTS.md. Confirm no unintended external actions or sensitive data.

## Learning assessment
Why must object IDs not imply authorization? Answer without reading the implementation. Explain one failure scenario and how the tests demonstrate it.

## Handoff
Update ../PROGRESS.md and ../LEARNING.md; document actual decisions in ../DECISIONS.md. Report completed vs blocked criteria and stop for owner review. Do not advance automatically.
