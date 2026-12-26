# Day 29 — Operational verification

## Goal
Harden and measure the lab.

## Prerequisites
Day 28 accepted or its unresolved prerequisites explicitly documented.

## Study and manual experiment
Read the relevant standards before coding: 5321; 9051; 8314. Explain the mechanism out loud and sketch one success path and one failure path. Use only local fixtures unless a live test is separately approved.
- [RFC 5321](https://www.rfc-editor.org/rfc/rfc5321)
- [RFC 9051](https://www.rfc-editor.org/rfc/rfc9051)
- [RFC 8314](https://www.rfc-editor.org/rfc/rfc8314)

## Implementation requirements
Run full suite, race tests, fuzz parsers, crash recovery, negative relay and auth tests; inspect logs, redaction, resource limits and disk usage; backup and restore; expose no public metrics.

## Acceptance criteria
- [ ] Test report includes actual outcomes and limitations.
- [ ] isolated restore opens DB.
- [ ] no secrets or message bodies in logs.
- [ ] unauthorized relay fails.

## Verification
Local load only, bounded connections; stop any unsafe service; record go vet/test output.
Run applicable checks from ../TESTING.md; record actual evidence in ../EXPERIMENTS.md. Confirm no unintended external actions or sensitive data.

## Learning assessment
Which failure scenarios cannot be eliminated? Answer without reading the implementation. Explain one failure scenario and how the tests demonstrate it.

## Handoff
Update ../PROGRESS.md and ../LEARNING.md; document actual decisions in ../DECISIONS.md. Report completed vs blocked criteria and stop for owner review. Do not advance automatically.
