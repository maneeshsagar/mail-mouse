# Day 16 — Durable outgoing queue

## Goal
Accept asynchronous messages safely.

## Prerequisites
Day 15 accepted or its unresolved prerequisites explicitly documented.

## Study and manual experiment
Read the relevant standards before coding: 5321 §§4.5.4,6. Explain the mechanism out loud and sketch one success path and one failure path. Use only local fixtures unless a live test is separately approved.
- [RFC 5321](https://www.rfc-editor.org/rfc/rfc5321)

## Implementation requirements
Enqueue MIME and per-recipient job atomically; model pending/leased/deferred/accepted/failed/uncertain statuses; use explicit attempt records and configurable expiry.

## Acceptance criteria
- [ ] Restart retains pending jobs.
- [ ] multiple recipients tracked independently.
- [ ] no acknowledgement before durable enqueue.

## Verification
Crash/restart temp SQLite tests, rollback and status transitions.
Run applicable checks from ../TESTING.md; record actual evidence in ../EXPERIMENTS.md. Confirm no unintended external actions or sensitive data.

## Learning assessment
Why queue per recipient? Answer without reading the implementation. Explain one failure scenario and how the tests demonstrate it.

## Handoff
Update ../PROGRESS.md and ../LEARNING.md; document actual decisions in ../DECISIONS.md. Report completed vs blocked criteria and stop for owner review. Do not advance automatically.
