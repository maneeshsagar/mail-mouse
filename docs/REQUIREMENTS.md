# Requirements
## In scope
- Single owner, experimental subdomain, a small allowlist of owned test recipients. Raw TCP SMTP client/server and MX routing. TLS, MIME and teaching authentication evaluation.
- Inbound MTA accepts configured local recipients only; outbound MTA performs authorized direct delivery. MSA on 587 requires TLS/authentication.
- SQLite raw messages + mailbox membership + per-recipient queue/attempts. Crash recovery and explicit uncertain outcomes. Basic aliases and email API.
- Local webmail with safe plain-text reading, compose, reply, attachments; minimal TLS IMAP subset and optional Apple Mail test.
- Local scripted peers and redacted evidence. Public send/receive is conditional on approval, provider policy and DNS.

## Non-goals
Bulk sending, cross-tenant commercial service, spam filtering at scale, IP reputation manipulation, production RFC compliance, custom crypto, Kafka/Kubernetes, external mail relays or marketing automation. Full ARC/SRS, DSN delivery extensions, SMTPUTF8, internationalized addresses, IMAP sync extensions and client interoperability are optional study only unless separately scoped.

## Acceptance gates
G1 (Day 6): local SMTP exchange. G2 (Day 13): TLS, durable storage and auth fixtures. G3 (Day 14): public security review and connectivity; conditional owned-account send/receive. G4 (Day 21): durable jobs and bounded authorized API. G5 (Day 30): local demo; report actual public results; teardown/backup.
