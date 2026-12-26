# Decision log
| ID | Status | Decision | Rationale / trade-off |
|---|---|---|---|
| ADR-001 | Proposed | Modular Go monolith | Easy to debug; no distributed complexity |
| ADR-002 | Proposed | SQLite for initial state | Local durability; serialize writers carefully |
| ADR-003 | Proposed | Own SMTP parser and transport | Learning; limited subset, not production |
| ADR-004 | Proposed | Established crypto and DKIM dependencies | Avoid unsafe custom crypto |
| ADR-005 | Proposed | Local-first with scripted peers | Reproducible even if public delivery blocked |
| ADR-006 | Proposed | One experimental domain and controlled recipients | No disruption to existing mail; minimal abuse risk |
| ADR-007 | Proposed | Separate MTA, submission and IMAP roles | Clear security/trust boundaries |
| ADR-008 | Proposed | Minimal UI and IMAP stretch | Prioritize core SMTP and reliability |
| ADR-009 | Pending | Go version, module path, SQLite driver, systemd vs container | Decide Day 1/10 after checking local environment |

For every change add date, task, context, options considered, chosen decision, consequences, verification and revisit trigger. Do not mark proposed decisions accepted until owner agrees.

### 2026-12-20 · Day 1 · ADR-009 partial

Use the installed Go 1.25.1 toolchain for local exercises and example.com/openmail-lab until a hosting path is chosen. This avoids downloads and coupling imports to an unconfirmed remote. The offline build verifies local compatibility. Confirm current toolchain support before deployment and revisit the module name before publishing. Defer systemd versus Compose until a host is selected and the SQLite driver until Day 10.

### 2026-12-20 · Day 2 · ADR-003 transport exercise

Use a fixed buffer capped at 512 bytes including CRLF, following the command-line size in [RFC 5321 §4.5.3.1.4](https://www.rfc-editor.org/rfc/rfc5321#section-4.5.3.1.4). Close a session on framing failure instead of draining an arbitrarily long line. Use a fixed 10-second deadline per read and per write to make stalls observable in the lab. Cap active sessions at 16 and close overflow connections promptly. Tests cover the boundary, malformed input, timeout and saturation. Revisit error responses, timeout values and line sizes when adding the SMTP state machine.

### 2026-12-20 · Day 3 · ADR-009 module path

Use the owner-approved repository path `github.com/maneeshsagar/mail-mouse`. It replaces the temporary `example.com/openmail-lab` path in the module declaration and imports. The offline build and tests verified the new import path. Revisit only if the repository moves.

### 2026-12-20 · Day 4 · MX lookup boundary

Expose a small lookup interface that `*net.Resolver` satisfies. Use one caller-supplied deadline for MX lookup and implicit address fallback. Query absolute ASCII hostnames to avoid resolver search suffixes. Explicit MX results remain host candidates for later address resolution and delivery policy.

Go uses `net.DNSError.IsNotFound` for both a missing record type and NXDOMAIN. After an empty or not-found MX response, an address lookup must yield a usable address before discovery returns an implicit route. Absence of an address and NXDOMAIN share the no-route result. Temporary failures and malformed records stop discovery with an error. The fixture tests verify these outcomes. Revisit this distinction if the delivery worker needs the exact DNS response code.

### 2026-12-26 · Day 5 · Local SMTP spool

Use one private JSON spool record per transaction. The envelope and raw ASCII message are separate fields. Sync the temporary file, publish atomically without overwriting an existing record, and sync the directory before sending 250. The commands now share port 2525 by default. The server allows alternate loopback ports for local tests and starts with bob@b.test as its sole allowed recipient. SQLite and mailbox indexing are later tasks.

The server uses the existing connection cap and deadlines. DATA has a 1 MiB message limit and a 30-second total read budget with the default timeout. The lab closes the connection after invalid framing or oversized DATA and advertises no SMTP extensions. The supported path syntax is a simple ASCII subset. Revisit persistence in Day 10 and the protocol limits before considering public use.

### 2026-12-26 · Day 6 · Explicit local sends

Use the CLI as the sending side and start two independent listeners with configurable recipients and spools. An opt-in stub MX mode calls the Day 4 resolver, then maps only its two known fixture hosts to loopback ports. This exercises routing and the SMTP protocol without adding forwarding, a delivery worker or system DNS. The fixture Message-ID is used for correlation. The spool retains its own independent record names. Revisit routing and delivery policies with the worker.

### 2026-12-26 · Day 7 · Message format and trace

Use Go's mail parser and MIME header encoding for the lab's RFC 5322 subset. The parser requires a valid Date and one From author, and handles To, Subject and Message-ID when present. Composition validates header values and emits no Bcc field. The wire format covers CRLF and 7-bit text, leaving MIME bodies and attachments for Day 8.

Incoming SMTP keeps its existing acceptance policy and does not use the parser to reject message headers. It saves the receiver-generated Received line separately from the raw bytes and envelope. This preserves the Day 6 comparison and lets a reader prepend the trace to construct a received view. Review trace materialization when the system adds forwarding or mailbox export.

### 2026-12-26 · Day 8 · Supported MIME structure and limits

Use standard library multipart framing, quoted-printable UTF-8 text, and Base64 binary attachments wrapped at 76 columns. Accept a plain body, a plain and HTML alternative, or a mixed message with one such body followed by attachments. This explicit structure bounds nesting. The lab accepts short ASCII filename components and rejects paths. Limit decoded text to 64 KiB per part, decoded attachments to four parts of 256 KiB each and 512 KiB combined, and the entire encoded SMTP message to 1 MiB. The inspector reads a local spool record and summarizes decoded sizes. It neither renders HTML nor creates attachment files. Revisit additional MIME types and presentation rules when building webmail.

### 2026-12-26 · Day 9 · Loopback STARTTLS policy

Offer STARTTLS only on a configured listener and allow the listener to require it before MAIL FROM. Use Go TLS 1.2 or later and a short-lived local CA. The client checks the expected name with the supplied CA pool. The plaintext exercise remains the default on unconfigured listeners. Opportunistic mode can continue if STARTTLS is absent. A failed offered upgrade ends the session in both TLS modes. The server advertises STARTTLS only before the upgrade and resets the envelope and greeting state after it. SMTP AUTH remains outside this exercise. Revisit submission port and TLS policy with the submission task.
