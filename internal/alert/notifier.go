package alert

import (
	"errors"
	"fmt"
	"net/smtp"
	"os"
	"strconv"
	"strings"
	"time"
)

// Notifier sends notifications for an alert.
// Engine/API should treat notification errors as non-fatal and log them.
type Notifier interface {
	Notify(rule Rule, alert Alert) error
}

type SMTPConfig struct {
	Host string
	Port int
	User string
	Pass string
	From string
}

const (
	envSMTPHost = "BDR_SMTP_HOST"
	envSMTPPort = "BDR_SMTP_PORT"
	envSMTPUser = "BDR_SMTP_USER"
	envSMTPPass = "BDR_SMTP_PASS"
	envSMTPFrom = "BDR_SMTP_FROM"
)

var (
	ErrSMTPNotConfigured = errors.New("smtp not configured (BDR_SMTP_HOST is empty)")
)

// SMTPConfigFromEnv loads SMTP settings from environment.
// If BDR_SMTP_PORT is empty/invalid, Port defaults to 587.
func SMTPConfigFromEnv() SMTPConfig {
	cfg := SMTPConfig{
		Host: strings.TrimSpace(os.Getenv(envSMTPHost)),
		User: strings.TrimSpace(os.Getenv(envSMTPUser)),
		Pass: strings.TrimSpace(os.Getenv(envSMTPPass)),
		From: strings.TrimSpace(os.Getenv(envSMTPFrom)),
		Port: 587,
	}
	if p := strings.TrimSpace(os.Getenv(envSMTPPort)); p != "" {
		if n, err := strconv.Atoi(p); err == nil && n > 0 {
			cfg.Port = n
		}
	}
	return cfg
}

// NewSMTPNotifier returns a Notifier that uses net/smtp.
// If cfg.Host is empty, this returns a no-op notifier (Notify() -> ErrSMTPNotConfigured).
// Note: This implementation uses smtp.SendMail (no STARTTLS / implicit TLS).
func NewSMTPNotifier(cfg SMTPConfig) Notifier {
	cfg.Host = strings.TrimSpace(cfg.Host)
	cfg.User = strings.TrimSpace(cfg.User)
	cfg.Pass = strings.TrimSpace(cfg.Pass)
	cfg.From = strings.TrimSpace(cfg.From)
	if cfg.Port <= 0 {
		cfg.Port = 587
	}

	if cfg.Host == "" {
		// SMTP 未配置，跳过发送。调用方应显式记录该情况。
		return staticErrorNotifier{err: ErrSMTPNotConfigured}
	}
	if cfg.From == "" {
		if cfg.User != "" {
			cfg.From = cfg.User
		} else {
			return staticErrorNotifier{err: errors.New("smtp from is empty (BDR_SMTP_FROM)")}
		}
	}
	return &smtpNotifier{cfg: cfg}
}

type staticErrorNotifier struct {
	err error
}

func (n staticErrorNotifier) Notify(rule Rule, alert Alert) error {
	_ = rule
	_ = alert
	return n.err
}

type smtpNotifier struct {
	cfg SMTPConfig
}

func (n *smtpNotifier) Notify(rule Rule, alert Alert) error {
	if len(rule.Emails) == 0 {
		return errors.New("no recipients configured for rule")
	}

	addr := fmt.Sprintf("%s:%d", n.cfg.Host, n.cfg.Port)
	var auth smtp.Auth
	if n.cfg.User != "" && n.cfg.Pass != "" {
		auth = smtp.PlainAuth("", n.cfg.User, n.cfg.Pass, n.cfg.Host)
	}

	subjectName := strings.TrimSpace(rule.Name)
	if subjectName == "" {
		subjectName = rule.Kind
	}
	subject := fmt.Sprintf("[BDR Alert] %s roomId=%d", subjectName, alert.RoomID)

	createdAtText := fmt.Sprintf("%d", alert.CreatedAt)
	if alert.CreatedAt > 0 {
		createdAtText = fmt.Sprintf("%d (%s)", alert.CreatedAt, time.Unix(alert.CreatedAt, 0).Format(time.RFC3339))
	}

	// Basic RFC 5322 message. Use CRLF for SMTP.
	var b strings.Builder
	b.WriteString("From: ")
	b.WriteString(n.cfg.From)
	b.WriteString("\r\n")
	b.WriteString("To: ")
	b.WriteString(strings.Join(rule.Emails, ", "))
	b.WriteString("\r\n")
	b.WriteString("Subject: ")
	b.WriteString(subject)
	b.WriteString("\r\n")
	b.WriteString("MIME-Version: 1.0\r\n")
	b.WriteString("Content-Type: text/plain; charset=utf-8\r\n")
	b.WriteString("\r\n")

	b.WriteString("rule.kind: ")
	b.WriteString(rule.Kind)
	b.WriteString("\r\n")
	b.WriteString("rule.threshold: ")
	b.WriteString(strconv.Itoa(rule.Threshold))
	b.WriteString("\r\n")
	b.WriteString("rule.unresponsiveSeconds: ")
	b.WriteString(strconv.Itoa(rule.UnresponsiveSeconds))
	b.WriteString("\r\n")
	b.WriteString("alert.message: ")
	b.WriteString(alert.Message)
	b.WriteString("\r\n")
	b.WriteString("alert.createdAt: ")
	b.WriteString(createdAtText)
	b.WriteString("\r\n")

	if err := smtp.SendMail(addr, auth, n.cfg.From, rule.Emails, []byte(b.String())); err != nil {
		return fmt.Errorf("send smtp mail: %w", err)
	}
	return nil
}
