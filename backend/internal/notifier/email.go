package notifier

import (
	"fmt"
	"log"
	"net/smtp"
	"strings"
	"time"

	"database-sync/internal/config"

	"github.com/google/uuid"
)

type EmailNotifier struct {
	cfg *config.Config
}

func NewEmailNotifier(cfg *config.Config) *EmailNotifier {
	return &EmailNotifier{cfg: cfg}
}

func (n *EmailNotifier) SendJobFailed(jobName string, errorMsg string, retryCount int, maxRetry int, jobID uuid.UUID) error {
	if n.cfg.SmtpHost == "" {
		log.Printf("[email] SMTP not configured, skipping failed notification for job %q", jobName)
		return nil
	}

	subject := fmt.Sprintf("[FAILED] Sync Job \"%s\" gagal", jobName)
	link := fmt.Sprintf("%s/jobs/%s", n.baseURL(), jobID)
	timestamp := time.Now().Format(time.RFC3339)

	body := fmt.Sprintf(`
<html>
<body style="font-family: Arial, sans-serif; padding: 20px; color: #333;">
<h2 style="color: #e74c3c;">Sync Job Failed</h2>
<p>Sync job <strong>"%s"</strong> gagal pada <strong>%s</strong>.</p>
<p>Error: %s</p>
<p>Retry attempts: %d/%d</p>
<p><a href="%s">Lihat detail</a></p>
<hr>
<p style="font-size: 12px; color: #999;">Database Sync Scheduler</p>
</body>
</html>`, jobName, timestamp, errorMsg, retryCount, maxRetry, link)

	return n.send(subject, body)
}

func (n *EmailNotifier) SendJobRecovery(jobName string, jobID uuid.UUID) error {
	if n.cfg.SmtpHost == "" {
		log.Printf("[email] SMTP not configured, skipping recovery notification for job %q", jobName)
		return nil
	}

	subject := fmt.Sprintf("[RECOVERED] Sync Job \"%s\" pulih", jobName)
	link := fmt.Sprintf("%s/jobs/%s", n.baseURL(), jobID)

	body := fmt.Sprintf(`
<html>
<body style="font-family: Arial, sans-serif; padding: 20px; color: #333;">
<h2 style="color: #27ae60;">Sync Job Recovered</h2>
<p>Sync job <strong>"%s"</strong> berhasil setelah sebelumnya gagal.</p>
<p><a href="%s">Lihat detail</a></p>
<hr>
<p style="font-size: 12px; color: #999;">Database Sync Scheduler</p>
</body>
</html>`, jobName, link)

	return n.send(subject, body)
}

func (n *EmailNotifier) send(subject, htmlBody string) error {
	addr := fmt.Sprintf("%s:%d", n.cfg.SmtpHost, n.cfg.SmtpPort)

	auth := smtp.PlainAuth("", n.cfg.SmtpUser, n.cfg.SmtpPass, n.cfg.SmtpHost)

	msg := n.buildMIME(subject, htmlBody)

	err := smtp.SendMail(addr, auth, n.cfg.SmtpFrom, nil, []byte(msg))
	if err != nil {
		log.Printf("[email] Failed to send email: %v", err)
		return fmt.Errorf("send email: %w", err)
	}

	log.Printf("[email] Sent notification: %s", subject)
	return nil
}

func (n *EmailNotifier) buildMIME(subject, htmlBody string) string {
	var buf strings.Builder
	buf.WriteString(fmt.Sprintf("From: %s\r\n", n.cfg.SmtpFrom))
	buf.WriteString(fmt.Sprintf("To: %s\r\n", n.cfg.SmtpFrom))
	buf.WriteString(fmt.Sprintf("Subject: %s\r\n", subject))
	buf.WriteString("MIME-Version: 1.0\r\n")
	buf.WriteString("Content-Type: text/html; charset=\"UTF-8\"\r\n")
	buf.WriteString("\r\n")
	buf.WriteString(htmlBody)
	buf.WriteString("\r\n")
	return buf.String()
}

func (n *EmailNotifier) baseURL() string {
	return "http://localhost:3000"
}
