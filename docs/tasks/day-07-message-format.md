# Day 07 — Internet message format

## Goal
Separate headers, body and envelope.

## Prerequisites
Day 06 accepted or its unresolved prerequisites explicitly documented.

## Study and manual experiment
Read the relevant standards before coding: 5322; 5321 §4.4. Explain the mechanism out loud and sketch one success path and one failure path. Use only local fixtures unless a live test is separately approved.
- [RFC 5322](https://www.rfc-editor.org/rfc/rfc5322)
- [RFC 5321](https://www.rfc-editor.org/rfc/rfc5321)

## Implementation requirements
Define message metadata, validate addresses and header injection; generate Date, Message-ID, From, To, Subject and Received header; preserve raw CRLF bytes.

## Acceptance criteria
- [ ] Parser handles folded headers and blank line.
- [ ] generated messages parse.
- [ ] Bcc not emitted.
- [ ] injection tests pass.

## Verification
Fixtures with folded headers, Unicode display names (encode correctly), missing required headers.
Run applicable checks from ../TESTING.md; record actual evidence in ../EXPERIMENTS.md. Confirm no unintended external actions or sensitive data.

## Learning assessment
Why can header From and MAIL FROM differ? Answer without reading the implementation. Explain one failure scenario and how the tests demonstrate it.

## Handoff
Update ../PROGRESS.md and ../LEARNING.md; document actual decisions in ../DECISIONS.md. Report completed vs blocked criteria and stop for owner review. Do not advance automatically.
