# Day 22 — Mailbox storage and search

## Goal
Manage folders, flags and stable IDs.

## Prerequisites
Day 21 accepted or its unresolved prerequisites explicitly documented.

## Study and manual experiment
Read the relevant standards before coding: 5322; 9051 §§2,6. Explain the mechanism out loud and sketch one success path and one failure path. Use only local fixtures unless a live test is separately approved.
- [RFC 5322](https://www.rfc-editor.org/rfc/rfc5322)
- [RFC 9051](https://www.rfc-editor.org/rfc/rfc9051)

## Implementation requirements
Store message bytes separately from mailbox membership, flags, timestamps and UIDs; use transactions for moves; paginate by stable cursor; implement safe text search.

## Acceptance criteria
- [ ] Inbox/sent/trash and unread transitions persist.
- [ ] stable UID never reused within UIDVALIDITY.
- [ ] authorization enforced.

## Verification
Local database tests for moves, paging, deletion and malformed MIME.
Run applicable checks from ../TESTING.md; record actual evidence in ../EXPERIMENTS.md. Confirm no unintended external actions or sensitive data.

## Learning assessment
Why do IMAP sequence numbers differ from UIDs? Answer without reading the implementation. Explain one failure scenario and how the tests demonstrate it.

## Handoff
Update ../PROGRESS.md and ../LEARNING.md; document actual decisions in ../DECISIONS.md. Report completed vs blocked criteria and stop for owner review. Do not advance automatically.
