# Day 20 — Aliases and forwarding

## Goal
Understand forwarding and auth breakage.

## Prerequisites
Day 19 accepted or its unresolved prerequisites explicitly documented.

## Study and manual experiment
Read the relevant standards before coding: 5321; 8617 (ARC); 7208. Explain the mechanism out loud and sketch one success path and one failure path. Use only local fixtures unless a live test is separately approved.
- [RFC 5321](https://www.rfc-editor.org/rfc/rfc5321)
- [RFC 8617](https://www.rfc-editor.org/rfc/rfc8617)
- [RFC 7208](https://www.rfc-editor.org/rfc/rfc7208)

## Implementation requirements
Route configured local aliases; forward only to owner allowlisted destinations; record hop/loop checks; retain original DKIM where possible; study SRS/ARC limitations rather than claiming full support.

## Acceptance criteria
- [ ] Alias routes locally.
- [ ] cyclic rules rejected.
- [ ] external forward disabled unless explicitly approved.
- [ ] authentication impact documented.

## Verification
Local alias chains and cycle fixtures, spoofed sender and max hop cases.
Run applicable checks from ../TESTING.md; record actual evidence in ../EXPERIMENTS.md. Confirm no unintended external actions or sensitive data.

## Learning assessment
Why does forwarding often break SPF? Answer without reading the implementation. Explain one failure scenario and how the tests demonstrate it.

## Handoff
Update ../PROGRESS.md and ../LEARNING.md; document actual decisions in ../DECISIONS.md. Report completed vs blocked criteria and stop for owner review. Do not advance automatically.
