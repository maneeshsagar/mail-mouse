# Day 13 — DMARC alignment

## Goal
Connect header From to authenticated identities.

## Prerequisites
Day 12 accepted or its unresolved prerequisites explicitly documented.

## Study and manual experiment
Read the relevant standards before coding: 7489 (baseline; check current updates). Explain the mechanism out loud and sketch one success path and one failure path. Use only local fixtures unless a live test is separately approved.
- [RFC 7489](https://www.rfc-editor.org/rfc/rfc7489)

## Implementation requirements
Evaluate SPF/DKIM alignment using results from prior days; distinguish strict/relaxed alignment and public suffix boundary; monitor-only policy for lab; document unsupported spec features.

## Acceptance criteria
- [ ] Aligned pass and unaligned fail fixtures.
- [ ] DNS errors distinguished.
- [ ] no rejection based on incomplete evaluator.

## Verification
Mock policy records and aligned/unaligned SPF/DKIM cases.
Run applicable checks from ../TESTING.md; record actual evidence in ../EXPERIMENTS.md. Confirm no unintended external actions or sensitive data.

## Learning assessment
Why does SPF pass not necessarily mean DMARC pass? Answer without reading the implementation. Explain one failure scenario and how the tests demonstrate it.

## Handoff
Update ../PROGRESS.md and ../LEARNING.md; document actual decisions in ../DECISIONS.md. Report completed vs blocked criteria and stop for owner review. Do not advance automatically.
