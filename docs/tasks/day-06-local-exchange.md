# Day 06 — Two local MTAs

## Goal
Achieve end-to-end independent exchange.

## Prerequisites
Day 05 accepted or its unresolved prerequisites explicitly documented.

## Study and manual experiment
Read the relevant standards before coding: 5321; 5322. Explain the mechanism out loud and sketch one success path and one failure path. Use only local fixtures unless a live test is separately approved.
- [RFC 5321](https://www.rfc-editor.org/rfc/rfc5321)
- [RFC 5322](https://www.rfc-editor.org/rfc/rfc5322)

## Implementation requirements
Set up two local domains with stub MX routing; use fixed unique Message-ID and envelope; write raw message fixture and verify byte-preserving delivery. Keep public services closed.

## Acceptance criteria
- [ ] A local message gets accepted and stored.
- [ ] transcript links message ID to receipt.
- [ ] no external SMTP.

## Verification
Run two instances on distinct loopback ports; test duplicate IDs and unknown recipients.
Run applicable checks from ../TESTING.md; record actual evidence in ../EXPERIMENTS.md. Confirm no unintended external actions or sensitive data.

## Learning assessment
How does envelope differ from message headers? Answer without reading the implementation. Explain one failure scenario and how the tests demonstrate it.

## Handoff
Update ../PROGRESS.md and ../LEARNING.md; document actual decisions in ../DECISIONS.md. Report completed vs blocked criteria and stop for owner review. Do not advance automatically.
