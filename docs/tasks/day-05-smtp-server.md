# Day 05 — SMTP session state machine

## Goal
Receive messages correctly.

## Prerequisites
Day 04 accepted or its unresolved prerequisites explicitly documented.

## Study and manual experiment
Read the relevant standards before coding: 5321 §§3,4. Explain the mechanism out loud and sketch one success path and one failure path. Use only local fixtures unless a live test is separately approved.
- [RFC 5321](https://www.rfc-editor.org/rfc/rfc5321)

## Implementation requirements
Implement greeting, EHLO/HELO, MAIL, RCPT, DATA, RSET, NOOP and QUIT; enforce sequencing, size limit and local recipient policy; persist on local disk before 250. Do not advertise unsupported extensions.

## Acceptance criteria
- [ ] Invalid sequencing rejected.
- [ ] multiple transactions reset correctly.
- [ ] dot-unstuff preserved.
- [ ] unknown recipient refused.
- [ ] failed storage returns 4xx.

## Verification
Script valid/invalid exchanges, malformed CRLF, long command, disk failure; race tests.
Run applicable checks from ../TESTING.md; record actual evidence in ../EXPERIMENTS.md. Confirm no unintended external actions or sensitive data.

## Learning assessment
When does responsibility for delivery transfer? Answer without reading the implementation. Explain one failure scenario and how the tests demonstrate it.

## Handoff
Update ../PROGRESS.md and ../LEARNING.md; document actual decisions in ../DECISIONS.md. Report completed vs blocked criteria and stop for owner review. Do not advance automatically.
