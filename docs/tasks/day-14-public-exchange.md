# Day 14 — Public SMTP exchange

## Goal
Deploy gated inbound and outbound lab.

## Prerequisites
Day 13 accepted or its unresolved prerequisites explicitly documented.

## Study and manual experiment
Read the relevant standards before coding: 5321; 3207; 7208; 6376. Explain the mechanism out loud and sketch one success path and one failure path. Use only local fixtures unless a live test is separately approved.
- [RFC 5321](https://www.rfc-editor.org/rfc/rfc5321)
- [RFC 3207](https://www.rfc-editor.org/rfc/rfc3207)
- [RFC 7208](https://www.rfc-editor.org/rfc/rfc7208)
- [RFC 6376](https://www.rfc-editor.org/rfc/rfc6376)

## Implementation requirements
Complete security checklist, install TLS cert, configure experimental subdomain A/MX/PTR/SPF/DKIM/DMARC with owner approval. Deploy inbound-only local-recipient MTA, validate connectivity, then owner-approved single outbound attempt to owned address.

## Acceptance criteria
- [ ] DNS resolves and port tests recorded.
- [ ] negative relay test rejected.
- [ ] remote acceptance or precise rejection documented.
- [ ] inbound receipt or blocker documented.

## Verification
Only after gate: nc connectivity, openssl TLS, one controlled email per direction; local fallback if blocked.
Run applicable checks from ../TESTING.md; record actual evidence in ../EXPERIMENTS.md. Confirm no unintended external actions or sensitive data.

## Learning assessment
What distinguishes 250 acceptance from inbox placement? Answer without reading the implementation. Explain one failure scenario and how the tests demonstrate it.

## Handoff
Update ../PROGRESS.md and ../LEARNING.md; document actual decisions in ../DECISIONS.md. Report completed vs blocked criteria and stop for owner review. Do not advance automatically.
