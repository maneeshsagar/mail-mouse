package client

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
	"testing"
	"time"
)

type step struct {
	command string
	reply   string
}

func scriptedSend(t *testing.T, script []step, recipients []string) (Result, error) {
	t.Helper()
	conn, peer := net.Pipe()
	defer peer.Close()
	if err := peer.SetDeadline(time.Now().Add(3 * time.Second)); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() {
		defer peer.Close()
		reader := bufio.NewReader(peer)
		for _, entry := range script {
			if entry.command != "" {
				line, err := reader.ReadString('\n')
				if err != nil || line != entry.command+"\r\n" {
					done <- fmt.Errorf("wanted %q followed by CRLF, received %q (%v)", entry.command, line, err)
					return
				}
			}
			if entry.reply != "" {
				if _, err := io.WriteString(peer, entry.reply); err != nil {
					done <- err
					return
				}
			}
		}
		done <- nil
	}()
	result, err := Send(t.Context(), conn, time.Second, "", recipients, ".\r\n..body\r\nlast\r\n")
	if scriptErr := <-done; scriptErr != nil {
		t.Fatal(scriptErr)
	}
	return result, err
}

func TestMixedRecipientsAndDotStuffing(t *testing.T) {
	result, err := scriptedSend(t, []step{
		{"", "220 script.test\r\n"},
		{"EHLO client.test", "250-script.test\r\n250-8BITMIME\r\n250 HELP\r\n"},
		{"MAIL FROM:<>", "250\r\n"},
		{"RCPT TO:<busy@b.test>", "451 Busy\r\n"},
		{"RCPT TO:<unknown@b.test>", "550 Unknown\r\n"},
		{"RCPT TO:<bob@b.test>", "250 OK\r\n"},
		{"DATA", "354 Begin\r\n"},
		{"..", ""}, {"...body", ""}, {"last", ""},
		{".", "250 Queued\r\n"},
		{"QUIT", "221 Bye\r\n"},
	}, []string{"busy@b.test", "unknown@b.test", "bob@b.test"})
	if err != nil || result.DataCode != 250 || result.Uncertain {
		t.Fatalf("result = %+v, err = %v", result, err)
	}
	if len(result.Recipients) != 3 || !result.Recipients[0].Temporary() ||
		!result.Recipients[1].Permanent() || !result.Recipients[2].Accepted() {
		t.Fatalf("recipient outcomes = %+v", result.Recipients)
	}
}

func TestFallbackAndNoAcceptedRecipients(t *testing.T) {
	result, err := scriptedSend(t, []step{
		{"", "220 script.test\r\n"},
		{"EHLO client.test", "502 Unknown\r\n"},
		{"HELO client.test", "250 Hello\r\n"},
		{"MAIL FROM:<>", "250 OK\r\n"},
		{"RCPT TO:<bob@b.test>", "550 Unknown\r\n"},
		{"QUIT", "221 Bye\r\n"},
	}, []string{"bob@b.test"})
	if !errors.Is(err, ErrNoRecipientsAccepted) || len(result.Recipients) != 1 || result.DataCode != 0 {
		t.Fatalf("result = %+v, err = %v", result, err)
	}
}

func TestDataOutcomes(t *testing.T) {
	for _, tc := range []struct {
		name      string
		tail      []step
		code      int
		uncertain bool
		stage     string
	}{
		{"DATA rejected", []step{{"DATA", "451 Busy\r\n"}}, 0, false, "DATA"},
		{"final transient", []step{{".", "451 Busy\r\n"}}, 451, false, "final DATA"},
		{"final permanent", []step{{".", "550 Rejected\r\n"}}, 550, false, "final DATA"},
		{"disconnected", []step{{".", ""}}, 0, true, ""},
		{"QUIT disconnected", []step{{".", "250 Queued\r\n"}, {"QUIT", ""}}, 250, false, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			script := []step{
				{"", "220 script.test\r\n"},
				{"EHLO client.test", "250 Hello\r\n"},
				{"MAIL FROM:<>", "250 OK\r\n"},
				{"RCPT TO:<bob@b.test>", "250 OK\r\n"},
			}
			if tc.stage != "DATA" {
				script = append(script, step{"DATA", "354 Begin\r\n"}, step{"..", ""}, step{"...body", ""}, step{"last", ""})
			}
			result, err := scriptedSend(t, append(script, tc.tail...), []string{"bob@b.test"})
			if err == nil || result.DataCode != tc.code || result.Uncertain != tc.uncertain {
				t.Fatalf("result = %+v, err = %v", result, err)
			}
			var replyErr *ReplyError
			if tc.stage != "" {
				if !errors.As(err, &replyErr) || replyErr.Stage != tc.stage ||
					replyErr.Temporary() != (tc.code != 550) || replyErr.Permanent() != (tc.code == 550) {
					t.Fatalf("unexpected reply error %v", err)
				}
			} else if !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrClosedPipe) {
				t.Fatalf("want peer disconnect, got %v", err)
			}
		})
	}
}

func TestReplyParser(t *testing.T) {
	for _, input := range []string{
		"250 Good\n", "250?Bad\r\n", "250-First\r\n550 Last\r\n",
		"250-First\r\n", "250 Bad\rtext\r\n", "25\r\n", "260 Out of range\r\n",
		"250 " + strings.Repeat("x", 507) + "\r\n",
		strings.Repeat("250-More\r\n", replyLines) + "250 Done\r\n",
	} {
		if _, err := readReply(bufio.NewReaderSize(strings.NewReader(input), lineLimit)); err == nil {
			t.Errorf("accepted invalid reply %.40q", input)
		}
	}
	reply, err := readReply(bufio.NewReaderSize(strings.NewReader("250 "+strings.Repeat("x", 506)+"\r\n"), lineLimit))
	if err != nil || reply.code != 250 {
		t.Fatalf("exact-boundary reply = %d, %v", reply.code, err)
	}
}

func TestInputValidation(t *testing.T) {
	for _, input := range []string{"one\n", "no terminator", "bare\rCR\r\n", "\x00\r\n", "é\r\n", strings.Repeat("x", 999) + "\r\n", strings.Repeat("x", messageLimit+1)} {
		if _, err := encodeData(input); err == nil {
			t.Errorf("accepted invalid message %.40q", input)
		}
	}
	for _, mailbox := range []string{"", "Bob <bob@b.test>", "bob@b.test\r\nDATA", "bob@b.test>"} {
		if validMailbox(mailbox) {
			t.Errorf("accepted invalid mailbox %q", mailbox)
		}
	}
}

func TestGreetingTimeout(t *testing.T) {
	conn, peer := net.Pipe()
	defer peer.Close()
	_, err := Send(t.Context(), conn, 20*time.Millisecond, "", []string{"bob@b.test"}, "")
	var netErr net.Error
	if !errors.As(err, &netErr) || !netErr.Timeout() {
		t.Fatalf("want greeting timeout, got %v", err)
	}
}

func TestCancellation(t *testing.T) {
	conn, peer := net.Pipe()
	defer peer.Close()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	done := make(chan error, 1)
	go func() {
		_, err := Send(ctx, conn, time.Minute, "", []string{"bob@b.test"}, "")
		done <- err
	}()
	if err := peer.SetDeadline(time.Now().Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(peer, "220 script.test\r\n"); err != nil {
		t.Fatal(err)
	}
	line, err := bufio.NewReader(peer).ReadString('\n')
	if err != nil || line != "EHLO client.test\r\n" {
		t.Fatalf("EHLO = %q, %v", line, err)
	}
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("want cancellation, got %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("cancel did not interrupt client")
	}
}
