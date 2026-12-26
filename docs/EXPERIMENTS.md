# Experiment log
Use synthetic inputs and redact personal data and secrets.

Template: Date / task / local or external / hypothesis / prerequisites / approved external action (if any) / actual command / exit code and observed result / interpretation / limitation / next step.

## 2026-12-20 · Day 1 · Local only, no commit

Hypothesis — a canceled dial leaves the listener available for a fresh connection. No external actions.

- `go version` and `git --version` returned 0 with go1.25.1 darwin/arm64 and Git 2.54.0 (Apple Git-157). Initial `git status --short --branch` failed outside a repository. Sandbox denied the first Git initialization. Approved retry of `git init` exited 0. Status then exited 0 on main with no commits. `git ls-files` exited 0 with no tracked files.
- `GOTOOLCHAIN=local GOPROXY=off go mod init example.com/openmail-lab` succeeded. Initial `go build ./...` exited 1 resolving fmt. With the local cache below, build succeeded but sandboxed `go test -v ./tests/integration` exited 1 on loopback bind. Approved local retry passed.
- Final checks all exited 0. Formatting listed no files. Both commands printed placeholder status and exited. Cancellation and fresh connection passed. Race detector reported no races. Command packages have no tests.

```sh
export GOPROXY=off GOTOOLCHAIN=local GOCACHE="$PWD/.gocache"
gofmt -l .
go build ./...
go run ./cmd/mailserver
go run ./cmd/mailcli
go vet ./...
go test -v ./tests/integration
go test ./...
go test -race ./...
```

This tests local TCP only. Public connectivity and SMTP remain untested.

## 2026-12-20 · Day 2 · Loopback and in-memory tests

The first sandboxed `go test ./...` exited 1 because the sandbox denied loopback binds. With permission for local sockets and the existing offline Go environment, all of the following exited 0.

- `gofmt -l .` produced no output. `go build ./...` and `go vet ./...` succeeded.
- `go test -count=1 -v ./...` passed the Day 1 smoke test and the new fragmentation, exact-size, concurrency, cap, malformed input, EOF, deadline and shutdown cases. The idle connection closed after 500 ms with the test timeout. An unread in-memory peer caused a write timeout.
- `go test -count=1 -race ./...` passed both test packages.
- Built the executable with `go build -o <temporary-directory>/mailserver ./cmd/mailserver`. A Python smoke check connected to 127.0.0.1:2525, read the greeting, sent `hello\r` and then `\n`, and read `OK\r\n`. SIGINT caused an exit with status 0 and the client observed EOF.

Git reported branch main with no commits. All application network traffic in this experiment used loopback. The fixture exercised TCP framing and shutdown only.

## 2026-12-20 · Day 3 · In-memory and loopback SMTP

All fixtures used synthetic addresses and message text. Git reported branch main with no commits.

- `go test -v ./internal/smtp/client` exited 0. The fake peer matched CRLF bytes and dot-stuffing, returned a multiline `250`, and exercised HELO fallback, mixed recipient outcomes, timeouts, cancellation, malformed replies and disconnects.
- The first `go test -race -count=1 ./...` exited 1. A pipe peer can close before the client sets its next deadline, producing a closed-pipe error instead of EOF. The test now accepts both disconnect errors and checks the same uncertain-acceptance result. `go test -race -count=10 ./internal/smtp/client` then exited 0.
- Final checks exited 0 with the offline Go environment from Day 1. `gofmt -l .` listed no files. `go build ./...`, `go vet ./...`, `go test -count=1 ./...` and `go test -race -count=1 ./...` passed.
- A temporary Python harness scripted a peer on an ephemeral loopback port. A raw socket dialogue and a separate run of the built `mailcli -addr 127.0.0.1:<port>` both matched the expected transcript, including `354` before the body, `..hello`, the terminator and QUIT. The CLI reported Bob's `250` RCPT and message acceptance. A CLI invocation with a non-loopback literal exited 1 during argument validation.

## 2026-12-20 · Day 4 · In-memory DNS fixtures

The hypothesis was that null MX, missing MX and temporary DNS failures take different paths. The Go example checked preference order, null MX and implicit MX with a synthetic address. Tests confirmed that null MX and temporary failure did not call the address resolver, while an empty or not-found MX response used the domain's address lookup. The fallback shared the MX deadline, and the timeout interrupted a blocked fixture lookup.

- `go test -count=1 -v ./internal/dns` exited 0 and passed all fixture cases and the example.
- `gofmt -l .` listed no files. `go build ./...`, `go vet ./...`, `go test -count=1 ./...` and `go test -count=1 -race ./...` exited 0. The existing TCP tests used loopback. Git had no commits.
- The optional public DNS lookup was skipped. The fixture supplied MX and A/AAAA answers directly. System resolver network behavior and SMTP delivery were outside this experiment.

## 2026-12-26 · Day 5 · Local tests and Go command smoke check

- The first targeted run compiled the spool tests but hit a name collision between the session test's MAIL fixture and the net/mail import. Renaming the fixture resolved it. The next `go test -count=1 -v ./internal/smtp/session ./internal/storage` exited 0.
- `gofmt -l .` produced no output. `go build ./...`, `go vet ./...`, `go test -count=1 ./...` and `go test -race -count=1 ./...` exited 0. The integration test verified a spool record after 250, then moved the spool directory and observed a temporary 451 on the next submission.
- Built both Go commands and ran `mailserver -port 0 -spool <temporary-directory>/spool` with an existing listener on port 2525 left in place. `mailcli -addr <ephemeral-loopback-address>` printed Bob's RCPT 250 and message acceptance. The spool record held the envelope separately from the dot-unstuffed message, whose last line was `.hello`. The server exited 0 on SIGINT. The temporary fixture used synthetic data and no public DNS or SMTP.

## 2026-12-26 · Day 6 · Local exchange

- `go test -count=1 -v ./cmd/mailcli` exited 0. Two independent loopback listeners accepted both directions. Sending each fixture twice produced two separate records containing the same Message-ID and exact raw bytes. The unknown mailbox yielded `RCPT TO unknown@b.test: 550` and left both spool counts unchanged. An unknown domain failed route selection.
- With the offline Go environment, `gofmt -l .` printed nothing. `go build ./...`, `go vet ./...`, `go test -count=1 ./...` and `go test -count=1 -race ./...` exited 0.
- Built both Go commands into a temporary directory and ran two `mailserver` processes on ephemeral ports. The CLI and spool inspection produced the following synthetic receipt evidence.

```text
MX b.test -> mx.b.test. (127.0.0.1:51510)
RCPT TO bob@b.test: 250
DATA 250: SMTP peer accepted <day06-a-to-b@a.test>
Spool b/message-3563737439.json matches fixture a-to-b byte for byte

MX a.test -> mx.a.test. (127.0.0.1:51509)
RCPT TO alice@a.test: 250
DATA 250: SMTP peer accepted <day06-b-to-a@b.test>
Spool a/message-2838498247.json matches fixture b-to-a byte for byte
```

Both receivers exited with status 0 after SIGINT. The test used no public DNS or SMTP. Git had no commits.

## 2026-12-26 · Day 7 · Message format and loopback receipt

- `go test -count=1 -v ./internal/message ./internal/smtp/session ./internal/storage` exited 0. Tests covered folded headers, blank-line separation, Unicode header encoding, round trips, missing or duplicate headers, malformed framing, and header injection via the subject, address, display name and ID.
- `go test -count=1 -v ./cmd/mailcli -run '^TestComposeDeliverySeparatesEnvelopeAndHeaders$'` exited 0. The loopback server accepted bob@b.test from the envelope, preserved the visible team@lab.test header and the dot-unstuffed body, and persisted a separate Received trace. The CLI's final 250 named the same Message-ID found in the spool record.
- `gofmt -l .` produced no output. `go build ./...`, `go vet ./...`, `go test -count=1 ./...` and `go test -count=1 -race ./...` exited 0. The Day 6 byte-preservation test still passed. The fixtures used synthetic messages and loopback only.

## 2026-12-26 · Day 8 · MIME fixtures and local SMTP

- `go test -count=1 -v ./internal/mime` exited 0. Plain text, HTML and binary bytes round-tripped. Base64 lines fit within 76 characters. Missing, mismatched and malformed boundaries failed. Unsafe filenames, invalid Base64, and individual and aggregate size overruns failed.
- `go test -count=1 -v ./cmd/mailcli -run '^TestMIMEAttachmentThroughSMTP$'` exited 0. The real SMTP client and server used an ephemeral loopback port. The spool record decoded to the original text, HTML and binary bytes. The inspector printed `Plain text: 28 bytes`, `HTML alternative: 52 bytes` and `Attachment: sample.bin (5 bytes)`.
- With the offline Go environment, `gofmt -l .` printed nothing. `go build ./...`, `go vet ./...`, `go test -count=1 ./...` and `go test -count=1 -race ./...` exited 0. No public SMTP or DNS participated in the experiment.

## 2026-12-26 · Day 9 · Loopback STARTTLS

- `go test -count=1 -v ./tests/integration -run 'STARTTLS|InterruptsUpgrade'` exited 0. Verified trust chain and hostname, rejected an unknown CA in both TLS modes, exercised absent STARTTLS and interrupted handshakes, and verified the listener still accepted a fresh connection. A scripted client received 503 when trying MAIL before a new EHLO after TLS. AUTH was rejected both before and after TLS.
- `gofmt -l .` listed no files. `go build ./...`, `go vet ./...`, `go test -count=1 ./...`, and `go test -count=1 -race ./...` exited 0.
- The built `mailcert`, `mailserver`, and `mailcli` commands ran using a temporary certificate directory and an ephemeral loopback port. The listener returned 530 to a plaintext send and created no record. The verified client negotiated TLS 1.3 and received final 250. The saved trace included ESMTPS. The server exited 0 on SIGINT. No system trust store was changed and no public SMTP was used.
