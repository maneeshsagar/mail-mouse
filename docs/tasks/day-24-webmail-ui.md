# Day 24 — Webmail interface

## Goal
Read messages in an original minimal UI.

## Prerequisites
Day 23 accepted or its unresolved prerequisites explicitly documented.

## Study and manual experiment
Read the relevant standards before coding: 5322; 2045. Explain the mechanism out loud and sketch one success path and one failure path. Use only local fixtures unless a live test is separately approved.
- [RFC 5322](https://www.rfc-editor.org/rfc/rfc5322)
- [RFC 2045](https://www.rfc-editor.org/rfc/rfc2045)

## Implementation requirements
Build React/TypeScript login, inbox, message detail and folders; render plain text by default; sanitize HTML if added, block remote images and scripts; use same-origin API.

## Acceptance criteria
- [ ] Local browser shows mailbox, unread and selection.
- [ ] malicious fixture does not run scripts.
- [ ] responsive layout.

## Verification
Frontend build and manual desktop/mobile check; malicious HTML test.
Run applicable checks from ../TESTING.md; record actual evidence in ../EXPERIMENTS.md. Confirm no unintended external actions or sensitive data.

## Learning assessment
Why is displaying received HTML risky? Answer without reading the implementation. Explain one failure scenario and how the tests demonstrate it.

## Handoff
Update ../PROGRESS.md and ../LEARNING.md; document actual decisions in ../DECISIONS.md. Report completed vs blocked criteria and stop for owner review. Do not advance automatically.
