package email

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"html"
	"net"
	"net/smtp"
	"strings"
	"time"
)

var ErrEmailNotConfigured = errors.New("SMTP_HOST, SMTP_PORT, SMTP_EMAIL, or SMTP_PASSWORD is not configured")

// SMTPSender sends transactional emails using net/smtp with STARTTLS (e.g. Gmail SMTP).
type SMTPSender struct {
	host     string
	port     string
	email    string
	password string
}

func NewSMTPSender(host, port, email, password string) *SMTPSender {
	return &SMTPSender{
		host:     strings.TrimSpace(host),
		port:     strings.TrimSpace(port),
		email:    strings.TrimSpace(email),
		password: password,
	}
}

// SendVerificationEmail sends an email verification link to any recipient via SMTP with STARTTLS.
func (s *SMTPSender) SendVerificationEmail(ctx context.Context, toEmail, username, verifyURL string) error {
	if s == nil || s.host == "" || s.port == "" || s.email == "" || strings.TrimSpace(s.password) == "" {
		return ErrEmailNotConfigured
	}
	if err := ctx.Err(); err != nil {
		return err
	}

	recipient := strings.TrimSpace(toEmail)
	if recipient == "" {
		return fmt.Errorf("recipient email is required")
	}

	safeName := html.EscapeString(username)
	safeURL := html.EscapeString(verifyURL)

	htmlBody := fmt.Sprintf(
		`<p>Hi %s,</p><p>Thanks for registering on Code-it. Please verify your email address by clicking the link below:</p><p><a href="%s">Verify Email</a></p><p>If you did not create an account, you can ignore this email.</p>`,
		safeName, safeURL,
	)
	textBody := fmt.Sprintf(
		"Hi %s,\n\nThanks for registering on Code-it. Please verify your email address by opening the link below:\n%s\n\nIf you did not create an account, you can ignore this email.",
		username, verifyURL,
	)

	boundary := fmt.Sprintf("codeit-boundary-%d", time.Now().UTC().UnixNano())
	msg := strings.Join([]string{
		fmt.Sprintf("From: %s", s.email),
		fmt.Sprintf("To: %s", recipient),
		"Subject: Verify your Code-it email address",
		"MIME-Version: 1.0",
		fmt.Sprintf("Content-Type: multipart/alternative; boundary=%q", boundary),
		"",
		fmt.Sprintf("--%s", boundary),
		`Content-Type: text/plain; charset="UTF-8"`,
		"",
		textBody,
		"",
		fmt.Sprintf("--%s", boundary),
		`Content-Type: text/html; charset="UTF-8"`,
		"",
		htmlBody,
		"",
		fmt.Sprintf("--%s--", boundary),
		"",
	}, "\r\n")

	addr := net.JoinHostPort(s.host, s.port)
	dialer := &net.Dialer{Timeout: 10 * time.Second}
	conn, err := dialer.DialContext(ctx, "tcp", addr)
	if err != nil {
		return fmt.Errorf("connecting to SMTP server: %w", err)
	}

	client, err := smtp.NewClient(conn, s.host)
	if err != nil {
		conn.Close()
		return fmt.Errorf("creating SMTP client: %w", err)
	}
	defer client.Close()

	if ok, _ := client.Extension("STARTTLS"); !ok {
		return fmt.Errorf("SMTP server %s does not support STARTTLS", addr)
	}
	if err := client.StartTLS(&tls.Config{
		ServerName: s.host,
		MinVersion: tls.VersionTLS12,
	}); err != nil {
		return fmt.Errorf("starting TLS on SMTP connection: %w", err)
	}

	auth := smtp.PlainAuth("", s.email, s.password, s.host)
	if err := client.Auth(auth); err != nil {
		return fmt.Errorf("SMTP authentication failed: %w", err)
	}

	if err := client.Mail(s.email); err != nil {
		return fmt.Errorf("SMTP MAIL FROM failed: %w", err)
	}
	if err := client.Rcpt(recipient); err != nil {
		return fmt.Errorf("SMTP RCPT TO failed: %w", err)
	}

	w, err := client.Data()
	if err != nil {
		return fmt.Errorf("SMTP DATA failed: %w", err)
	}
	if _, err := w.Write([]byte(msg)); err != nil {
		_ = w.Close()
		return fmt.Errorf("writing SMTP message: %w", err)
	}
	if err := w.Close(); err != nil {
		return fmt.Errorf("closing SMTP message: %w", err)
	}

	return client.Quit()
}
