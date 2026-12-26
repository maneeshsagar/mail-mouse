# Day 01 — Project and VPS preflight

## Goal
Local Go environment, scope and reproducible tooling.

## Prerequisites
Extracted starter repository and owner approval.

## Study and manual experiment
Read the relevant standards before coding: None. Explain the mechanism out loud and sketch one success path and one failure path. Use only local fixtures unless a live test is separately approved.


## Implementation requirements
Create go.mod after choosing a supported Go version; document tool versions and run commands. Establish owner-controlled test addresses; inspect VPS plan, port policy, PTR capability and renewal before purchase. No external changes.

## Acceptance criteria
- [ ] Go module builds after initial skeleton is approved.
- [ ] local tests run.
- [ ] prerequisites and blockers recorded.
- [ ] no secrets in Git.

## Verification
Use a loopback-only smoke test; capture go version and git status.
Run applicable checks from ../TESTING.md; record actual evidence in ../EXPERIMENTS.md. Confirm no unintended external actions or sensitive data.

## Learning assessment
Why separate application code and deployment? Answer without reading the implementation. Explain one failure scenario and how the tests demonstrate it.

## Handoff
Update ../PROGRESS.md and ../LEARNING.md; document actual decisions in ../DECISIONS.md. Report completed vs blocked criteria and stop for owner review. Do not advance automatically.
