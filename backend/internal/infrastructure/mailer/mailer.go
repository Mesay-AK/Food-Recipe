// Package mailer sends plain-text email over SMTP (STARTTLS).
package mailer

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"mime"
	"net"
	"net/mail"
	"net/smtp"
	"net/url"
	"strings"
	"time"
)

const sendTimeout = 30 * time.Second

type Mailer struct {
	host, port         string
	from, password     string
	frontendURL        string
	insecureNoSTARTTLS bool // test hook: talk to a local plain-text server
}

// Config is the SMTP account and the frontend base URL used in links (password reset).
type Config struct {
	Host, Port     string
	From, Password string
	FrontendURL    string
}

func New(cfg Config) *Mailer {
	return &Mailer{host: cfg.Host, port: cfg.Port, from: cfg.From, password: cfg.Password, frontendURL: cfg.FrontendURL}
}

// Send sends a plain-text email. Recipient and subject are rejected if they could be
// used for header injection. The whole exchange is bounded by ctx and a 30s limit.
func (m *Mailer) Send(ctx context.Context, to, subject, body string) error {
	if strings.ContainsAny(to, "\r\n") || strings.ContainsAny(subject, "\r\n") {
		return errors.New("invalid email header value")
	}
	addr, err := mail.ParseAddress(to)
	if err != nil {
		return fmt.Errorf("invalid recipient address: %w", err)
	}

	body = strings.ReplaceAll(strings.ReplaceAll(body, "\r\n", "\n"), "\n", "\r\n")
	msg := strings.Join([]string{
		"From: " + m.from,
		"To: " + addr.Address,
		"Subject: " + mime.QEncoding.Encode("utf-8", subject),
		"MIME-Version: 1.0",
		"Content-Type: text/plain; charset=UTF-8",
		"",
		body,
	}, "\r\n")

	ctx, cancel := context.WithTimeout(ctx, sendTimeout)
	defer cancel()
	return m.deliver(ctx, addr.Address, []byte(msg))
}

func (m *Mailer) deliver(ctx context.Context, to string, msg []byte) error {
	var d net.Dialer
	conn, err := d.DialContext(ctx, "tcp", net.JoinHostPort(m.host, m.port))
	if err != nil {
		return fmt.Errorf("connecting to smtp server: %w", err)
	}
	defer conn.Close()
	if dl, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(dl) // bounds every read/write below
	}

	c, err := smtp.NewClient(conn, m.host)
	if err != nil {
		return fmt.Errorf("smtp handshake: %w", err)
	}
	defer c.Close()

	if !m.insecureNoSTARTTLS {
		if ok, _ := c.Extension("STARTTLS"); !ok {
			return errors.New("smtp server does not support STARTTLS")
		}
		if err := c.StartTLS(&tls.Config{ServerName: m.host, MinVersion: tls.VersionTLS12}); err != nil {
			return fmt.Errorf("starting tls: %w", err)
		}
		if err := c.Auth(smtp.PlainAuth("", m.from, m.password, m.host)); err != nil {
			return fmt.Errorf("smtp auth: %w", err)
		}
	}

	if err := c.Mail(m.from); err != nil {
		return fmt.Errorf("smtp MAIL: %w", err)
	}
	if err := c.Rcpt(to); err != nil {
		return fmt.Errorf("smtp RCPT: %w", err)
	}
	w, err := c.Data()
	if err != nil {
		return fmt.Errorf("smtp DATA: %w", err)
	}
	if _, err := w.Write(msg); err != nil {
		return fmt.Errorf("writing message: %w", err)
	}
	if err := w.Close(); err != nil {
		return fmt.Errorf("finishing message: %w", err)
	}
	return c.Quit()
}

// SendPasswordReset emails a single-use reset link.
func (m *Mailer) SendPasswordReset(ctx context.Context, to, token string) error {
	link := fmt.Sprintf("%s/reset-password?token=%s", m.frontendURL, url.QueryEscape(token))
	body := fmt.Sprintf("Click the link below to reset your password. It is valid for 1 hour and can be used once.\n\n%s\n\nIf you did not request this, you can ignore this email.", link)
	return m.Send(ctx, to, "Reset Your Password", body)
}
