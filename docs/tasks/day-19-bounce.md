# Day 19 — Delivery status and bounces

## Goal
Represent delivery failures.

## Prerequisites
Day 18 accepted or its unresolved prerequisites explicitly documented.

## Study and manual experiment
Read the relevant standards before coding: 3461; 3464; 5321 §4.5.5. Explain the mechanism out loud and sketch one success path and one failure path. Use only local fixtures unless a live test is separately approved.
- [RFC 3461](https://www.rfc-editor.org/rfc/rfc3461)
- [RFC 3464](https://www.rfc-editor.org/rfc/rfc3464)
- [RFC 5321](https://www.rfc-editor.org/rfc/rfc5321)

## Implementation requirements
Parse multipart/report DSNs; correlate trusted envelope identifiers and recipient; model hard/soft/unknown; never automatically bounce a null reverse-path or unverified inbound sender; no public auto-bounces in lab.

## Acceptance criteria
- [ ] Fixtures produce status changes or quarantine.
- [ ] spoofed DSN cannot silently mutate unrelated jobs.
- [ ] loop/backscatter guards tested.

## Verification
Local DSN samples, malformed reports and null reverse-path.
Run applicable checks from ../TESTING.md; record actual evidence in ../EXPERIMENTS.md. Confirm no unintended external actions or sensitive data.

## Learning assessment
Why can a bounce itself create abuse? Answer without reading the implementation. Explain one failure scenario and how the tests demonstrate it.

## Handoff
Update ../PROGRESS.md and ../LEARNING.md; document actual decisions in ../DECISIONS.md. Report completed vs blocked criteria and stop for owner review. Do not advance automatically.
