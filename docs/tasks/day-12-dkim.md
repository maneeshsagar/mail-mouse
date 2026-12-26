# Day 12 — DKIM signing and verification

## Goal
Authenticate selected message bytes.

## Prerequisites
Day 11 accepted or its unresolved prerequisites explicitly documented.

## Study and manual experiment
Read the relevant standards before coding: 6376; 8301; 8463. Explain the mechanism out loud and sketch one success path and one failure path. Use only local fixtures unless a live test is separately approved.
- [RFC 6376](https://www.rfc-editor.org/rfc/rfc6376)
- [RFC 8301](https://www.rfc-editor.org/rfc/rfc8301)
- [RFC 8463](https://www.rfc-editor.org/rfc/rfc8463)

## Implementation requirements
Use established DKIM package and standard crypto; generate local keys, sign stable raw MIME, verify through mock DNS; learn simple/relaxed canonicalization; avoid writing crypto algorithms.

## Acceptance criteria
- [ ] Valid signature verifies.
- [ ] altered body or signed headers fail.
- [ ] DNS missing key produces distinct result.
- [ ] key excluded from Git.

## Verification
Use fixed signing fixtures, canonicalization cases, tamper tests.
Run applicable checks from ../TESTING.md; record actual evidence in ../EXPERIMENTS.md. Confirm no unintended external actions or sensitive data.

## Learning assessment
Why can whitespace changes break DKIM? Answer without reading the implementation. Explain one failure scenario and how the tests demonstrate it.

## Handoff
Update ../PROGRESS.md and ../LEARNING.md; document actual decisions in ../DECISIONS.md. Report completed vs blocked criteria and stop for owner review. Do not advance automatically.
