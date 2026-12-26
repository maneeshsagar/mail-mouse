# Day 28 — Desktop mail client integration

## Goal
Evaluate compatibility without overclaiming.

## Prerequisites
Day 27 accepted or its unresolved prerequisites explicitly documented.

## Study and manual experiment
Read the relevant standards before coding: 8314; 9051; 4954. Explain the mechanism out loud and sketch one success path and one failure path. Use only local fixtures unless a live test is separately approved.
- [RFC 8314](https://www.rfc-editor.org/rfc/rfc8314)
- [RFC 9051](https://www.rfc-editor.org/rfc/rfc9051)
- [RFC 4954](https://www.rfc-editor.org/rfc/rfc4954)

## Implementation requirements
Compare actual capabilities with Apple Mail needs; use private tunnel or loopback first; test TLS submission and IMAP against owned account; add only bounded compatibility fixes; public IMAP requires separate approval.

## Acceptance criteria
- [ ] Document successful read/send or exact missing commands.
- [ ] no broad capability advertised.
- [ ] no plaintext credentials.

## Verification
Manual owned-client test; scripted client remains mandatory fallback.
Run applicable checks from ../TESTING.md; record actual evidence in ../EXPERIMENTS.md. Confirm no unintended external actions or sensitive data.

## Learning assessment
Why does minimal IMAP often fail with real clients? Answer without reading the implementation. Explain one failure scenario and how the tests demonstrate it.

## Handoff
Update ../PROGRESS.md and ../LEARNING.md; document actual decisions in ../DECISIONS.md. Report completed vs blocked criteria and stop for owner review. Do not advance automatically.
