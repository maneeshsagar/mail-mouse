# Day 08 — MIME and attachments

## Goal
Encode rich messages safely.

## Prerequisites
Day 07 accepted or its unresolved prerequisites explicitly documented.

## Study and manual experiment
Read the relevant standards before coding: 2045; 2046; 2047; 2183. Explain the mechanism out loud and sketch one success path and one failure path. Use only local fixtures unless a live test is separately approved.
- [RFC 2045](https://www.rfc-editor.org/rfc/rfc2045)
- [RFC 2046](https://www.rfc-editor.org/rfc/rfc2046)
- [RFC 2047](https://www.rfc-editor.org/rfc/rfc2047)
- [RFC 2183](https://www.rfc-editor.org/rfc/rfc2183)

## Implementation requirements
Implement using standard mime/multipart and encoding packages; text/plain, HTML alternative and multipart/mixed; base64 attachments; filename sanitation; size limits.

## Acceptance criteria
- [ ] Round trip text, HTML and binary bytes.
- [ ] malformed boundaries rejected.
- [ ] path traversal and huge attachments blocked.

## Verification
Fixture comparisons by decoded bytes; verify transfer encoding and boundary tests.
Run applicable checks from ../TESTING.md; record actual evidence in ../EXPERIMENTS.md. Confirm no unintended external actions or sensitive data.

## Learning assessment
Why does raw binary need transfer encoding? Answer without reading the implementation. Explain one failure scenario and how the tests demonstrate it.

## Handoff
Update ../PROGRESS.md and ../LEARNING.md; document actual decisions in ../DECISIONS.md. Report completed vs blocked criteria and stop for owner review. Do not advance automatically.
