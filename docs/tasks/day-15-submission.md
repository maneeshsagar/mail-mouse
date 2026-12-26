# Day 15 — Authenticated submission

## Goal
Separate MSA from inbound MTA.

## Prerequisites
Day 14 accepted or its unresolved prerequisites explicitly documented.

## Study and manual experiment
Read the relevant standards before coding: 6409; 4954; 8314. Explain the mechanism out loud and sketch one success path and one failure path. Use only local fixtures unless a live test is separately approved.
- [RFC 6409](https://www.rfc-editor.org/rfc/rfc6409)
- [RFC 4954](https://www.rfc-editor.org/rfc/rfc4954)
- [RFC 8314](https://www.rfc-editor.org/rfc/rfc8314)

## Implementation requirements
Implement port 587 submission with mandatory STARTTLS before AUTH, secure password hash, authenticated sender ownership and allowlisted test destinations; reject unauthenticated relaying. Keep disabled publicly until reviewed.

## Acceptance criteria
- [ ] AUTH blocked pre-TLS.
- [ ] user cannot impersonate another sender.
- [ ] unauthenticated relay refused.
- [ ] errors avoid credential disclosure.

## Verification
Local TLS tests, bad passwords, rate limit and unauthorized From.
Run applicable checks from ../TESTING.md; record actual evidence in ../EXPERIMENTS.md. Confirm no unintended external actions or sensitive data.

## Learning assessment
Why separate 25 and 587? Answer without reading the implementation. Explain one failure scenario and how the tests demonstrate it.

## Handoff
Update ../PROGRESS.md and ../LEARNING.md; document actual decisions in ../DECISIONS.md. Report completed vs blocked criteria and stop for owner review. Do not advance automatically.
