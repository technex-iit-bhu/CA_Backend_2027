package utils

import (
	"CA_Portal_backend/config"
	"fmt"
	smtp "net/smtp"
	"strings"
)

func RecoveryMail(to, token string) error {
	password := config.Config("SMTP_PASSWORD")
	from := config.Config("SMTP_EMAIL")
	smtpHost := config.Config("SMTP_HOST")
	smtpPort := config.Config("SMTP_PORT")
	frontendURL := config.Config("FRONTEND_URL")

	if frontendURL == "" {
		frontendURL = "http://localhost:3000"
	}

	if smtpHost == "" || smtpPort == "" || from == "" {
		return fmt.Errorf("SMTP is not configured")
	}
	subject := "Password Recovery - Technex'27 CA Portal"
	body := fmt.Sprintf(`Hello,

You have requested to reset your password for Technex'27 Campus Ambassador Portal.

Click the link below to reset your password:
%s/reset-password?token=%s

This link will expire in 10 minutes.

If you did not request this, please ignore this email.

Best regards,
Technex'27 Team`, strings.TrimRight(frontendURL, "/"), token)

	message := []byte(fmt.Sprintf("Subject: %s\r\n"+
		"MIME-version: 1.0;\r\n"+
		"Content-Type: text/plain; charset=\"UTF-8\";\r\n"+
		"\r\n"+
		"%s\r\n", subject, body))

	var auth smtp.Auth
	if password != "" {
		auth = smtp.PlainAuth("", from, password, smtpHost)
	}
	err := smtp.SendMail(smtpHost+":"+smtpPort, auth, from, []string{to}, message)
	if err != nil {
		fmt.Printf("Error sending email: %v\n", err)
		return err
	}
	fmt.Println("Email Sent Successfully")
	return nil
}
