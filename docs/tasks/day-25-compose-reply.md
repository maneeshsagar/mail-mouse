# Day 25 — Compose and reply

## Goal
Create mail through the UI.

## Prerequisites
Day 24 accepted or its unresolved prerequisites explicitly documented.

## Study and manual experiment
Read the relevant standards before coding: 5322 §3.6; 2046. Explain the mechanism out loud and sketch one success path and one failure path. Use only local fixtures unless a live test is separately approved.
- [RFC 5322](https://www.rfc-editor.org/rfc/rfc5322)
- [RFC 2046](https://www.rfc-editor.org/rfc/rfc2046)

## Implementation requirements
Add compose, drafts, reply, forward and attachment size controls; build In-Reply-To/References; invoke authenticated queue API and show accepted/pending/failed states.

## Acceptance criteria
- [ ] Local compose enqueues.
- [ ] reply headers thread properly.
- [ ] attachments round trip.
- [ ] no unapproved recipient.

## Verification
Local UI/API tests for duplicate clicks, bad address and attachments.
Run applicable checks from ../TESTING.md; record actual evidence in ../EXPERIMENTS.md. Confirm no unintended external actions or sensitive data.

## Learning assessment
Why distinguish queued, accepted and delivered states? Answer without reading the implementation. Explain one failure scenario and how the tests demonstrate it.

## Handoff
Update ../PROGRESS.md and ../LEARNING.md; document actual decisions in ../DECISIONS.md. Report completed vs blocked criteria and stop for owner review. Do not advance automatically.
