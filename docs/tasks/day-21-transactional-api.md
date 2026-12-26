# Day 21 — Transactional email API

## Goal
Expose safe developer-facing submission.

## Prerequisites
Day 20 accepted or its unresolved prerequisites explicitly documented.

## Study and manual experiment
Read the relevant standards before coding: 6409; 5322. Explain the mechanism out loud and sketch one success path and one failure path. Use only local fixtures unless a live test is separately approved.
- [RFC 6409](https://www.rfc-editor.org/rfc/rfc6409)
- [RFC 5322](https://www.rfc-editor.org/rfc/rfc5322)

## Implementation requirements
Implement local REST POST /v1/emails and GET status/events; secure API key hashes, ownership, sender and recipient checks, payload limits, idempotency scoped to key plus normalized content; queue asynchronously.

## Acceptance criteria
- [ ] POST returns 202 with stable ID.
- [ ] same key/body replays ID.
- [ ] conflicting body returns conflict.
- [ ] cross-user reads denied.

## Verification
httptest for duplicates, auth, malformed and oversized data; no external email.
Run applicable checks from ../TESTING.md; record actual evidence in ../EXPERIMENTS.md. Confirm no unintended external actions or sensitive data.

## Learning assessment
Does 202 mean the message reached an inbox? Answer without reading the implementation. Explain one failure scenario and how the tests demonstrate it.

## Handoff
Update ../PROGRESS.md and ../LEARNING.md; document actual decisions in ../DECISIONS.md. Report completed vs blocked criteria and stop for owner review. Do not advance automatically.
