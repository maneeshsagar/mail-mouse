# Testing strategy
All default tests run without public internet, real mail or credentials. Inject DNS, clock, dialer, storage faults and fake SMTP/IMAP peers. Use loopback ephemeral ports, temp DBs and synthetic MIME fixtures. No tests against public MX unless individually authorized.

| Layer | Required tests |
|---|---|
| TCP | partial reads, CRLF, oversize, deadlines, concurrency, cancellation |
| SMTP client/server | multiline replies, bad sequence, dot stuffing, multiple RCPT, per-recipient rejection, RSET, disconnect, null sender, negative relay |
| DNS | preference, tie, no MX, null MX, NXDOMAIN, temp failure |
| MIME/TLS | round trip, malicious headers/filenames, malformed boundary, cert errors, STARTTLS re-EHLO |
| Authentication | synthetic pass/fail/none/errors, unsupported evaluation, alignment, tampered DKIM |
| Store/queue | atomic accept, restart, rollback, leases, backoff, permanent failure, ambiguous DATA reply |
| API & UI | auth, ownership, idempotency conflict, payload limit, safe HTML, malformed inputs |
| IMAP | correct tags/literal length, command state, stable UID, auth, unsupported commands |

## Commands after Go module exists
```sh
gofmt -l .
go vet ./...
go test ./...
go test -race ./...
```
Run targeted fuzzing after adding Fuzz tests (bounded, e.g. 10s on one package). Run frontend build/tests after web scaffold exists. New tests should first demonstrate the defect when possible. Never mark passing without output. Record commands, exit codes, failures, date, commit if present and whether local/public in EXPERIMENTS.md. Manual tests use synthetic content and owned accounts only.
