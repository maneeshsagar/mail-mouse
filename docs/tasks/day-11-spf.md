# Day 11 — SPF authentication

## Goal
Evaluate authorized envelope sending hosts.

## Prerequisites
Day 10 accepted or its unresolved prerequisites explicitly documented.

## Study and manual experiment
Read the relevant standards before coding: 7208. Explain the mechanism out loud and sketch one success path and one failure path. Use only local fixtures unless a live test is separately approved.
- [RFC 7208](https://www.rfc-editor.org/rfc/rfc7208)

## Implementation requirements
Study TXT lookup and mechanisms; use established evaluator or explicitly limited teaching evaluator that returns unsupported/permerror for unsupported syntax; evaluate EHLO for null reverse path; enforce DNS lookup limits.

## Acceptance criteria
- [ ] Fixtures cover pass, fail, neutral, none, temp/permerror.
- [ ] recursion/DNS budget bounded.
- [ ] no unsupported result silently passes.

## Verification
Mock TXT/A/MX DNS; test multiple records and include cycles.
Run applicable checks from ../TESTING.md; record actual evidence in ../EXPERIMENTS.md. Confirm no unintended external actions or sensitive data.

## Learning assessment
Which identity does SPF authenticate? Answer without reading the implementation. Explain one failure scenario and how the tests demonstrate it.

## Handoff
Update ../PROGRESS.md and ../LEARNING.md; document actual decisions in ../DECISIONS.md. Report completed vs blocked criteria and stop for owner review. Do not advance automatically.
