# Architecture (proposed, subject to review)
```mermaid
flowchart TD
  App[Local webmail or API client] --> API[HTTPS REST]
  Client[Mail client] --> MSA[Authenticated SMTP 587]
  API --> Q[(SQLite delivery jobs)]
  MSA --> Q
  Q --> W[Bounded delivery worker]
  W --> DNS[DNS MX resolver]
  W --> MX[Recipient MX:25]
  Remote[Remote MTA] --> In[Inbound SMTP:25]
  In --> Auth[SPF / DKIM / DMARC checks]
  Auth --> Store[(Raw MIME and mailbox membership)]
  API --> Store
  IMAP[Minimal IMAP TLS:993] --> Store
```
The raw wire format, SMTP envelope and mailbox view are distinct. Incoming server commits before final 250; API/587 similarly commit jobs before acknowledgement. Only MTA worker initiates remote SMTP; allowlist checked at enqueue and delivery. Default deployment has no public endpoints.

## Package boundaries
cmd/mailserver orchestrates listeners, storage and workers; cmd/mailcli supports local protocol testing. internal/smtp/{client,server,session}, dns, mime, security/{spf,dkim,dmarc,tls}, storage, queue, delivery, bounce, forwarding, mailbox, imap, auth, api each own one responsibility. web/ is optional React UI. No package import cycles. Use interfaces where real I/O must be substituted by fixtures.

## Data model (proposed)
- users(id, login, password_hash), domains(id, name, verified_at), mailboxes(id, user_id, domain_id, address, uid_validity, next_uid).
- messages(id, raw_mime, header_message_id, envelope_sender, created_at). Header Message-ID is not unique or trusted.
- mailbox_messages(mailbox_id, message_id, folder, uid, flags, received_at); UID validity and allocation must be scoped to the actual IMAP folder. Refine schema by Day 22, including folder table as needed.
- delivery_jobs(id, message_id, recipient, state, next_attempt_at, lease_token, lease_until, attempt_count, expires_at).
- attempts(id, job_id, started_at, finished_at, peer, smtp_code, result, redacted_error).
- api_keys(id, user_id, key_hash, revoked_at); idempotency(user/key scope, request_key, body_hash, job/message reference); aliases(source, destination).
- Foreign keys, transaction boundaries and unique constraints for actual identities; raw bytes immutable after DKIM signing. Store keys outside DB in protected files for lab; keep private data out of repo.

## Delivery lifecycle
pending -> leased -> accepted | deferred | failed | uncertain. Deferred -> pending when due. Expired lease recoverable; uncertain after DATA with lost final reply requires conservative handling and duplicate-risk disclosure. Remote accepted is not proof of inbox delivery. Record each recipient independently.

## Deployment topology
One small VPS and one static public IPv4, no Redis/Kafka/microservices. Local first. Public only 25 initially; 587/993/443 only after respective reviews. Use process supervision (systemd or Docker Compose, decide Day 1), protected data volume, off-host backup. No single-machine HA guarantee.
