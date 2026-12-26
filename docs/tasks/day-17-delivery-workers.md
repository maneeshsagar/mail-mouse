# Day 17 — Delivery workers

## Goal
Bound concurrency and handle job leases.

## Prerequisites
Day 16 accepted or its unresolved prerequisites explicitly documented.

## Study and manual experiment
Read the relevant standards before coding: 5321 §§4,5. Explain the mechanism out loud and sketch one success path and one failure path. Use only local fixtures unless a live test is separately approved.
- [RFC 5321](https://www.rfc-editor.org/rfc/rfc5321)

## Implementation requirements
Claim jobs in transactions with lease token/expiry; ensure stale worker cannot record success; resolve recipient MX and use existing client; global disabled-by-default external delivery switch and conservative rate ceiling.

## Acceptance criteria
- [ ] Two workers cannot claim same unexpired job.
- [ ] expired lease recoverable.
- [ ] cancellation safe.
- [ ] rate limit shared by workers.

## Verification
Local fake MX, concurrent workers, expired leases and clock injection.
Run applicable checks from ../TESTING.md; record actual evidence in ../EXPERIMENTS.md. Confirm no unintended external actions or sensitive data.

## Learning assessment
Why can leases still allow duplicate remote delivery? Answer without reading the implementation. Explain one failure scenario and how the tests demonstrate it.

## Handoff
Update ../PROGRESS.md and ../LEARNING.md; document actual decisions in ../DECISIONS.md. Report completed vs blocked criteria and stop for owner review. Do not advance automatically.
