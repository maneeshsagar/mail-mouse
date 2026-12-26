# Day 02 — TCP transport

## Goal
Learn byte streams, CRLF framing and concurrency.

## Prerequisites
Day 01 accepted or its unresolved prerequisites explicitly documented.

## Study and manual experiment
Read the relevant standards before coding: 5321 §4.5.3. Explain the mechanism out loud and sketch one success path and one failure path. Use only local fixtures unless a live test is separately approved.
- [RFC 5321](https://www.rfc-editor.org/rfc/rfc5321)

## Implementation requirements
Implement localhost:2525 listener, bounded buffered reads, deadlines, connection cap, cancellation and graceful shutdown. Build a matching CLI or use nc.

## Acceptance criteria
- [ ] Concurrent loopback connections work.
- [ ] fragmented lines read correctly.
- [ ] oversize and idle clients terminated.
- [ ] shutdown releases resources.

## Verification
Test partial writes, timeout, EOF and concurrent clients with race detector.
Run applicable checks from ../TESTING.md; record actual evidence in ../EXPERIMENTS.md. Confirm no unintended external actions or sensitive data.

## Learning assessment
Why is TCP not a message-oriented protocol? Answer without reading the implementation. Explain one failure scenario and how the tests demonstrate it.

## Handoff
Update ../PROGRESS.md and ../LEARNING.md; document actual decisions in ../DECISIONS.md. Report completed vs blocked criteria and stop for owner review. Do not advance automatically.
