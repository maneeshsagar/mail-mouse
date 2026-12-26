# Learning notebook
## 2026-12-20 · Day 1

The operating system chooses a free port when we bind 127.0.0.1 port zero. The test reads the assigned address from the listener. TCP can queue a completed handshake before the Go program calls Accept, so this single-client test needs no extra goroutine.

A pre-canceled context stops the first dial. A new dial succeeds and the accepted peer address matches the client's local address. This isolates cancellation from listener failure. No SMTP data crosses the connection and no RFC behavior is under test.

Exercise — Why can this pass even when a hosting provider blocks port 25? Which call would fail if local socket binding were denied?

For each day append:
- Date / task:
- Problem solved and first-principles explanation:
- Protocol transcript or data flow (synthetic/redacted):
- What surprised me:
- Failure mode and observed recovery:
- RFC section / limitation:
- My explanation without notes:
- Remaining question:

## 2026-12-20 · Day 2

The kernel presents a TCP connection as a sequence of bytes. A buffered reader can join bytes from several reads and keep any bytes after the first line for the next call. The pipe test forces two reads across the CRLF boundary. The first write ends in CR and the second supplies LF. The server replies once.

A line that fills the buffer without reaching LF causes the reader to stop. A deadline bounds how long an incomplete line can hold a connection slot, even if the client sends a few bytes at a time. Cancellation closes the sockets to wake blocked I/O, then waits for the handlers to exit. The command smoke test observed EOF at the client after SIGINT.

Exercise — What will the server do with `one\r\ntwo\r\nthree\r` if the client then closes its write side? Explain which bytes remain buffered after each line.

## 2026-12-20 · Day 3

After `DATA`, SMTP uses `354` to tell the client to switch from commands to message bytes. For example, a body line containing just a dot travels as two dots. The peer removes the added dot from the body. A line containing one dot then ends DATA. The peer's final `250` confirms acceptance for recipients whose RCPT commands succeeded.

The scripted peer accepted Bob, temporarily rejected another recipient with `451`, and permanently rejected a third with `550`. The transaction could still complete for Bob. In the disconnect exercise, the peer read the terminator and closed before replying. The client recorded uncertainty because the peer might have accepted the bytes before the connection closed.

Exercise — If the peer sends the final `250` and disconnects while you are waiting for the QUIT reply, would you retry the message? Compare that case with a disconnect before the final DATA reply.

## 2026-12-20 · Day 4

For `bob@b.test`, the sender asks DNS for MX records on `b.test.`. The example prefers `mx.b.test.` at preference 10 and keeps `backup.b.test.` at preference 20 as another candidate. Equal preferences are shuffled so senders can spread traffic across peers.

A domain with no MX can still receive mail through an implicit MX pointing to the domain itself, provided its A or AAAA lookup returns an address. A domain with a single MX record of `0 .` explicitly declines mail. The fixture verifies that discovery stops there even before an address lookup. A temporary DNS failure also stops discovery and preserves the error for a future retry policy.

Exercise — If an MX exists for b.test but that MX host has no usable address, can you fall back to the A record of b.test? Which rule decides?

## 2026-12-26 · Day 5

The client waits for 220, says EHLO, then sets the envelope with MAIL FROM and RCPT TO. RCPT checks the local allowlist. DATA returns 354 only after a recipient has been accepted. The receiver removes one leading dot from dot-stuffed lines, keeps the CRLF bytes, and stops reading message data at a line containing a single dot.

The final DATA reply is the point at which the peer confirms acceptance. The server persists the envelope and raw message in one record and syncs it before replying 250. When the spool directory disappears, the receiver replies 451 and the client classifies the outcome as temporary. RSET and successful DATA each clear the transaction while keeping the greeting state on the open connection.

Exercise — If RCPT TO gets 250 but the final DATA reply is 451, which operation can the sender retry and why?

## 2026-12-26 · Day 6

The SMTP envelope recipient tells the lab which domain to look up. Sending to bob@b.test finds mx.b.test through stub DNS and connects to its loopback endpoint. The Message-ID is inside the DATA bytes and helps correlate a particular fixture with its receipt. It can be repeated by a sender, so two submissions with the same Message-ID produce two spool records with separate storage names.

The fixture includes a line containing only a dot. It travels as two dots, and the receiver removes the added dot before storing the original CRLF bytes. Sending to an unknown mailbox at b.test takes the same route, then receives a 550 at RCPT. The client skips DATA because no recipient was accepted.

Exercise — If the message header says To: bob@b.test but the envelope is addressed to alice@a.test, which server receives the message and which address is still present in the raw header?

## 2026-12-26 · Day 7

SMTP RCPT TO chooses the destination before the message arrives in DATA. Header To is a field in those DATA bytes. MAIL FROM is the SMTP return address and can differ from header From, which identifies the author. In the demo the server accepted Bob's envelope address while the stored message displayed team@lab.test.

The parser interprets a header continuation that starts with whitespace as part of the preceding field. The first blank line separates headers from the body. The composer rejects CR or LF in single-field inputs so a subject or address cannot insert a new header. Unicode display names are encoded for the 7-bit SMTP path. The receiver supplies its own Received trace and saves it alongside the original DATA bytes.

Exercise — If the visible To field omits Bob, where would you look to confirm why Bob's server accepted the message?

## 2026-12-26 · Day 8

SMTP carries a 7-bit message in this lab. A file can contain any byte, including NUL and 0xff. Base64 represents those bytes with ASCII characters that can travel through DATA and be decoded back to the same file. In the test, the saved raw message held encoded text and the inspector recovered all five original attachment bytes.

A multipart boundary separates parts. The plain and HTML versions are inside multipart/alternative because they represent the same content. The binary attachment sits alongside that body in multipart/mixed. Removing the closing boundary makes the inspector reject the message. An attachment filename such as ../escape.bin also fails validation before the decoder returns it.

Exercise — Why does the inspector report a five-byte attachment when its Base64 text uses eight characters, and which size counts toward the SMTP message limit?

## 2026-12-26 · Day 9

The server starts with the usual SMTP greeting. The first EHLO lists STARTTLS, then the client sends STARTTLS and waits for 220. The two peers wrap that same TCP connection in TLS. The client checks the certificate chain and the name mail.lab.test. Both discard pre-upgrade SMTP state and the client sends EHLO again before MAIL FROM.

Opportunistic mode can send in plaintext when STARTTLS is absent. Required mode stops at that point. Both modes stop if an offered upgrade fails. The tests removed the client's trust in the issuing CA and observed a certificate failure before DATA. The TLS connection protects the SMTP bytes on that hop. It does not encrypt the saved spool record or verify who wrote the message.

Exercise — If a peer's first EHLO reply does not list STARTTLS, what does each client mode do? Why must the server forget the first greeting?
