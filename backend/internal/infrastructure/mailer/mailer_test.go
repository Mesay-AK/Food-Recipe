package mailer

import (
	"bufio"
	"context"
	"net"
	"strings"
	"testing"
	"time"
)

func TestSendRejectsHeaderInjection(t *testing.T) {
	// Port 1 would fail with a connection error, so a rejection that mentions
	// "connecting" means validation did not run first.
	m := New(Config{Host: "127.0.0.1", Port: "1", From: "me@x.co", Password: "pw", FrontendURL: "https://x.test"})
	bad := []struct{ to, subject string }{
		{"a@b.co\r\nBcc: evil@x.co", "hi"},
		{"a@b.co", "hi\r\nBcc: evil@x.co"},
		{"not-an-address", "hi"},
	}
	for _, c := range bad {
		err := m.Send(context.Background(), c.to, c.subject, "body")
		if err == nil || strings.Contains(err.Error(), "connecting") {
			t.Errorf("Send(%q,%q) should be rejected before any network use, got %v", c.to, c.subject, err)
		}
	}
}

// fakeSMTP is a minimal plain-text SMTP server that records the message it receives.
func fakeSMTP(t *testing.T, hang bool) (addr string, got chan string) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	got = make(chan string, 1)
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		if hang {
			time.Sleep(5 * time.Second)
			return
		}
		r := bufio.NewReader(conn)
		write := func(s string) { conn.Write([]byte(s + "\r\n")) }
		write("220 fake ESMTP")
		var data strings.Builder
		inData := false
		for {
			line, err := r.ReadString('\n')
			if err != nil {
				return
			}
			line = strings.TrimRight(line, "\r\n")
			switch {
			case inData && line == ".":
				inData = false
				got <- data.String()
				write("250 queued")
			case inData:
				data.WriteString(line + "\n")
			case strings.HasPrefix(line, "EHLO"), strings.HasPrefix(line, "HELO"):
				write("250 fake")
			case strings.HasPrefix(line, "DATA"):
				inData = true
				write("354 go")
			case strings.HasPrefix(line, "QUIT"):
				write("221 bye")
				return
			default:
				write("250 ok")
			}
		}
	}()
	return ln.Addr().String(), got
}

func TestSendDeliversWellFormedMessage(t *testing.T) {
	addr, got := fakeSMTP(t, false)
	host, port, _ := net.SplitHostPort(addr)
	m := New(Config{Host: host, Port: port, From: "me@x.co", Password: "pw", FrontendURL: "https://x.test"})
	m.insecureNoSTARTTLS = true

	if err := m.Send(context.Background(), "User <u@b.co>", "Héllo", "line1\nline2"); err != nil {
		t.Fatal(err)
	}
	msg := <-got
	for _, want := range []string{"From: me@x.co", "To: u@b.co", "Subject: =?utf-8?q?H=C3=A9llo?=", "Content-Type: text/plain; charset=UTF-8", "line1", "line2"} {
		if !strings.Contains(msg, want) {
			t.Errorf("message missing %q:\n%s", want, msg)
		}
	}
}

func TestSendIsBoundedByContext(t *testing.T) {
	addr, _ := fakeSMTP(t, true) // accepts the connection but never speaks
	host, port, _ := net.SplitHostPort(addr)
	m := New(Config{Host: host, Port: port, From: "me@x.co", Password: "pw", FrontendURL: "https://x.test"})
	m.insecureNoSTARTTLS = true

	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	start := time.Now()
	if err := m.Send(ctx, "u@b.co", "s", "b"); err == nil {
		t.Fatal("expected a timeout error")
	}
	if time.Since(start) > 3*time.Second {
		t.Fatalf("send blocked for %v despite context deadline", time.Since(start))
	}
}

func TestPasswordResetLinkEscapesToken(t *testing.T) {
	addr, got := fakeSMTP(t, false)
	host, port, _ := net.SplitHostPort(addr)
	m := New(Config{Host: host, Port: port, From: "me@x.co", Password: "pw", FrontendURL: "https://x.test"})
	m.insecureNoSTARTTLS = true

	if err := m.SendPasswordReset(context.Background(), "u@b.co", "a b&c=d"); err != nil {
		t.Fatal(err)
	}
	if msg := <-got; !strings.Contains(msg, "https://x.test/reset-password?token=a+b%26c%3Dd") {
		t.Fatalf("token not escaped:\n%s", msg)
	}
}
