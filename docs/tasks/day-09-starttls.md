# Day 09 — SMTP TLS

## Goal
Understand transport encryption and downgrade limits.

## Prerequisites
Day 08 accepted or its unresolved prerequisites explicitly documented.

## Study and manual experiment
Read the relevant standards before coding: 3207; 8314. Explain the mechanism out loud and sketch one success path and one failure path. Use only local fixtures unless a live test is separately approved.
- [RFC 3207](https://www.rfc-editor.org/rfc/rfc3207)
- [RFC 8314](https://www.rfc-editor.org/rfc/rfc8314)

## Implementation requirements
Use crypto/tls with local test CA; implement STARTTLS and reset SMTP state after upgrade, re-EHLO client; distinguish opportunistic MTA TLS from required authenticated submission TLS.

## Acceptance criteria
- [ ] Local trust chain validates.
- [ ] invalid cert rejected where TLS required.
- [ ] post-upgrade EHLO observed.
- [ ] plaintext AUTH impossible.

## Verification
Test successful TLS, bad chain, unsupported STARTTLS and interrupted handshake.
Run applicable checks from ../TESTING.md; record actual evidence in ../EXPERIMENTS.md. Confirm no unintended external actions or sensitive data.

## Learning assessment
What does STARTTLS protect and what does it not? Answer without reading the implementation. Explain one failure scenario and how the tests demonstrate it.

## Handoff
Update ../PROGRESS.md and ../LEARNING.md; document actual decisions in ../DECISIONS.md. Report completed vs blocked criteria and stop for owner review. Do not advance automatically.
