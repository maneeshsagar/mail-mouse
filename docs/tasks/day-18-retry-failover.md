# Day 18 — Retries and ambiguous outcomes

## Goal
Distinguish failures and uncertain acceptance.

## Prerequisites
Day 17 accepted or its unresolved prerequisites explicitly documented.

## Study and manual experiment
Read the relevant standards before coding: 5321 §4.5.4. Explain the mechanism out loud and sketch one success path and one failure path. Use only local fixtures unless a live test is separately approved.
- [RFC 5321](https://www.rfc-editor.org/rfc/rfc5321)

## Implementation requirements
Schedule bounded exponential backoff with jitter and expiry; try appropriate alternate MX on transport failure; do not retry permanent rejection; record ambiguity after transmitting DATA but losing final reply.

## Acceptance criteria
- [ ] 4xx schedules retry, 5xx terminal for affected recipient, disconnect after DATA marked uncertain.
- [ ] limits respected.

## Verification
Fake time and scripted MX outcomes; ensure retries do not hammer remote hosts.
Run applicable checks from ../TESTING.md; record actual evidence in ../EXPERIMENTS.md. Confirm no unintended external actions or sensitive data.

## Learning assessment
Why cannot SMTP guarantee exactly-once delivery? Answer without reading the implementation. Explain one failure scenario and how the tests demonstrate it.

## Handoff
Update ../PROGRESS.md and ../LEARNING.md; document actual decisions in ../DECISIONS.md. Report completed vs blocked criteria and stop for owner review. Do not advance automatically.
