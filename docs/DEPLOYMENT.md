# Hostinger deployment guide (owner-operated, conditional)
## Before subscribing
Choose smallest KVM Linux VPS, Ubuntu LTS, monthly billing if available. Verify actual checkout total, renewal/cancellation, public IPv4, inbound/outbound port 25 and configurable PTR with support. Hostinger's published policy states SMTP port 25 is not blocked and outbound email is capped at five per minute for VPS plans; reconfirm plan specifics. Lab caps are stricter. Reference: https://www.hostinger.com/support/7854530-is-smtp-port-25-blocked-on-hostinger-vps/
Do not assume a clean IP or Gmail acceptance. No purchase or live actions needed for Days 1–13.

## Day 14 — gated public setup
Use your real experimental subdomain, e.g. lab.example.com; substitute all placeholders. Keep all records DNS-only, not HTTP-proxied. Ensure domain ownership first.
| Type | Name | Value |
|---|---|---|
| A | mail.lab.example.com | VPS_IPV4 |
| MX | lab.example.com | 10 mail.lab.example.com |
| PTR | VPS_IPV4 | mail.lab.example.com (via host) |
| TXT | lab.example.com | v=spf1 ip4:VPS_IPV4 -all |
| TXT | s1._domainkey.lab.example.com | v=DKIM1; k=rsa; p=PUBLIC_KEY |
| TXT | _dmarc.lab.example.com | v=DMARC1; p=none |
Use lab domain for envelope and header alignment. No AAAA record unless IPv6 is correctly routed/authenticated; keep DMARC monitor-only for testing.

Owner-approved preflight examples (not a script to blindly execute):
```sh
ssh USER@VPS_IPV4
# Check host status before any changes
uname -a
ss -lntp
sudo ufw status
dig A mail.lab.example.com
dig MX lab.example.com
dig -x VPS_IPV4
dig TXT lab.example.com
dig TXT s1._domainkey.lab.example.com
dig TXT _dmarc.lab.example.com
# Only with owner approval, from VPS:
nc -vz -w 5 gmail-smtp-in.l.google.com 25
openssl s_client -starttls smtp -connect gmail-smtp-in.l.google.com:25 -servername gmail-smtp-in.l.google.com
```
A TCP connection or SMTP banner does not establish deliverability. Use actual MX lookup to select server. From an approved external host test inbound port 25 after listener setup. A public test uses a single owned recipient, real aligned domain, TLS where supported and correct DKIM. Record reply code; if rejected, stop and investigate policy/configuration; do not evade controls.

## Deployment when application is ready
1. Complete SECURITY.md checklist with owner. Update and harden Ubuntu using approved package operations; create dedicated service user, data directory and protected config.
2. Obtain TLS cert for real hostname via approved ACME method; plan renewal. Build Linux binary for actual VPS architecture (SQLite driver may require CGO; verify build on matching target).
3. Choose systemd with restricted privileges or Docker Compose with explicit port bindings and persistent volume, after review. No provided service unit is live yet. Inbound MTA port 25 only, open other ports as separately approved. Keep metrics and admin tools loopback/private.
4. Start service, inspect redacted logs, verify local tests, then public connectivity. Verify denied relaying from outside without submitting DATA. Enable only approved outbound destination and test.
5. Record findings: local commit, config redacted, IP/PTR/DNS verification, exact status, remote received/auth headers if owned inbox permits, and inbox/spam status. No guarantee.

## End of month
Stop all listeners; revoke lab credentials; export SQLite with safe online backup or after shutdown, store key backup securely separately if needed, verify restore; remove lab DNS/PTR with approval, release VPS and confirm cancellation in provider console. Do not delete local project or data without approval.
