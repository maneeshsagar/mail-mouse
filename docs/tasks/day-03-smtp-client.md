# Day 03 — SMTP dialogue and client

## Goal
Understand SMTP reply-driven transactions.

## Prerequisites
Day 02 accepted or its unresolved prerequisites explicitly documented.

## Study and manual experiment
Read the relevant standards before coding: 5321 §§3,4. Explain the mechanism out loud and sketch one success path and one failure path. Use only local fixtures unless a live test is separately approved.
- [RFC 5321](https://www.rfc-editor.org/rfc/rfc5321)

## Implementation requirements
Manually interact with a local scripted server; implement EHLO/HELO fallback, MAIL FROM, RCPT TO, DATA, dot-stuffing and QUIT; parse multiline replies and enforce deadlines.

## Acceptance criteria
- [ ] Mock server receives correct CRLF transcript and dot-stuffed DATA.
- [ ] rejected recipients handled separately.
- [ ] transient vs permanent replies classified.

## Verification
Use local fake peer with 250 multiline, 354, 451 and 550 responses; test disconnected peer.
Run applicable checks from ../TESTING.md; record actual evidence in ../EXPERIMENTS.md. Confirm no unintended external actions or sensitive data.

## Learning assessment
Why does DATA require a 354 reply? Answer without reading the implementation. Explain one failure scenario and how the tests demonstrate it.

## Handoff
Update ../PROGRESS.md and ../LEARNING.md; document actual decisions in ../DECISIONS.md. Report completed vs blocked criteria and stop for owner review. Do not advance automatically.
