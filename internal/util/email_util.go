package util

import (
	"fmt"
	"net/smtp"
	"os"
)

// helper spesifik untuk mengirim email reset password
func SendResetPassword(toEmail, resetLink string) error {
	subject := "Permintaan Reset Password Anda"
	body := fmt.Sprintf(
		"Halo,\n\nKlik link berikut untuk mereset password Anda: %s\n\nTerima kasih.",
		resetLink,
	)

	// Memanggil fungsi internal untuk mengirim email
	return sendEmailFromEnv(toEmail, subject, body)
}

// mengambil detail SMTP dari .env
func sendEmailFromEnv(to, subject, body string) error {
	smtpHost := os.Getenv("SMTP_HOST")
	smtpPort := os.Getenv("SMTP_PORT")
	smtpUser := os.Getenv("SMTP_USER")
	smtpPass := os.Getenv("SMTP_PASS")
	smtpFrom := os.Getenv("SMTP_FROM")

	auth := smtp.PlainAuth("", smtpUser, smtpPass, smtpHost)

	// Format pesan RFC 822 agar tidak dianggap spam atau format rusak
	header := fmt.Sprintf("To: %s\r\nFrom: %s\r\nSubject: %s\r\n\r\n", to, smtpFrom, subject)
	msg := []byte(header + body)

	addr := fmt.Sprintf("%s:%s", smtpHost, smtpPort)
	return smtp.SendMail(addr, auth, smtpFrom, []string{to}, msg)
}
