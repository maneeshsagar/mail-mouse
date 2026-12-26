package session

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"reflect"
	"strings"
	"testing"
	"time"
)

type storeFunc func(context.Context, Delivery) error

func (f storeFunc) Save(ctx context.Context, delivery Delivery) error {
	return f(ctx, delivery)
}

type exchange struct {
	send string
	want string
}

func runSession(t *testing.T, store storeFunc, steps []exchange) {
	t.Helper()
	server, err := New([]string{"bob@b.test", "eve@b.test"}, store, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	conn, client := net.Pipe()
	done := make(chan struct{})
	go func() {
		defer close(done)
		defer conn.Close()
		server.Handle(t.Context(), conn)
	}()
	defer func() {
		client.Close()
		<-done
	}()
	if err := client.SetDeadline(time.Now().Add(4 * time.Second)); err != nil {
		t.Fatal(err)
	}
	reader := bufio.NewReader(client)
	for _, step := range steps {
		if step.send != "" {
			if _, err := io.WriteString(client, step.send); err != nil {
				t.Fatal(err)
			}
		}
		got, err := reader.ReadString('\n')
		if step.want == "" {
			if !errors.Is(err, io.EOF) || got != "" {
				t.Fatalf("expected connection close, got %q (%v)", got, err)
			}
		} else if want := step.want + "\r\n"; got != want || err != nil {
			t.Fatalf("reply = %q (%v), want %q", got, err, want)
		}
	}
}

var greeting = exchange{"", "220 mail.lab.test SMTP ready"}
var ehlo = exchange{"EHLO sender.test\r\n", "250 mail.lab.test"}
var mailFrom = exchange{"MAIL FROM:<alice@a.test>\r\n", "250 Sender accepted"}
var rcpt = exchange{"RCPT TO:<bob@b.test>\r\n", "250 Recipient accepted"}
var data = exchange{"DATA\r\n", "354 End data with <CRLF>.<CRLF>"}
var quit = exchange{"QUIT\r\n", "221 Closing connection"}

func TestSequenceAndMultipleTransactions(t *testing.T) {
	var envelopes []Envelope
	var messages []string
	runSession(t, func(_ context.Context, delivery Delivery) error {
		envelopes = append(envelopes, delivery.Envelope)
		messages = append(messages, string(delivery.Raw))
		return nil
	}, []exchange{
		greeting,
		{"MAIL FROM:<alice@a.test>\r\n", "503 Bad sequence of commands"},
		ehlo,
		{"RCPT TO:<bob@b.test>\r\n", "503 Need MAIL FROM first"},
		mailFrom,
		{"MAIL FROM:<alice@a.test>\r\n", "503 Bad sequence of commands"},
		{"RCPT TO:<someone@remote.test>\r\n", "550 Recipient unavailable"},
		{"DATA\r\n", "503 Need an accepted recipient first"},
		rcpt,
		{"rCpT tO:<eve@B.TEST>\r\n", "250 Recipient accepted"},
		{"NOOP ignored\r\n", "250 OK"},
		data,
		{"Subject: sample\r\n\r\n..hello\r\n...two\r\n..\r\n.\r\n", "250 Message accepted"},
		{"RCPT TO:<eve@b.test>\r\n", "503 Need MAIL FROM first"},
		{"MAIL FROM:<>\r\n", "250 Sender accepted"},
		rcpt,
		data,
		{"next\r\n.\r\n", "250 Message accepted"},
		quit,
		{"", ""},
	})
	wantEnv := []Envelope{{"alice@a.test", []string{"bob@b.test", "eve@b.test"}}, {"", []string{"bob@b.test"}}}
	wantRaw := []string{"Subject: sample\r\n\r\n.hello\r\n..two\r\n.\r\n", "next\r\n"}
	if !reflect.DeepEqual(envelopes, wantEnv) || !reflect.DeepEqual(messages, wantRaw) {
		t.Fatalf("stored envelopes = %+v, messages = %q", envelopes, messages)
	}
}

func TestResetErrorAndRecovery(t *testing.T) {
	calls := 0
	runSession(t, func(_ context.Context, delivery Delivery) error {
		calls++
		if calls == 1 {
			return errors.New("synthetic disk failure")
		}
		if delivery.Envelope.From != "alice@a.test" || string(delivery.Raw) != "saved\r\n" {
			return fmt.Errorf("unexpected envelope or message")
		}
		return nil
	}, []exchange{
		greeting, {"HELO [127.0.0.1]\r\n", "250 mail.lab.test"}, mailFrom, rcpt,
		{"RSET\r\n", "250 OK"},
		{"DATA\r\n", "503 Need an accepted recipient first"},
		mailFrom, rcpt, ehlo,
		{"DATA\r\n", "503 Need an accepted recipient first"},
		{"MAIL FROM:<alice@a.test> SIZE=3\r\n", "501 Expected MAIL FROM:<address>"},
		mailFrom, rcpt, data,
		{"failed\r\n.\r\n", "451 Unable to store message"},
		{"DATA\r\n", "503 Need an accepted recipient first"},
		mailFrom, rcpt, data, {"saved\r\n.\r\n", "250 Message accepted"}, quit,
	})
	if calls != 2 {
		t.Fatalf("store calls = %d, want 2", calls)
	}
}

func TestInvalidFramingAndSize(t *testing.T) {
	for _, tc := range []struct {
		name   string
		prefix []exchange
		bad    exchange
	}{
		{"bare LF command", nil, exchange{"NOOP\n", "500 Invalid command framing or length"}},
		{"oversized command", nil, exchange{"NOOP " + strings.Repeat("x", 506) + "\r\n", "500 Invalid command framing or length"}},
		{"bare LF in DATA", []exchange{ehlo, mailFrom, rcpt, data}, exchange{".\n", "554 Invalid message data framing"}},
		{"oversized DATA line", []exchange{ehlo, mailFrom, rcpt, data}, exchange{strings.Repeat("x", 999) + "\r\n", "552 Message size limit exceeded"}},
		{"oversized message", []exchange{ehlo, mailFrom, rcpt, data}, exchange{strings.Repeat(strings.Repeat("x", 998)+"\r\n", 1049), "552 Message size limit exceeded"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			steps := append([]exchange{greeting}, tc.prefix...)
			steps = append(steps, tc.bad, exchange{"", ""})
			runSession(t, func(context.Context, Delivery) error {
				t.Error("attempted to persist rejected input")
				return nil
			}, steps)
		})
	}
}

func TestIncompleteDataIsDiscarded(t *testing.T) {
	runSession(t, func(context.Context, Delivery) error {
		t.Error("attempted to persist incomplete DATA")
		return nil
	}, []exchange{greeting, ehlo, mailFrom, rcpt, data})
}
