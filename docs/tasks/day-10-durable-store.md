# Day 10 — SQLite persistence

## Goal
Persist mail safely before acknowledgement.

## Prerequisites
Day 09 accepted or its unresolved prerequisites explicitly documented.

## Study and manual experiment
Read the relevant standards before coding: 5321 §6.1. Explain the mechanism out loud and sketch one success path and one failure path. Use only local fixtures unless a live test is separately approved.
- [RFC 5321](https://www.rfc-editor.org/rfc/rfc5321)

## Implementation requirements
Design messages, mailboxes, mailbox_messages, delivery_jobs and attempts migrations; preserve raw bytes; atomic delivery acceptance; enable foreign keys and bounded write contention.

## Acceptance criteria
- [ ] Restart retains accepted messages.
- [ ] transaction failure produces no 250.
- [ ] migration from empty DB repeatable.

## Verification
Use temp DB; inject rollback/failure; test concurrent readers/writers.
Run applicable checks from ../TESTING.md; record actual evidence in ../EXPERIMENTS.md. Confirm no unintended external actions or sensitive data.

## Learning assessment
Why is acknowledging before commit dangerous? Answer without reading the implementation. Explain one failure scenario and how the tests demonstrate it.

## Handoff
Update ../PROGRESS.md and ../LEARNING.md; document actual decisions in ../DECISIONS.md. Report completed vs blocked criteria and stop for owner review. Do not advance automatically.
