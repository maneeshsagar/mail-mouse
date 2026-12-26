# Progress tracker

Day 9 loopback STARTTLS verified on 2026-12-26. Awaiting owner review.

Mark a task only after acceptance review; record date, test evidence and blockers under the checklist.

- [ ] Day 01 — [Project and VPS preflight](tasks/day-01-project-setup.md)
- [ ] Day 02 — [TCP transport](tasks/day-02-tcp-server.md)
- [ ] Day 03 — [SMTP dialogue and client](tasks/day-03-smtp-client.md)
- [ ] Day 04 — [DNS and MX discovery](tasks/day-04-dns-mx.md)
- [ ] Day 05 — [SMTP session state machine](tasks/day-05-smtp-server.md)
- [ ] Day 06 — [Two local MTAs](tasks/day-06-local-exchange.md)
- [ ] Day 07 — [Internet message format](tasks/day-07-message-format.md)
- [ ] Day 08 — [MIME and attachments](tasks/day-08-mime.md)
- [ ] Day 09 — [SMTP TLS](tasks/day-09-starttls.md)
- [ ] Day 10 — [SQLite persistence](tasks/day-10-durable-store.md)
- [ ] Day 11 — [SPF authentication](tasks/day-11-spf.md)
- [ ] Day 12 — [DKIM signing and verification](tasks/day-12-dkim.md)
- [ ] Day 13 — [DMARC alignment](tasks/day-13-dmarc.md)
- [ ] Day 14 — [Public SMTP exchange](tasks/day-14-public-exchange.md)
- [ ] Day 15 — [Authenticated submission](tasks/day-15-submission.md)
- [ ] Day 16 — [Durable outgoing queue](tasks/day-16-persistent-queue.md)
- [ ] Day 17 — [Delivery workers](tasks/day-17-delivery-workers.md)
- [ ] Day 18 — [Retries and ambiguous outcomes](tasks/day-18-retry-failover.md)
- [ ] Day 19 — [Delivery status and bounces](tasks/day-19-bounce.md)
- [ ] Day 20 — [Aliases and forwarding](tasks/day-20-forwarding.md)
- [ ] Day 21 — [Transactional email API](tasks/day-21-transactional-api.md)
- [ ] Day 22 — [Mailbox storage and search](tasks/day-22-mailbox-storage.md)
- [ ] Day 23 — [Mailbox REST API](tasks/day-23-mailbox-api.md)
- [ ] Day 24 — [Webmail interface](tasks/day-24-webmail-ui.md)
- [ ] Day 25 — [Compose and reply](tasks/day-25-compose-reply.md)
- [ ] Day 26 — [IMAP protocol exploration](tasks/day-26-imap-basics.md)
- [ ] Day 27 — [Minimal IMAP server](tasks/day-27-imap-server.md)
- [ ] Day 28 — [Desktop mail client integration](tasks/day-28-client-integration.md)
- [ ] Day 29 — [Operational verification](tasks/day-29-reliability-security.md)
- [ ] Day 30 — [Final demo and teardown](tasks/day-30-final-demo.md)

## Session handoffs
- Day 01 build, vet, loopback and race checks passed. See EXPERIMENTS.md. Git has no tracked files. Owner-controlled addresses, Go support status and VPS plan, port policy, PTR and renewal remain unverified. Review before Day 02.
- Day 02 build, vet, uncached tests, race checks and the command smoke test passed. See EXPERIMENTS.md. Review before Day 03.
- Day 03 moved the module to `github.com/maneeshsagar/mail-mouse`. Build, vet, uncached tests, race checks, raw loopback dialogue and the CLI smoke test passed. See EXPERIMENTS.md. Review before Day 04.
- Day 04 fixture-based MX discovery, build, vet, uncached tests and race checks passed. See EXPERIMENTS.md. Explicit MX hosts are returned for later address resolution and delivery. Review before Day 05.
- Day 05 state machine, local spool, storage failure, and Go CLI-to-server smoke test passed. See EXPERIMENTS.md. Review before Day 06.
- Day 06 stub MX exchange passed in both directions with independent spools, exact fixture bytes, duplicate Message-ID records and unknown-recipient rejection. See EXPERIMENTS.md. Review before Day 07.
- Day 07 composer and parser tests passed, and a generated message reached Bob with a different visible To header. The spool preserves raw DATA and the local Received trace separately. See EXPERIMENTS.md. Review before Day 08.
- Day 08 MIME tests and the local SMTP round trip verified plain text, HTML and binary attachments. Malformed boundaries, unsafe filenames and oversized attachments failed decoding. Review before Day 09.
- Day 09 verified local CA and hostname checking, required and opportunistic modes, post-handshake SMTP reset, rejected AUTH, and interrupted handshakes. Review before Day 10.
