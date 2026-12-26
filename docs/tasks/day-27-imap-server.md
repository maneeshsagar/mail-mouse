# Day 27 — Minimal IMAP server

## Goal
Implement educational mailbox access.

## Prerequisites
Day 26 accepted or its unresolved prerequisites explicitly documented.

## Study and manual experiment
Read the relevant standards before coding: 9051; 3501. Explain the mechanism out loud and sketch one success path and one failure path. Use only local fixtures unless a live test is separately approved.
- [RFC 9051](https://www.rfc-editor.org/rfc/rfc9051)
- [RFC 3501](https://www.rfc-editor.org/rfc/rfc3501)

## Implementation requirements
Implement local TLS IMAP subset: CAPABILITY, LOGIN, LIST, SELECT, FETCH, UID FETCH, NOOP, LOGOUT; robust parser for supported syntax and byte-counted literals; refuse unsupported extensions, do not claim full compliance.

## Acceptance criteria
- [ ] Custom test client logs in, lists and retrieves exact raw message.
- [ ] unauthorized access rejected.
- [ ] literals and UIDs preserved.

## Verification
Transcript, malformed inputs, multiple sessions and TLS tests.
Run applicable checks from ../TESTING.md; record actual evidence in ../EXPERIMENTS.md. Confirm no unintended external actions or sensitive data.

## Learning assessment
Why is IMAP harder than SMTP? Answer without reading the implementation. Explain one failure scenario and how the tests demonstrate it.

## Handoff
Update ../PROGRESS.md and ../LEARNING.md; document actual decisions in ../DECISIONS.md. Report completed vs blocked criteria and stop for owner review. Do not advance automatically.
