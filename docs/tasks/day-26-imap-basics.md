# Day 26 — IMAP protocol exploration

## Goal
Understand tags, sessions and synchronization.

## Prerequisites
Day 25 accepted or its unresolved prerequisites explicitly documented.

## Study and manual experiment
Read the relevant standards before coding: 9051; 3501 (legacy compatibility). Explain the mechanism out loud and sketch one success path and one failure path. Use only local fixtures unless a live test is separately approved.
- [RFC 9051](https://www.rfc-editor.org/rfc/rfc9051)
- [RFC 3501](https://www.rfc-editor.org/rfc/rfc3501)

## Implementation requirements
Design minimal IMAP subset; model non-authenticated/authenticated/selected/logout states; understand literals, UIDs, UIDVALIDITY and tagged replies; write transcript fixtures; choose capability only after implementation.

## Acceptance criteria
- [ ] Document supported commands and state transitions.
- [ ] fixture transcript covers login/select/fetch/logout.
- [ ] unsupported commands return BAD or NO appropriately.

## Verification
No public listener; manually compare scripts with RFC semantics.
Run applicable checks from ../TESTING.md; record actual evidence in ../EXPERIMENTS.md. Confirm no unintended external actions or sensitive data.

## Learning assessment
Why do IMAP clients need UIDVALIDITY? Answer without reading the implementation. Explain one failure scenario and how the tests demonstrate it.

## Handoff
Update ../PROGRESS.md and ../LEARNING.md; document actual decisions in ../DECISIONS.md. Report completed vs blocked criteria and stop for owner review. Do not advance automatically.
