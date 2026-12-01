package handler

import (
	"errors"
	"fmt"
	"mime"
	"net/mail"
	"net/smtp"
	"net/url"
	"strings"
)

// SendEmail sends a plain-text email. Recipient and subject are rejected if they
// could be used for header injection.
func SendEmail(to, subject, body string) error {
	if cfg == nil {
		return errors.New("handler is not configured")
	}
	if strings.ContainsAny(to, "\r\n") || strings.ContainsAny(subject, "\r\n") {
		return errors.New("invalid email header value")
	}
	addr, err := mail.ParseAddress(to)
	if err != nil {
		return fmt.Errorf("invalid recipient address: %w", err)
	}

	body = strings.ReplaceAll(strings.ReplaceAll(body, "\r\n", "\n"), "\n", "\r\n")
	msg := strings.Join([]string{
		"From: " + cfg.EmailAddress,
		"To: " + addr.Address,
		"Subject: " + mime.QEncoding.Encode("utf-8", subject),
		"MIME-Version: 1.0",
		"Content-Type: text/plain; charset=UTF-8",
		"",
		body,
	}, "\r\n")

	auth := smtp.PlainAuth("", cfg.EmailAddress, cfg.EmailPassword, cfg.SMTPHost)
	if err := smtp.SendMail(cfg.SMTPHost+":"+cfg.SMTPPort, auth, cfg.EmailAddress, []string{addr.Address}, []byte(msg)); err != nil {
		return fmt.Errorf("sending email: %w", err)
	}
	return nil
}

func SendResetEmail(email, token string) error {
	link := fmt.Sprintf("%s/reset-password?token=%s", cfg.FrontendURL, url.QueryEscape(token))
	body := fmt.Sprintf("Click the link below to reset your password. It is valid for 1 hour and can be used once.\n\n%s\n\nIf you did not request this, you can ignore this email.", link)
	return SendEmail(email, "Reset Your Password", body)
}
