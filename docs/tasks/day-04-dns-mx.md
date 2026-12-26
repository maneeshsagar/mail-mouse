# Day 04 — DNS and MX discovery

## Goal
Route by recipient domain.

## Prerequisites
Day 03 accepted or its unresolved prerequisites explicitly documented.

## Study and manual experiment
Read the relevant standards before coding: 5321 §5; 7505. Explain the mechanism out loud and sketch one success path and one failure path. Use only local fixtures unless a live test is separately approved.
- [RFC 5321](https://www.rfc-editor.org/rfc/rfc5321)
- [RFC 7505](https://www.rfc-editor.org/rfc/rfc7505)

## Implementation requirements
Use net.Resolver with injectable lookup interface; sort MX preferences, randomize ties; handle null MX, no-MX implicit A/AAAA fallback, NXDOMAIN and temporary DNS errors. Keep delivery local.

## Acceptance criteria
- [ ] Deterministic tests cover priority, null MX and fallback.
- [ ] invalid domain fails safely.
- [ ] resolver timeouts bounded.

## Verification
Mock resolver; optional approved public dig MX lookup, no messages.
Run applicable checks from ../TESTING.md; record actual evidence in ../EXPERIMENTS.md. Confirm no unintended external actions or sensitive data.

## Learning assessment
Why is absent MX different from null MX? Answer without reading the implementation. Explain one failure scenario and how the tests demonstrate it.

## Handoff
Update ../PROGRESS.md and ../LEARNING.md; document actual decisions in ../DECISIONS.md. Report completed vs blocked criteria and stop for owner review. Do not advance automatically.
