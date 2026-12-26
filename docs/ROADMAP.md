# 30-day roadmap

Local-first; public VPS optional until Day 14. Roughly 60–80 hours; move stretch tasks if blocked.

Week 1: TCP/SMTP/DNS and format. Week 2: MIME, TLS, storage and authentication/public checkpoint. Week 3: submission and delivery. Week 4: mailbox, UI, IMAP, hardening and demo.

| Day | Task | Learning outcome |
|---|---|---|
| 01 | [Project and VPS preflight](tasks/day-01-project-setup.md) | Local Go environment, scope and reproducible tooling |
| 02 | [TCP transport](tasks/day-02-tcp-server.md) | Learn byte streams, CRLF framing and concurrency |
| 03 | [SMTP dialogue and client](tasks/day-03-smtp-client.md) | Understand SMTP reply-driven transactions |
| 04 | [DNS and MX discovery](tasks/day-04-dns-mx.md) | Route by recipient domain |
| 05 | [SMTP session state machine](tasks/day-05-smtp-server.md) | Receive messages correctly |
| 06 | [Two local MTAs](tasks/day-06-local-exchange.md) | Achieve end-to-end independent exchange |
| 07 | [Internet message format](tasks/day-07-message-format.md) | Separate headers, body and envelope |
| 08 | [MIME and attachments](tasks/day-08-mime.md) | Encode rich messages safely |
| 09 | [SMTP TLS](tasks/day-09-starttls.md) | Understand transport encryption and downgrade limits |
| 10 | [SQLite persistence](tasks/day-10-durable-store.md) | Persist mail safely before acknowledgement |
| 11 | [SPF authentication](tasks/day-11-spf.md) | Evaluate authorized envelope sending hosts |
| 12 | [DKIM signing and verification](tasks/day-12-dkim.md) | Authenticate selected message bytes |
| 13 | [DMARC alignment](tasks/day-13-dmarc.md) | Connect header From to authenticated identities |
| 14 | [Public SMTP exchange](tasks/day-14-public-exchange.md) | Deploy gated inbound and outbound lab |
| 15 | [Authenticated submission](tasks/day-15-submission.md) | Separate MSA from inbound MTA |
| 16 | [Durable outgoing queue](tasks/day-16-persistent-queue.md) | Accept asynchronous messages safely |
| 17 | [Delivery workers](tasks/day-17-delivery-workers.md) | Bound concurrency and handle job leases |
| 18 | [Retries and ambiguous outcomes](tasks/day-18-retry-failover.md) | Distinguish failures and uncertain acceptance |
| 19 | [Delivery status and bounces](tasks/day-19-bounce.md) | Represent delivery failures |
| 20 | [Aliases and forwarding](tasks/day-20-forwarding.md) | Understand forwarding and auth breakage |
| 21 | [Transactional email API](tasks/day-21-transactional-api.md) | Expose safe developer-facing submission |
| 22 | [Mailbox storage and search](tasks/day-22-mailbox-storage.md) | Manage folders, flags and stable IDs |
| 23 | [Mailbox REST API](tasks/day-23-mailbox-api.md) | Serve authorized mailbox views |
| 24 | [Webmail interface](tasks/day-24-webmail-ui.md) | Read messages in an original minimal UI |
| 25 | [Compose and reply](tasks/day-25-compose-reply.md) | Create mail through the UI |
| 26 | [IMAP protocol exploration](tasks/day-26-imap-basics.md) | Understand tags, sessions and synchronization |
| 27 | [Minimal IMAP server](tasks/day-27-imap-server.md) | Implement educational mailbox access |
| 28 | [Desktop mail client integration](tasks/day-28-client-integration.md) | Evaluate compatibility without overclaiming |
| 29 | [Operational verification](tasks/day-29-reliability-security.md) | Harden and measure the lab |
| 30 | [Final demo and teardown](tasks/day-30-final-demo.md) | Demonstrate and preserve learning |
