package util

import (
	"fmt"
	"net/smtp"
	"os"
)

func SendResetPassword(toEmail, resetLink string) error {
	smtpHost := os.Getenv("SMTP_HOST")
	smtpPort := os.Getenv("SMTP_PORT")
	fromEmail := os.Getenv("SMTP_EMAIL")
	password := os.Getenv("SMTP_PASSWORD")
	appName := os.Getenv("APP_NAME")

	auth := smtp.PlainAuth(
		"",
		fromEmail,
		password,
		smtpHost,
	)

	subject := fmt.Sprintf("Subject: Reset Password %s\r\n", appName)

	body := fmt.Sprintf(`

Silakan buka link berikut untuk mengatur ulang password:
%s

Link ini berlaku selama 15 menit.

%s
`, resetLink, appName)

	msg := []byte(subject + "\r\n" + body)

	addr := smtpHost + ":" + smtpPort
	return smtp.SendMail(addr, auth, fromEmail, []string{toEmail}, msg)
}
